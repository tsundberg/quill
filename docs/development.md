# Development

This page is for developers of quill. Users only need the
[oaths](../varar/) — they are the tool's only documentation.

## Getting Go running on your computer

quill is written in Go, so you need the Go toolchain to build and test it.
You do not need to know Go to follow these steps.

1. **Install Go.** On macOS with Homebrew:

   ```sh
   brew install go
   ```

   Or use the installer from <https://go.dev/dl/>.

2. **Check that Go runs:**

   ```sh
   go version
   ```

   Expected output looks like `go version go1.27.5 darwin/arm64`. If the
   command is not found, restart your terminal so the new PATH takes effect.

3. **Run the tests** from the project directory:

   ```sh
   cd ~/projects/quill
   go test
   ```

   `go test` compiles the project and runs every test, including the Varar
   oaths in `varar/` — each Markdown example is a test. `go test -v` lists
   every example by name.

4. **Build the binary, then run it:**

   ```sh
   go build ./cmd/quill
   ./quill post.md
   ```

   `go build` compiles the CLI into a single static binary named `quill` in
   the project root (gitignored); `./quill post.md` runs that binary and
   creates `post.html` next to the post. `go run ./cmd/quill post.md` is the shortcut that
   compiles and runs in one step without leaving a binary behind.

Go concepts you will meet immediately: `go.mod` declares the module and its
dependencies (no separate dependency manager); `go test` runs all `_test.go`
files; `go build` produces one static binary with no runtime to install.

5. **Set up Git hooks** (once per clone):

   ```sh
   git config core.hooksPath scripts/hooks
   ```

   This installs the pre-push hook that lints commit messages for AI
   attribution before every push. CI runs the same lint as a backstop.

## Workflow

- Test-first: oaths first (red), implementation (green), then review.
  Supervisor / worker / lawyer agent roles; agent rules will be included from
  tsundberg/tage at a pinned commit once quill can include files itself.
- Not every oath is bound yet. `varar.lock` lists the examples that run; their
  steps are in `oaths.steps.go`.
  The guard test `TestOathExamplesAreBound` is restored when binding starts
  (see `rules/tdd.md`).
- `scripts/smoke-oaths.sh` proves the suite can fail: it injects a plausible
  defect and, once oath examples are bound, a reworded oath sentence into a
  temporary copy and expects red. CI runs it on every push.
- `varar.lock` is Varar's drift baseline — commit it. `VARAR_UPDATE=1 go test`
  accepts drift.
- The oaths fetch their pinned fixtures from GitHub on first run, then run
  from the local cache.
- Binding note (verified in the Go port): cucumber `{string}` captures
  double-quoted cells, not backticked ones — the oaths' backticked directive
  cells need literal backticks in the pattern plus a parameter type that
  matches bare text, or custom parameter types. This is the first open
  exploration item for the implementation phase.

## Upgrading Varar

The dependency is pinned to a specific version in `go.mod` (currently
v0.10.1); plain `go build`/`go test` never change it. Upgrading is a
deliberate chore:

```sh
go get github.com/varar-dev/varar/go@vX.Y.Z
go mod tidy
go test
```

Commit the changed `go.mod` and `go.sum` together.
