package quill

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/varar-dev/varar/go/varar"
)

// registerUsing binds varar/using.md: it saves the post in a temporary
// directory, runs quill on it through Run, and compares the file quill creates
// with the HTML in the oath.
func registerUsing(s *varar.Steps[Ctx]) {
	s.Stimulus("Write a post in a file called {string}:",
		func(ctx Ctx, name, post string) (Ctx, error) {
			dir, err := os.MkdirTemp("", "quill-oath-")
			if err != nil {
				return ctx, err
			}
			ctx.Dir = dir
			return ctx, os.WriteFile(filepath.Join(dir, name), []byte(post), 0o644)
		})

	s.Sensor("Running `quill {word}` creates a file called {string} with this content:",
		func(ctx Ctx, post, page, _ string) (string, string, string, error) {
			defer os.RemoveAll(ctx.Dir)
			Run([]string{filepath.Join(ctx.Dir, post)}, io.Discard, io.Discard)
			// A missing file reads as empty, so it fails the comparison with the oath.
			html, _ := os.ReadFile(filepath.Join(ctx.Dir, page))
			return post, page, string(html), nil
		})

	s.Sensor("Running `quill {word}` creates no HTML file, exits `{int}` and prints this on stderr:",
		func(ctx Ctx, post string, _ int, _ string) (string, int, string, error) {
			defer os.RemoveAll(ctx.Dir)
			message, code := runQuill(filepath.Join(ctx.Dir, post))
			if pages, _ := filepath.Glob(filepath.Join(ctx.Dir, "*.html")); len(pages) > 0 {
				return "", 0, "", fmt.Errorf("quill created %v", pages)
			}
			// The user types the bare file name, so leave out the temporary directory.
			message = strings.ReplaceAll(message, ctx.Dir+string(filepath.Separator), "")
			return post, code, message + "\n", nil
		})
}

// Placeholder step bindings — one register function per oath, named after it.
// The worker replaces these with real stimuli and sensors that drive Run.
// Until then no example in these oaths is bound.
//
// Binding note (verified in the Go port): cucumber {string} captures
// double-quoted cells, not backticked ones — the oaths' backticked directive
// cells need literal backticks in the pattern plus a parameter type that
// matches bare text, or custom parameter types.
func registerIncludeSyntax(s *varar.Steps[Ctx])    {}
func registerIncludeRendering(s *varar.Steps[Ctx]) {}
func registerCaching(s *varar.Steps[Ctx])          {}

// registerCli binds varar/cli.md: it runs quill through Run and compares what
// the user sees, the message on stderr and the exit code, with the oath.
func registerCli(s *varar.Steps[Ctx]) {
	s.Sensor("Running `quill <post.md>` writes the rendered HTML to a file next to the post and exits `{int}`.",
		func(ctx Ctx, _ int) (int, error) {
			dir, err := os.MkdirTemp("", "quill-oath-")
			if err != nil {
				return 0, err
			}
			defer os.RemoveAll(dir)
			post := filepath.Join(dir, "post.md")
			if err := os.WriteFile(post, []byte("A post.\n"), 0o644); err != nil {
				return 0, err
			}
			_, code := runQuill(post)
			_, err = os.Stat(filepath.Join(dir, "post.html"))
			return code, err
		})

	s.Sensor("Running `quill` without a post prints {string} on stderr and exits `{int}`.",
		func(ctx Ctx, _ string, _ int) (string, int, error) {
			message, code := runQuill()
			return message, code, nil
		})

	s.Sensor("Running `quill {word} {word}` prints {string} on stderr and exits `{int}`.",
		func(ctx Ctx, first, second, _ string, _ int) (string, string, string, int, error) {
			message, code := runQuill(first, second)
			return first, second, message, code, nil
		})

	s.Sensor("Running `quill {word}` prints {string} on stderr, exits `{int}` and creates no HTML file.",
		func(ctx Ctx, post, _ string, _ int) (string, string, int, error) {
			dir, err := os.MkdirTemp("", "quill-oath-")
			if err != nil {
				return "", "", 0, err
			}
			defer os.RemoveAll(dir)
			message, code := runQuill(filepath.Join(dir, post))
			if pages, _ := filepath.Glob(filepath.Join(dir, "*.html")); len(pages) > 0 {
				return "", "", 0, fmt.Errorf("quill created %v", pages)
			}
			// The user types the bare file name, so leave out the temporary directory.
			message = strings.ReplaceAll(message, dir+string(filepath.Separator), "")
			return post, message, code, nil
		})
}

// runQuill runs quill with args and returns what the user sees when it fails:
// the message on stderr, without surrounding whitespace, and the exit code.
func runQuill(args ...string) (message string, code int) {
	var errOut strings.Builder
	code = Run(args, io.Discard, &errOut)
	return strings.TrimSpace(errOut.String()), code
}
