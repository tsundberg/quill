package quill_test

import (
	"testing"

	"github.com/tsundberg/quill"
	"github.com/varar-dev/varar/go/gotest"
)

// TestVarar runs every Markdown oath matched by varar.config.json as a Go
// subtest — one per example — through the gotest adapter.
func TestVarar(t *testing.T) {
	gotest.Run(t, ".", quill.BuildRegistry, quill.Context)
}
