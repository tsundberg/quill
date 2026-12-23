# Quill

[![CI](https://github.com/tsundberg/quill/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tsundberg/quill/actions/workflows/ci.yml)

Turns Markdown posts into HTML, embedding source files from GitHub at a specific commit.

## Documentation

- [Using](varar/using.md) — How to work with Quill
- [Include syntax](varar/include-syntax.md) — the `@github:` include directive, its selectors, and the fail-loud rules
- [Rendering includes](varar/include-rendering.md) — how includes render as HTML
- [Caching](varar/caching.md) — the on-disk cache
- [Command line](varar/cli.md) — the command-line contract

Read the oaths; they are the spec. Implementation follows them test-first.

## Running the tool

```sh
quill post.md
```

renders the Markdown post `post.md` as HTML in `post.html`, next to the post.
An existing `post.html` is overwritten. Included source files are fetched from GitHub at their pinned
commits and cached locally; pass `--cache-dir <dir>` to change where. The
full command-line contract is specified in [Command line](varar/cli.md).

## Stack

Go · [Varar](https://varar.dev) · [goldmark](https://github.com/yuin/goldmark)

Decisions recorded in

* [ADR 0001: Go CLI](docs/adr/0001-go-cli.md),
* [ADR 0002: Varar for documentation](docs/adr/0002-varar-documentation.md),
* [ADR 0003: goldmark for Markdown](docs/adr/0003-goldmark-for-markdown.md),
* [ADR 0004: Include examples in this repository](docs/adr/0004-include-examples-in-this-repository.md) and
* [ADR 0005: Only the content](docs/adr/0005-only-the-content.md).

## Development

Setup, build, and test instructions for developers live in the
[development guide](docs/development.md).
