package quill

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yuin/goldmark/v2/parser"
)

func TestForcedLineBreakInHeadingBecomesSpaceInTitle(t *testing.T) {
	post := []byte("First line\\\nsecond line\n===\n")

	got := title(post, parser.New().Parse(post))

	want := "First line second line"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHTMLFileThatCannotBeWrittenIsAnError(t *testing.T) {
	dir := t.TempDir()
	post := filepath.Join(dir, "hello.md")
	if err := os.WriteFile(post, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A directory with the name of the HTML file is in the way.
	page := filepath.Join(dir, "hello.html")
	if err := os.Mkdir(page, 0o755); err != nil {
		t.Fatal(err)
	}

	gotMessage, gotCode := runQuill(post)

	wantMessage, wantCode := "quill: open "+page+": is a directory", 1
	if gotMessage != wantMessage || gotCode != wantCode {
		t.Errorf("got %q and exit code %d, want %q and exit code %d", gotMessage, gotCode, wantMessage, wantCode)
	}
}
