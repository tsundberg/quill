# ADR 0004: Include examples in this repository

- Date: 2026-12-23
- Status: accepted

## Context

The oaths about includes read files from GitHub at a pinned commit. Today they
use files in `varar-dev/varar` and `varar-dev/varar-examples`. I cannot push to
those repositories. If one is deleted, renamed or made private, my
documentation and my build break and I cannot fix them.

## Decision

The files that the oaths include live in `testdata/includes/` in this
repository. The oaths fetch them from GitHub at a pinned commit, like any other
include. This replaces the external files described in ADR 0002. The rest of
ADR 0002 stands.

Rejected:

- Keep the external files. They are out of my control.
- A separate repository for the examples. One more thing to maintain, and the
  examples are only used here.
- Read the files from disk in the oaths. That would not show that quill can
  fetch from GitHub.

## Consequences

- The files must be pushed before an oath can pin their commit. A new example
  takes two pushes.
- Changing a file in `testdata/includes/` does not change what the oaths read.
  They keep reading the pinned version until the pin is moved.
- The history that holds a pinned commit must never be rewritten.
- The oaths still need the network the first time they run.
- The oaths move from the external files one section at a time, as each section
  is implemented.
