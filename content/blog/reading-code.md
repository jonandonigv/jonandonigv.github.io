---
title: "Reading code is a skill"
date: 2026-01-20
type: essay
summary: "How to read unfamiliar codebases, with a small example."
---

An essay about reading code. The argument stands without the snippet, but the snippet helps.

## Start at the edges

Read the entry points first. Find `main`, find the router, find the handler.

```go
func main() {
    http.HandleFunc("/", handler)
    http.ListenAndServe(":8080", nil)
}
```

## Follow the data

Trace one request end to end before reading any utility code.

## Stop when bored

If a file doesn't change your mental model, skip it.
