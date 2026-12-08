---
title: "Second blog post"
date: 2026-02-10
type: blog
summary: "Linked to DistribKV, with a code sample."
project: distribkv
---

This post is linked to the DistribKV project.

## Reading the Raft log

```go
type LogEntry struct {
    Term    int
    Index   int
    Command []byte
}

func (r *Raft) appendEntries(entries []LogEntry) {
    for _, e := range entries {
        r.log = append(r.log, e)
    }
}
```

## Why it matters

Short note. The copy button should appear on each block.
