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

	"github.com/yuin/goldmark/v2/parser"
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
	document, err := render(post)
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

// render turns a post into HTML: only the content, without a page around it.
func render(post []byte) (string, error) {
	var content strings.Builder
	if err := html.New().Render(&content, post, parser.New().Parse(post)); err != nil {
		return "", err
	}
	return content.String(), nil
}
