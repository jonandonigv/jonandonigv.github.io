---
title: "How Go 1.22 ServeMux Routing Actually Works"
date: 2026-07-20
type: deepdive
summary: "Pattern precedence, wildcards and method matching in the stdlib ServeMux — everything this site's router relies on."
tags: [go, http]
---
Go 1.22 turned the humble `http.ServeMux` into a real router. This site uses
nothing else, so let's look at what it actually gives you.

## Method and host patterns

Patterns can carry a method and path variables:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /blog/{type}/{slug}", postHandler)
mux.HandleFunc("GET /blog/series/{series}", seriesHandler)
```

A request is matched by method first, then by pattern specificity.

## Specificity rules

When two patterns overlap, the **more specific** one wins. In the example
above, `/blog/series/build` matches both `series/{series}` and `{type}/{slug}`,
but the literal segment `series` beats the wildcard `{type}` — so the series
handler gets it. No registration-order games, no surprises.

## Trailing-slash subtrees

`GET /static/` (note the slash) matches the whole subtree, which is how this
site serves `public/` under `/static/`.

The takeaway: for a server-rendered site with a handful of routes, the stdlib
mux is no longer the reason to reach for a third-party router.
