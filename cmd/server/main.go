package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	portfolio "github.com/jonandonigv/portfolio-site"
	"github.com/jonandonigv/portfolio-site/internal/content"
	"github.com/jonandonigv/portfolio-site/internal/site"
)

// shutdownGrace is how long in-flight connections may drain after SIGTERM
// before the process is forced to exit. Kubernetes/CLI orchestrators give
// roughly this long between shutdown signal and SIGKILL.
const shutdownGrace = 30 * time.Second

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOr("PORT", "8080")
	if err := validatePort(port); err != nil {
		// Refuse to start: a server on an unknown port is useless to the
		// deploy gate, so fail loudly and immediately.
		log.Fatalf("%v", err)
	}
	dev := os.Getenv("DEV") == "true"
	previewDrafts := os.Getenv("PREVIEW_DRAFTS") == "true"
	vercelEnv := os.Getenv("VERCEL_ENV")
	if err := validateDraftPreview(previewDrafts, vercelEnv); err != nil {
		log.Fatalf("%v", err)
	}

	// Production content lives inside the binary (ADR-0001); DEV reads the
	// working tree so writing stays live without a rebuild.
	var contentRoot fs.FS = portfolio.Content()
	if dev {
		contentRoot = os.DirFS(".")
	}

	idx, err := content.Load(contentRoot, content.LoadOptions{IncludeDrafts: previewDrafts})
	if err != nil {
		log.Fatalf("load content:\n%v", err)
	}
	projects, err := content.LoadProjects(contentRoot)
	if err != nil {
		log.Fatalf("load projects: %v", err)
	}
	projects, err = content.LinkProjects(idx, projects)
	if err != nil {
		log.Fatalf("load content:\n%v", err)
	}

	var tmplFS, staticFS fs.FS
	if dev {
		// In dev, read templates and static assets from disk so edits don't
		// require a rebuild.
		tmplFS = os.DirFS("templates")
		staticFS = os.DirFS("public")
	} else {
		tmplFS = portfolio.Templates()
		staticFS = portfolio.Public()
	}

	// Version CSS and JS from the static filesystem at startup, so the URLs
	// the pages emit always carry the hash of the bytes being served.
	assetVersions, err := site.HashAssets(staticFS)
	if err != nil {
		log.Fatalf("%v", err)
	}

	renderer, err := site.NewRenderer(tmplFS, dev, assetVersions)
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	// The entrypoint is the only place that reads process configuration; the
	// site server receives it as an injected value.
	cfg, err := newRenderConfig(os.Getenv("SITE_URL"), vercelEnv, assetVersions)
	if err != nil {
		log.Fatalf("%v", err)
	}

	srv := site.New(idx, projects, renderer, staticFS, cfg)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: site.RequestLog(log.Writer(), srv.Routes()),
		// ReadHeaderTimeout also acts as a Slowloris defense; the tighter
		// ReadTimeout covers the full body read. IdleTimeout closes
		// keep-alives browsers leave open; WriteTimeout bounds the time to
		// finish sending a response (templates render quickly).
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	// SIGTERM (and Ctrl-C) cancels ctx; the server then drains active
	// connections for up to shutdownGrace before returning.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()

	log.Printf("listening on :%s (dev=%v, drafts=%v, %d posts, %d projects)", port, dev, previewDrafts, len(idx.All()), len(projects))

	select {
	case err := <-serveErr:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	case <-ctx.Done():
		log.Print("shutdown signal received: draining connections")
		// A second signal during the drain means "stop now": exit
		// immediately instead of waiting out the full grace window.
		force := make(chan os.Signal, 1)
		signal.Notify(force, os.Interrupt, syscall.SIGTERM)
		defer signal.Stop(force)

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- server.Shutdown(shutdownCtx) }()

		select {
		case err := <-done:
			if err != nil {
				log.Fatalf("shutdown: %v", err)
			}
		case <-force:
			log.Print("second shutdown signal: forcing exit")
			return
		}
		log.Print("stopped cleanly")
	}
}
