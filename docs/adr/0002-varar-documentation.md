# ADR 0002: Varar for documentation

- Date: 2026-12-20
- Status: accepted

## Context

I want documentation that fails when the code stops doing what it says.
Prose docs drift out of sync.

## Decision

Varar (varar.dev). The oaths in `varar/` are the tool's only documentation;
the README only points at them.

## Consequences

- Go module `github.com/varar-dev/varar/go` pinned to v0.10.1 in `go.mod`;
  upgrading is a deliberate chore I run myself.
- Oath fixtures are external GitHub files pinned by commit SHA; fetched on
  first run, then served from the local cache.
- `varar.lock` is the drift baseline — commit it.
- `{string}` captures double-quoted cells, not backticked ones.
