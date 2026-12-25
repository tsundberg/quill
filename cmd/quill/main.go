// Command quill is the CLI entry point: quill [--watch] <post.md>.
package main

import (
	"context"
	"os"

	"github.com/tsundberg/quill"
)

func main() {
	os.Exit(quill.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
