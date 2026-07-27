---
title: "Building This Site, Part 2: Handlers and htmx"
date: 2026-07-15
type: project
series: building-this-site
seriesPart: 2
summary: "Thin handlers, one renderer, and blog filters that work with and without JavaScript."
tags: [go, htmx]
---
Part 2 of the series about building this site: the HTTP layer.

## Thin handlers

Every handler follows the same shape: parse the request, ask
`internal/content` for data, render a template. All the logic worth testing
lives in the content package, so handler tests are just status-code and
body-contains assertions over `httptest`.

## The htmx trick

The blog filter chips are plain links to `/blog?type=deepdive`. With
JavaScript enabled, htmx intercepts them and the handler returns only the
post-list fragment:

```go
if r.Header.Get("HX-Request") == "true" {
    s.renderPartial(w, http.StatusOK, "post_list.html", data)
    return
}
s.render(w, http.StatusOK, "blog_list.html", data)
```

Without JavaScript, the same links load the full page. One endpoint, two
render modes, zero client-side state.

## Rendering safely

Pages render into a buffer first; only a successful render gets written to the
response. A template error becomes a clean 500, never a half-sent page.
