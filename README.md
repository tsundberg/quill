# Quill

[![CI](https://github.com/tsundberg/quill/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tsundberg/quill/actions/workflows/ci.yml)

Turns Markdown posts into HTML, embedding source files from GitHub at a specific commit.

## Documentation

- [Using](varar/using.md) — How to work with Quill
- [Command line](varar/cli.md) — the command-line contract
- [Broken includes](varar/broken-includes.md) — what quill says when an include is broken

## Installing

Quill needs [Go](https://go.dev/dl/). On a Mac with Homebrew, `brew install go`
installs it. Then install quill:

```sh
go install github.com/tsundberg/quill/cmd/quill@latest
```

Go puts the program in `~/go/bin`. If your terminal answers `command not found:
quill`, add that folder to your path and try again:

```sh
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

Run the same `go install` command again to get the latest version.

## Running the tool

```sh
quill --watch post.md
```

renders the Markdown post `post.md` as HTML in `post.html`, next to the post,
and again each time you save the post. Press Ctrl+C to stop. Leave out `--watch`
to render the post only once.

An existing `post.html` is overwritten. Included source files are fetched from
GitHub at their pinned commits. The full command-line contract is specified in
[Command line](varar/cli.md).

What quill might do later is listed in [Ideas](docs/ideas.md).

## Stack

Go · [Varar](https://varar.dev) · [goldmark](https://github.com/yuin/goldmark)

Decisions recorded in

* [ADR 0001: Go CLI](docs/adr/0001-go-cli.md),
* [ADR 0002: Varar for documentation](docs/adr/0002-varar-documentation.md),
* [ADR 0003: goldmark for Markdown](docs/adr/0003-goldmark-for-markdown.md),
* [ADR 0004: Include examples in this repository](docs/adr/0004-include-examples-in-this-repository.md),
* [ADR 0005: Only the content](docs/adr/0005-only-the-content.md) and
* [ADR 0006: An empty cache for each test run](docs/adr/0006-an-empty-cache-for-each-test-run.md).

## Development

Setup, build, and test instructions for developers live in the
[development guide](docs/development.md).
