package quill_test

import (
	"testing"

	"github.com/tsundberg/quill"
	"github.com/varar-dev/varar/go/gotest"
)

// TestVarar runs every Markdown oath matched by varar.config.json as a Go
// subtest — one per example — through the gotest adapter. The run has a home
// directory of its own, so it starts with an empty cache and leaves the files
// that quill has fetched for the user alone.
func TestVarar(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	gotest.Run(t, ".", quill.BuildRegistry, quill.Context)
}
