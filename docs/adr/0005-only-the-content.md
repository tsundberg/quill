# ADR 0005: Only the content

- Date: 2026-12-23
- Status: accepted

## Context

My blog platform puts each post in a page of its own. It adds the head, the
title and the heading. Quill wrote a complete page, which would end up inside
another page.

## Decision

Quill writes only the content of the post. This replaces the sentence in
ADR 0003 that says quill adds the page around it. The rest of ADR 0003 stands.

Rejected:

- Keep writing a complete page. My blog cannot use it.
- An option for both. I have no use for a complete page today.

## Consequences

- The HTML file is not a complete page. It needs something around it.
- Quill no longer needs to find or escape a title.
- A post for my blog should not start with a level 1 heading, since the
  platform adds one.
