// Package quill turns Markdown posts into HTML, embedding source files from
// GitHub at pinned commits.
//
// The behavior is specified by the Varar oaths in varar/ — they are the only
// documentation for the tool. This stub fails every render until the
// implementation follows the oaths test-first (see README).
package quill

import "io"

// Run is the seam the oath steps drive: it renders the post named by args to
// out and returns the process exit code.
func Run(args []string, out, errOut io.Writer) int {
	io.WriteString(errOut, "quill: not implemented yet — the oaths in varar/ are the specification\n")
	return 1
}
