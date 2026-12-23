// Package quill turns Markdown posts into HTML, embedding source files from
// GitHub at pinned commits.
//
// The behavior is specified by the Varar oaths in varar/ — they are the only
// documentation for the tool. The examples that run are listed in varar.lock;
// the rest follows test-first (see README).
package quill

import (
	"fmt"
	stdhtml "html"
	"io"
	"os"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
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

// render turns a post into a complete HTML document. goldmark renders the
// body; the first level 1 heading also names the document. A post without one
// gets no title element.
func render(post []byte) (string, error) {
	doc := parser.New().Parse(post)
	var body strings.Builder
	if err := html.New().Render(&body, post, doc); err != nil {
		return "", err
	}
	var titleLine string
	if text := title(post, doc); text != "" {
		titleLine = "    <title>" + stdhtml.EscapeString(text) + "</title>\n"
	}
	return `<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
` + titleLine + `  </head>
  <body>
` + body.String() + `  </body>
</html>
`, nil
}

// title returns the text of the first level 1 heading without its markup, or
// an empty string when the post has no such heading.
func title(post []byte, doc ast.Node) string {
	for node := range doc.Children() {
		if heading, ok := node.(*ast.Heading); ok && heading.Level == 1 {
			return plainText(post, heading)
		}
	}
	return ""
}

// plainText joins the text, code and link addresses in node on one line,
// leaving out the markup.
func plainText(post []byte, node ast.Node) string {
	var text strings.Builder
	for child := range node.Children() {
		switch child := child.(type) {
		case *ast.Text:
			text.WriteString(child.Value.Value(post))
			if child.SoftLineBreak() || child.HardLineBreak() {
				text.WriteString(" ")
			}
		case *ast.CodeSpan:
			text.WriteString(child.Value.Value(post))
		case *ast.AutoLink:
			text.WriteString(child.Label.Value(post))
		default:
			text.WriteString(plainText(post, child))
		}
	}
	return text.String()
}
