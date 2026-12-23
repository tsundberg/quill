package quill

import (
	"io"
	"os"
	"path/filepath"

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
func registerCli(s *varar.Steps[Ctx])              {}
