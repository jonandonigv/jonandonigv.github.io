# Static assets served by the Go handler

**Status:** accepted (2026-10-23)

`/static/` is served by the Go server from the embedded `public/` filesystem. On Vercel this makes every CSS, JS, image and favicon request a function invocation rather than a CDN hit. We accept that cost for 2.0 to keep one asset path, one cache-busting mechanism and no Vercel-specific static configuration.

## Considered options

- **Vercel's static output / CDN** — cheaper per request, but splits assets from the binary and adds a deployment configuration path that behaves differently in dev and preview.
- **A third-party CDN** — another account, another cache to purge, no launch value.
- **Go handler (chosen)** — identical locally and in production; startup content hashing gives every CSS/JS file an immutable URL.

## Consequences

- Asset traffic counts against the 1M monthly invocations. At personal-site volume this is far below the ceiling; the dashboard check in the deployment gate records actual usage.
- Startup hashing plus a query-versioned URL (`?v=<8 hex>`) allows `Cache-Control: immutable` on versioned requests and a short max-age otherwise. There is no build step and no hashed filenames.
- Moving assets to the CDN later is a deployment change, not an application rewrite: templates already emit versioned URLs.
- Reversing this decision is easy technically, but the accepted cost is recorded because a future reader will otherwise assume a static file should never invoke a function.
