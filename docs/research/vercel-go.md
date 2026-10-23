# Vercel Go runtime on the free (Hobby) tier

**Ticket:** #9 — “Vercel Go runtime — what the free tier actually supports”
**Research date:** 2026-10-22
**Runtime examined:** `@vercel/go` 10.0.1, vercel/vercel@`c628be7` (2026-09-08). Docs are cited with their published `last_updated` date; the Go runtime is **Beta**, so treat runtime behaviour as version-dependent.

## Verdict

A zero-config Go deploy works for this repo, but **on-disk `blogs/` and `projects.yaml` are not part of the deployment artifact by default**. Only the compiled server binary (plus files explicitly listed in `includeFiles`) is shipped. The safe launch plan is to embed content at build time, exactly as templates and `public/` are already embedded.

---

## 1. Detection and build with no `vercel.json`

Vercel’s Go framework detector requires a root `go.mod` **and** one of `main.go`, `cmd/api/main.go`, or `cmd/server/main.go` [S1, S3]. This repo satisfies both (`go.mod`, `cmd/server/main.go`), so the Framework Preset resolves to **Go** without a `vercel.json`. The docs’ statement that the preset “must be set to go” refers to this resolved preset; zero-config detection was announced on 2026-04-02 [S2].

- **Entrypoint:** `cmd/server/main.go` is one of the three hard-coded candidates [S1, S4]. There is no documented per-project “entrypoint path” setting for Go. A non-candidate path would need a custom `buildCommand`/`VERCEL_OUTPUT_FILE`, which this repo does not need.
- **Build command:** none is configured. The preset’s build setting is `None`/`null` [S3]; the Go builder runs `go build ./cmd/server` (the target is derived from the entrypoint directory), cross-compiling with `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=0` [S4].
- **Install:** the dashboard placeholder is `go mod download`; the builder resolves modules during `go build`. Commit `go.sum` (already present). Vendored modules are auto-detected via `vendor/modules.txt` [S1].
- **Go version:** read from the `go` directive in `go.mod`, unless a `toolchain` directive is present, which wins. The toolchain is downloaded and cached on first use [S1]. This repo declares `go 1.26.3`; Vercel documents no supported-version ceiling, so confirm on the first build (flagged in §8).
- **`$PORT`:** the runtime does not expose a fixed port. An IPC proxy picks a free port, sets `PORT=<port>` in the child environment, and starts the compiled server; the proxy itself listens on port 3000 behind Vercel’s router [S5, S6]. A Go server must bind `$PORT`; this repo’s `envOr("PORT", "8080")` is correct, and the 8080 fallback is irrelevant in production.
- **Build output:** the builder looks for a compiled binary in the project root and `bin/`; if it cannot infer it, `VERCEL_OUTPUT_FILE` names the path [S1]. The standalone Go path writes the binary itself, so no config is needed.

`/api/*.go` serverless functions are a separate, legacy-style option and are not used here [S1].

---

## 2. Deployment artifact, filesystem, and working directory

A Go framework deployment becomes **one Vercel Function**. The Build Output API defines a `.func` directory as a filesystem mount: files below it are included recursively; files above it are not [S7]. For the standalone Go server the artifact contains exactly:

```
.vercel/output/functions/go.func/
  .vc-config.json     # runtime: "executable", supportsResponseStreaming: true
  executable          # IPC proxy binary
  user-server         # the compiled Go server
  <includeFiles...>   # only globs explicitly declared in vercel.json
```

This is explicit in the builder: the Lambda is assembled from `includedFiles` plus `executable` and `user-server` only [S5, S8]. Nothing else from the repository is copied.

**Consequences:**

- `blogs/`, `projects.yaml`, `templates/`, and `public/` are **not** in the artifact by default. Templates and `public/` are already in the binary because `embed.go` uses `//go:embed`; content is not.
- The function filesystem is **read-only**, with writable `/tmp` up to 500 MB [S9]. Reading shipped files is fine; writing content at runtime is not.
- The proxy launches `./user-server` with no working-directory override, so the child inherits the proxy’s cwd (the function bundle root) [S5]. Vercel does not document the absolute path; on AWS Lambda-style runtimes it is normally `/var/task` (flagged in §8). `includeFiles` are placed at that same root, preserving their project-relative paths [S5].
- Content is read once at process start (`content.Load`, `content.LoadProjects`). A warm instance will not pick up new content, and the platform archives idle instances anyway [S9], so content changes already imply a restart/redeploy.

**On-disk content is possible but opt-in.** Adding this to `vercel.json` would ship the files:

```json
{
  "functions": {
    "cmd/server/main.go": {
      "includeFiles": ["blogs/**", "projects.yaml"]
    }
  }
}
```

`includeFiles` is an official Functions option [S10], and the Go builder globs it from the project root [S8]. It still relies on cwd resolving to the bundle root and on `BLOGS_DIR=blogs` / `PROJECTS=projects.yaml`. It also does not avoid a rebuild for content edits, and it adds a `vercel.json` to a project that otherwise needs none.

The Go framework entry also declares `public` as its framework output directory [S3]. That is separate from the function artifact; this repo’s `/static/*` routes read the **embedded** FS in the Go handler, so those requests still invoke the function even if Vercel also exposes `public/` at the site root.

---

## 3. Fluid compute facts that matter

- Fluid compute is enabled by default for projects created on or after 2025-04-23 [S11]. The zero-config Go announcement says Go backends use Fluid with Active CPU pricing [S2].
- **Hobby resources:** 2 GB RAM / 1 vCPU, fixed; memory cannot be configured on Fluid via `vercel.json` [S12, S10].
- **Duration:** 300 s default **and** 300 s maximum on Hobby. Exceeding it returns `FUNCTION_INVOCATION_TIMEOUT` (504) [S12, S26].
- **Concurrency:** the platform auto-scales to 30,000 concurrent executions on Hobby, with a burst allowance of 1,000 concurrent executions per 10 s per region; excess returns `503 FUNCTION_THROTTLED` [S13]. However, *in-function* optimized concurrency is documented only for Node.js and Python [S11]. For Go, assume **one in-flight invocation per instance**: concurrent traffic creates more instances rather than sharing one. No primary source states Go’s per-instance concurrency explicitly (flagged in §8).
- **Cold starts:** production instances are pre-warmed; idle functions are archived within 2 weeks (production) or 48 hours (preview), and unarchiving adds “at least 1 second” [S9, S11]. Startup here also includes spawning `user-server`, parsing templates, and loading content. No numeric cold-start SLA is published.
- **Streaming/SSE:** the Go standalone lambda is created with `supportsResponseStreaming: true`, and the proxy reverse-proxies the child server [S5]. But the public streaming docs and runtime page describe streaming for Node.js and Python, not Go [S14, S9]. Treat SSE later as *likely supported by the plumbing, unverified for Go*, capped by the 300 s duration. Request and response bodies are limited to 4.5 MB [S12].

---

## 4. Preview deployments, promotion, rollback

- **Creation:** a push to any non-production branch, or a pull request, creates a Preview deployment with generated URLs. The first deployment of a new project is always Production, even from a non-production branch [S15].
- **Preview access:** Deployment Protection can gate preview URLs. Hobby supports Vercel Authentication (and Standard Protection); Password Protection is Pro-only [S16].
- **Promote a preview:** Dashboard → Deployments → “Promote to Production”. This is a **full rebuild** using *Production* environment variables; preview variables are not carried over [S17].
- **Staged production:** disable “Auto-assign Custom Production Domains” for Production; a production-branch build then waits as **Staged**, and promotion is an instant alias switch with **no rebuild** [S17].
- **Rollback:** Instant Rollback reassigns production domains to an existing deployment, no rebuild. On **Hobby it can only roll back to the immediately previous** production deployment; Pro/Enterprise can reach any previously aliased deployment. Environment variables are not restored. A rollback disables auto-assignment of production domains until you “Undo Rollback” or promote another deployment [S18].

---

## 5. Custom domains and TLS

- Hobby allows **50 custom domains per project** [S19].
- Add the domain in Project → Settings → Domains, then configure DNS: `A` for apex, `CNAME` for subdomains, or Vercel nameservers [S19].
- TLS is automatic and free: Vercel requests a Let’s Encrypt certificate for every added domain once DNS validates. Non-wildcard domains use HTTP-01; wildcard domains require DNS-01 and therefore Vercel nameservers or `_acme-challenge` delegation [S20].
- Certificates renew automatically 14–30 days before expiry. Custom/uploaded certificates are Enterprise-only [S20].

---

## 6. Logs, `/healthz`, and Hobby limits

- **Runtime logs:** available on all plans; Hobby retains **1 hour**. Limits are 256 log lines per request, 256 KB per line, 1 MB total per request. Build logs are retained indefinitely [S21, S22].
- **`/healthz`:** it is an ordinary Go route; it is invoked, logged, and counted like any request. Vercel documents no platform-level HTTP health check that gates traffic. Internally, the Go proxy polls the child server’s port for up to 30 s during startup before routing requests [S6]. An external uptime monitor hitting `/healthz` every minute costs ~43,200 invocations/month.
- **Hobby included usage (per month):** 1,000,000 Function invocations, 1,000,000 CDN requests, 100 GB Fast Data Transfer, 10 GB Fast Origin Transfer, 4 CPU-hours, 360 GB-hours provisioned memory [S23, S25].
- **Operational limits:** 100 deployments/day, 12 Functions per deployment, 45-minute build, 100 MB CLI source upload, 15,000 source files, 250 MB uncompressed function bundle [S22, S12].
- **Commercial use:** Hobby is **non-commercial personal use only**. Ads, payments, affiliate-first sites, or paid client work require Pro; donations explicitly do **not** count as commercial [S24]. A personal portfolio/blog with no monetisation fits.
- **Region:** functions run in a single region by default (`iad1`); Hobby can change it but cannot use multiple regions [S9, S12].

Because every HTML page, `/static/*` asset, and `/healthz` call goes through the Go handler, the 1M invocation budget covers **all** requests, not just page views. That is still ample for a personal site, but it is the limit to watch.

---

## 7. What this means for this repo

1. **Deployability:** detection matches exactly (`go.mod` + `cmd/server/main.go`). No `vercel.json`, no Build/Install/Output override, and `$PORT` is already handled. A first deploy should work as-is **except** for content loading.
2. **Templates and `public/`:** already embedded in the binary via `embed.go`, so they ship correctly. No change needed.
3. **Content is the blocker:** `content.Load("blogs")` uses `filepath.WalkDir` + `os.ReadFile`, and `content.LoadProjects("projects.yaml")` uses `os.ReadFile`. Neither works against an `embed.FS` today, and the files are not in the artifact.
4. **Recommended shape (separate implementation ticket):**
   - Add `//go:embed blogs projects.yaml` to the root `portfolio` package and expose `Blogs() fs.FS` and `ProjectsYAML() []byte` (or an `fs.FS` containing both).
   - Refactor `content.Load` and `content.LoadProjects` to accept an `fs.FS` (walk with `fs.WalkDir`, read with `fs.ReadFile`), keeping the current `os.DirFS("blogs")` / `os.DirFS(".")` wiring when `DEV=true`.
   - `main.go` picks disk in dev and embedded FS in production. Test both paths in `internal/content` with `fstest.MapFS`; existing `testdata/` fixtures keep working.
   - Benefits: no cwd dependency, no read-only-FS surprises, no `includeFiles`, and content is versioned with the code. Cost: content edits require a deploy — which they already effectively do, since the index is built at startup.
5. **If you deliberately want on-disk content instead:** add the `includeFiles` config above, set `BLOGS_DIR=blogs` and `PROJECTS=projects.yaml`, and treat the bundle root as cwd. This works only because the function bundle is the filesystem mount; it is more fragile than embedding and still needs a rebuild to publish content.
6. **Preview workflow:** previews will serve whatever content is embedded in that commit. Promotion rebuilds with Production env vars, so keep `DEV` unset in all Vercel environments. Rollback on Hobby is limited to the previous deployment — acceptable for a launch, but plan production fixes accordingly.
7. **Budget:** 1M invocations/month covers page views plus every CSS/image request under `/static/`. If the site grows, serve static assets from Vercel’s static output/CDN rather than through the Go handler.

**Embed-vs-disk conclusion:** embed `blogs/` and `projects.yaml` at build time. On-disk content is only available through `includeFiles`, is read-only at runtime, depends on an undocumented cwd, and provides no deployment-time advantage. Embedding keeps the binary self-contained and matches the existing `embed.go` design.

---

## 8. Unconfirmed, version-dependent, or contradictory

- **Go is Beta** [S1]. Detection, build layout, and proxy behaviour may change.
- **Fluid and Go:** the zero-config changelog says Go backends use Fluid [S2], but the Fluid docs’ “Available runtime support” list omits Go (it lists Node.js, Python, Edge, Bun, Rust) [S11]. Limits/pricing are documented for Functions generally. Assume Fluid, but verify in the dashboard after the first deploy.
- **Go per-instance concurrency:** not documented. “Optimized concurrency” is Node/Python-only; whether Go gets one or multiple in-flight requests per instance is unconfirmed.
- **Absolute working directory:** not documented by Vercel. Source shows `./user-server` and inherited cwd [S5]; `/var/task` is an AWS Lambda convention, not a Vercel statement.
- **Go version ceiling:** `go.mod` declares `go 1.26.3`; Vercel documents “latest supported” only for a missing directive and no explicit maximum [S1].
- **Streaming/SSE for Go:** plumbing advertises support, but public docs cover Node/Python only [S5, S14].
- **Health checks:** no primary source documents a platform HTTP health check. `/healthz` is a normal route; the 30 s port poll is internal readiness, not a user-facing check [S6].
- **Static `public/` output:** the Go framework declares `public` as its output directory [S3], but the interaction with a function-served `/static/*` path is not documented; verify on the first deployment whether duplicate static URLs appear.

---

## Sources

- **S1** Vercel, “Using the Go Runtime with Vercel Functions”, last_updated 2026-08-11 — https://vercel.com/docs/functions/runtimes/go
- **S2** Vercel Changelog, “Zero-configuration Go backend support”, 2026-04-02 — https://vercel.com/changelog/zero-configuration-go-backend-support
- **S3** vercel/vercel, `packages/frameworks/src/frameworks.ts` (Go entry), commit `c628be7`, 2026-09-08 — https://github.com/vercel/vercel/blob/c628be7835e03a965b93e9cf9e2bd5ac2acbf5eb/packages/frameworks/src/frameworks.ts
- **S4** vercel/vercel, `packages/go/src/entrypoint.ts` and `standalone-server.ts`, commit `c628be7` — https://github.com/vercel/vercel/tree/c628be7835e03a965b93e9cf9e2bd5ac2acbf5eb/packages/go/src
- **S5** vercel/vercel, `internals/ipc-proxy/src/index.ts` (`createStandaloneLambda`), commit `c628be7` — https://github.com/vercel/vercel/blob/c628be7835e03a965b93e9cf9e2bd5ac2acbf5eb/internals/ipc-proxy/src/index.ts
- **S6** vercel/vercel, `internals/ipc-proxy/bootstrap/proxy.go`, commit `c628be7` — https://github.com/vercel/vercel/blob/c628be7835e03a965b93e9cf9e2bd5ac2acbf5eb/internals/ipc-proxy/bootstrap/proxy.go
- **S7** Vercel, “Vercel Primitives” (Build Output API), last_updated 2025-03-04 — https://vercel.com/docs/build-output-api/primitives
- **S8** vercel/vercel, `packages/go/src/index.ts` (standalone branch), commit `c628be7` — https://github.com/vercel/vercel/blob/c628be7835e03a965b93e9cf9e2bd5ac2acbf5eb/packages/go/src/index.ts
- **S9** Vercel, “Runtimes”, last_updated 2026-08-12 — https://vercel.com/docs/functions/runtimes
- **S10** Vercel, “Static Configuration with vercel.json” (`functions.includeFiles`, `fluid`), last_updated 2026-08-14 — https://vercel.com/docs/project-configuration/vercel-json
- **S11** Vercel, “Fluid compute”, last_updated 2026-08-24 — https://vercel.com/docs/functions/fluid-compute
- **S12** Vercel, “Vercel Functions Limits”, last_updated 2026-08-24 — https://vercel.com/docs/functions/limitations
- **S13** Vercel, “Concurrency scaling”, last_updated 2026-08-11 — https://vercel.com/docs/functions/concurrency-scaling
- **S14** Vercel, “Streaming”, last_updated 2026-09-01 — https://vercel.com/docs/functions/streaming-functions
- **S15** Vercel, “Environments”, last_updated 2026-09-17 — https://vercel.com/docs/deployments/environments
- **S16** Vercel, “Deployment Protection on Vercel”, last_updated 2026-09-15 — https://vercel.com/docs/deployment-protection
- **S17** Vercel, “Promoting Deployments”, last_updated 2026-06-26 — https://vercel.com/docs/deployments/promoting-a-deployment
- **S18** Vercel, “Performing an Instant Rollback on a Deployment”, last_updated 2026-07-07 — https://vercel.com/docs/instant-rollback
- **S19** Vercel, “Adding & Configuring a Custom Domain”, last_updated 2026-09-16 — https://vercel.com/docs/domains/working-with-domains/add-a-domain
- **S20** Vercel, “Working with SSL Certificates”, last_updated 2026-09-16 — https://vercel.com/docs/domains/working-with-ssl
- **S21** Vercel, “Runtime Logs”, last_updated 2026-08-28 — https://vercel.com/docs/logs/runtime
- **S22** Vercel, “Limits”, last_updated 2026-09-16 — https://vercel.com/docs/limits
- **S23** Vercel, “Vercel Hobby Plan”, last_updated 2026-09-14 — https://vercel.com/docs/plans/hobby
- **S24** Vercel, “Fair Use Guidelines” (commercial usage), last_updated 2026-09-14 — https://vercel.com/docs/limits/fair-use-guidelines
- **S25** Vercel, “Fluid compute pricing”, last_updated 2026-06-16 — https://vercel.com/docs/functions/usage-and-pricing
- **S26** Vercel, “Configuring Maximum Duration for Vercel Functions”, last_updated 2026-08-24 — https://vercel.com/docs/functions/configuring-functions/duration
