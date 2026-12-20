// Command quill is the CLI entry point: quill <post.md> [--cache-dir <dir>].
package main

import (
	"fmt"

	"github.com/tsundberg/quill"
)

func main() {
	// Hello-world milestone: print the greeting. The real render path
	// (quill.Run) comes later, driven by the oaths in varar/.
	fmt.Println(quill.Hello())
}
