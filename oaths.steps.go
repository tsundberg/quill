package quill

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/varar-dev/varar/go/varar"
)

// registerUsing binds varar/using.md and varar/broken-includes.md: it saves the
// post in a temporary directory, runs quill on it through Run, and compares the
// file quill creates, or the error it prints, with the oath.
func registerUsing(s *varar.Steps[Ctx]) {
	s.Stimulus("Say you have a post called {string}:",
		func(ctx Ctx, name, post string) (Ctx, error) {
			dir, err := ctx.Watch.makeDir()
			if err != nil {
				return ctx, err
			}
			ctx.Dir = dir
			return ctx, os.WriteFile(filepath.Join(dir, name), []byte(post), 0o644)
		})

	s.Sensor("`quill {word}` turns it into {string}:",
		func(ctx Ctx, post, page, _ string) (string, string, string, error) {
			Run(context.Background(), []string{filepath.Join(ctx.Dir, post)}, io.Discard)
			return post, page, readPage(filepath.Join(ctx.Dir, page)), nil
		})

	s.Sensor("Running `quill {word}` creates no HTML file, exits `{int}` and prints this on stderr:",
		func(ctx Ctx, post string, _ int, _ string) (string, int, string, error) {
			message, code := runQuill(filepath.Join(ctx.Dir, post))
			return post, code, withoutDir(message, ctx.Dir) + "\n", noPages(ctx.Dir)
		})

	s.Sensor("`quill --watch {word}` starts by creating {string}:",
		func(ctx Ctx, post, page, want string) (string, string, string, error) {
			startWatching(ctx, post)
			return post, page, waitForPage(filepath.Join(ctx.Dir, page), want), nil
		})

	s.Sensor("`quill --watch {word}` creates no HTML file and prints this on stderr:",
		func(ctx Ctx, post, want string) (string, string, error) {
			startWatching(ctx, post)
			message := waitForMessage(ctx, want)
			return post, message, noPages(ctx.Dir)
		})

	savePost := func(ctx Ctx, name, post string) (Ctx, error) {
		return ctx, os.WriteFile(filepath.Join(ctx.Dir, name), []byte(post), 0o644)
	}
	s.Stimulus("Then you save {string} with a new line:", savePost)
	s.Stimulus("Then you save {string} with a broken include:", savePost)
	s.Stimulus("Then you save {string} with the include fixed:", savePost)

	s.Sensor("Quill keeps running and prints this on stderr:",
		func(ctx Ctx, want string) (string, error) {
			return waitForMessage(ctx, want), nil
		})

	s.Sensor("The last HTML that worked is still in {string}:",
		func(ctx Ctx, page, _ string) (string, string, error) {
			return page, readPage(filepath.Join(ctx.Dir, page)), nil
		})

	s.Sensor("Without running quill again, {string} becomes:",
		func(ctx Ctx, page, want string) (string, string, error) {
			return page, waitForPage(filepath.Join(ctx.Dir, page), want), nil
		})
}

// startWatching runs quill --watch on post in the background, until the example
// ends.
func startWatching(ctx Ctx, post string) {
	ctx.Watch.running.Go(func() {
		Run(ctx.Watch.ctx, []string{"--watch", filepath.Join(ctx.Dir, post)}, &ctx.Watch.errOut)
	})
}

// waitForMessage gives a quill that runs in the background time to print want on
// stderr. It returns what quill has printed in the end, also when that is not
// want.
func waitForMessage(ctx Ctx, want string) string {
	return waitFor(want, func() string {
		return withoutDir(ctx.Watch.errOut.String(), ctx.Dir)
	})
}

// waitForPage gives a quill that runs in the background time to write want to
// page. It returns what the page holds in the end, also when that is not want.
func waitForPage(page, want string) string {
	return waitFor(want, func() string { return readPage(page) })
}

// readPage returns the content of page. A missing file reads as empty, so it
// fails the comparison with the oath.
func readPage(page string) string {
	html, _ := os.ReadFile(page)
	return string(html)
}

// waitFor reads until it gets want, or until the time is up. It returns what it
// read last.
func waitFor(want string, read func() string) string {
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := read()
		if got == want || time.Now().After(deadline) {
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// registerCli binds varar/cli.md: it runs quill through Run and compares what
// the user sees, the message on stderr and the exit code, with the oath. It also
// checks where quill keeps the files it has fetched.
func registerCli(s *varar.Steps[Ctx]) {
	s.Sensor("Running `quill <post.md>` writes the rendered HTML to a file next to the post and exits `{int}`.",
		func(ctx Ctx, _ int) (int, error) {
			dir, err := ctx.Watch.makeDir()
			if err != nil {
				return 0, err
			}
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
			dir, err := ctx.Watch.makeDir()
			if err != nil {
				return "", "", 0, err
			}
			message, code := runQuill(filepath.Join(dir, post))
			return post, withoutDir(message, dir), code, noPages(dir)
		})

	// The location can only be checked for the system that runs the tests. The
	// others are returned as the oath has them.
	s.Sensor("The copies are kept in `{word}` on a Mac, `{word}` on Linux and `{word}` on Windows.",
		func(ctx Ctx, mac, linux, windows string) (string, string, string, error) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", "", "", err
			}
			file, err := cachedFile("any address")
			got := strings.Replace(filepath.Dir(file), home, "~", 1)
			switch runtime.GOOS {
			case "darwin":
				mac = got
			case "linux":
				linux = got
			}
			return mac, linux, windows, err
		})
}

// withoutDir leaves the temporary directory dir out of message, since the user
// types the bare file name.
func withoutDir(message, dir string) string {
	return strings.ReplaceAll(message, dir+string(filepath.Separator), "")
}

// noPages returns an error if quill has created an HTML file in dir.
func noPages(dir string) error {
	if pages, _ := filepath.Glob(filepath.Join(dir, "*.html")); len(pages) > 0 {
		return fmt.Errorf("quill created %v", pages)
	}
	return nil
}

// runQuill runs quill with args and returns what the user sees when it fails:
// the message on stderr, without surrounding whitespace, and the exit code.
func runQuill(args ...string) (message string, code int) {
	var errOut strings.Builder
	code = Run(context.Background(), args, &errOut)
	return strings.TrimSpace(errOut.String()), code
}
