# ADR 0006: An empty cache for each test run

- Date: 2026-12-25
- Status: accepted

## Context

Quill now keeps the files it has fetched from GitHub. ADR 0002 and ADR 0004 say
that the oaths fetch their files the first time and then use that cache. With a
filled cache, the oaths stay green on my computer even if fetching or saving is
broken.

## Decision

Each test run starts with an empty cache in a temporary home directory. This
replaces the sentences about the local cache in ADR 0002 and about the network
in ADR 0004. The rest of both ADRs stands.

Rejected:

- Use my own cache. The oaths would not show that quill can fetch.
- An empty cache for each example. More work, and each run already has to fetch.

## Consequences

- The tests need the network every time they run.
- The tests never read or change the files quill has fetched for me.
- Every run on my computer checks fetching, not only the runs in CI.
