// Command quill is the CLI entry point: quill <post.md>.
package main

import (
	"os"

	"github.com/tsundberg/quill"
)

func main() {
	os.Exit(quill.Run(os.Args[1:], os.Stdout, os.Stderr))
}
