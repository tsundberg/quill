# ADR 0001: Go CLI

- Date: 2026-12-20
- Status: accepted

## Context

I want to learn Go and ship one executable binary. Java was only considered
because I know it well.

## Decision

Go. CLI in `cmd/quill`, the rest in the root package. The oaths in `varar/`
run under `go test`.

## Consequences

- One static binary.
- `go test` passes vacuously with no bound oath examples, so the guard test
  `TestOathExamplesAreBound` keeps the build red until one is bound.
