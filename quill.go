// Package quill turns Markdown posts into HTML, embedding source files from
// GitHub at pinned commits.
//
// The behavior is specified by the Varar oaths in varar/ — they are the only
// documentation for the tool. The examples that run are listed in varar.lock;
// the rest follows test-first (see README).
package quill

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// Run is the seam the oath steps drive: it renders the post named by args to
// an HTML file next to the post and returns the process exit code.
func Run(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: quill <post.md>")
		return 1
	}
	post, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(errOut, "quill:", err)
		return 1
	}
	document, err := render(args[0], post)
	if err != nil {
		fmt.Fprintln(errOut, "quill:", err)
		return 1
	}
	page := strings.TrimSuffix(args[0], ".md") + ".html"
	if err := os.WriteFile(page, []byte(document), 0o644); err != nil {
		fmt.Fprintln(errOut, "quill:", err)
		return 1
	}
	return 0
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
