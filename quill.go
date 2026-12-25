// Package quill turns Markdown posts into HTML, embedding source files from
// GitHub at pinned commits.
//
// The behavior is specified by the Varar oaths in varar/ — they are the only
// documentation for the tool. The examples that run are listed in varar.lock;
// the rest follows test-first (see docs/development.md).
package quill

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// Run is the seam the oath steps drive: it renders the post named by args to
// an HTML file next to the post and returns the process exit code. Cancelling
// ctx stops a run that watches the post.
func Run(ctx context.Context, args []string, errOut io.Writer) int {
	watching := len(args) > 0 && args[0] == "--watch"
	if watching {
		args = args[1:]
	}
	if len(args) != 1 {
		printLine(errOut, "usage: quill [--watch] <post.md>")
		return 1
	}
	post, err := os.ReadFile(args[0])
	if err == nil {
		if watching {
			err = watchPost(ctx, args[0], post, errOut)
		} else {
			err = createPage(args[0], post)
		}
	}
	if err != nil {
		printLine(errOut, "quill:", err)
		return 1
	}
	return 0
}

// printLine tells the user something on errOut. If that fails, there is nowhere
// left to report it, so the error is ignored.
func printLine(errOut io.Writer, words ...any) {
	_, _ = fmt.Fprintln(errOut, words...)
}

// createPage renders the post called name to an HTML file next to it.
func createPage(name string, post []byte) error {
	document, err := render(name, post)
	if err != nil {
		return err
	}
	page := strings.TrimSuffix(name, ".md") + ".html"
	return os.WriteFile(page, []byte(document), 0o644)
}

// watchInterval is the time between two looks at a watched post.
const watchInterval = 200 * time.Millisecond

// watchPost creates the HTML file for the post called name, and again each time
// its content differs from post, the content it had last, until ctx is
// cancelled. A post that fails to render is reported on errOut, and the last
// HTML file stays.
func watchPost(ctx context.Context, name string, post []byte, errOut io.Writer) error {
	for {
		if err := createPage(name, post); err != nil {
			printLine(errOut, "quill:", err)
		}
		saved := post
		for bytes.Equal(saved, post) {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(watchInterval):
			}
			content, err := os.ReadFile(name)
			if errors.Is(err, fs.ErrNotExist) {
				continue // some editors move the old file away while they save
			}
			if err != nil {
				return err
			}
			saved = content
		}
		post = saved
	}
}

// moreMarker ends the introduction of a post. Blog platforms look for it.
const moreMarker = "<!--more-->"

// render turns a post into HTML: only the content, without a page around it.
// Includes become Markdown first, so goldmark renders them like the rest. The
// name of the post is only used in errors.
func render(name string, post []byte) (string, error) {
	post, err := resolveIncludes(name, post)
	if err != nil {
		return "", err
	}
	htmlRenderer := html.New(html.WithNodeRendererDecorator(ast.KindHTMLBlock, keepMoreMarker))
	var content strings.Builder
	if err := htmlRenderer.Render(&content, post, parser.New().Parse(post)); err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return content.String(), nil
}

// keepMoreMarker writes an HTML block that is exactly the more marker, and
// leaves all other raw HTML to next, which drops it.
func keepMoreMarker(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(w io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
		block := node.(*ast.HTMLBlock)
		if strings.TrimSpace(block.Value.Str(source)) != moreMarker {
			return next.Render(w, source, node, entering, rc)
		}
		if entering {
			if _, err := io.WriteString(w, moreMarker+"\n"); err != nil {
				return ast.WalkStop, err
			}
		}
		return ast.WalkContinue, nil
	})
}
