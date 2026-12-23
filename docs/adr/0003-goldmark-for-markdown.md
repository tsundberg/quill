# ADR 0003: goldmark for Markdown

- Date: 2026-12-23
- Status: accepted

## Context

I do not want to spend energy on a Markdown to HTML converter. The part of
quill that is mine is embedding source files from GitHub.

## Decision

Quill reads the post, replaces the includes with their content, and hands the
resulting Markdown to a library that renders HTML. The library is goldmark v2.

It is MIT licensed like quill, actively maintained, follows CommonMark and
uses only the Go standard library.

Rejected:

- My own converter. Too much work for something that already exists.
- gomarkdown. Active, but its latest version is an untagged commit.
- blackfriday. No release since 2020.
- goldmark v1. Still maintained, but I have no old extensions that need it.

## Consequences

- My work is the preprocessing. It must produce valid Markdown, also when an
  included file contains code fences.
- An include that cannot be resolved must stop the run. goldmark would render
  it as an empty code block.
- goldmark decides what the HTML looks like. Quill only adds the page around it.
- Raw HTML in posts is dropped, which is the goldmark default. Images are
  written in Markdown, `![alt](file.png)`, not as `<img>` tags.
- goldmark v2 is young, first released in August 2026. It is pinned to v2.2.1
  in `go.mod`, and upgrading is a deliberate chore.
- A distributed binary must include the goldmark license text.
