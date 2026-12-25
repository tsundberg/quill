package quill

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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

// Some editors move the old file away before they write the new one.
func TestWatchedPostThatIsGoneForAMomentIsRenderedWhenItIsBack(t *testing.T) {
	dir := t.TempDir()
	post := filepath.Join(dir, "post.md")
	page := filepath.Join(dir, "post.html")
	if err := os.WriteFile(post, []byte("# Before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	quill := &watch{ctx: ctx, stop: stop}
	t.Cleanup(func() {
		if err := quill.Close(); err != nil {
			t.Error(err)
		}
	})
	startWatching(Ctx{Dir: dir, Watch: quill}, "post.md")
	waitForPage(page, "<h1>Before</h1>\n")

	if err := os.Rename(post, post+"~"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * watchInterval) // long enough for quill to notice
	if err := os.WriteFile(post, []byte("# After\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	want := "<h1>After</h1>\n"
	got := waitForPage(page, want)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWatchingAPostThatDoesNotExistIsAnError(t *testing.T) {
	post := filepath.Join(t.TempDir(), "missing.md")
	// A quill that waits for the post is stopped, and then exits with 0.
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	var errOut strings.Builder

	gotCode := Run(ctx, []string{"--watch", post}, &errOut)

	gotMessage := errOut.String()
	wantMessage, wantCode := "quill: open "+post+": no such file or directory\n", 1
	if gotMessage != wantMessage || gotCode != wantCode {
		t.Errorf("got %q and exit code %d, want %q and exit code %d", gotMessage, gotCode, wantMessage, wantCode)
	}
}

func TestWatchingWithoutAPostIsAnError(t *testing.T) {
	gotMessage, gotCode := runQuill("--watch")

	wantMessage, wantCode := "usage: quill [--watch] <post.md>", 1
	if gotMessage != wantMessage || gotCode != wantCode {
		t.Errorf("got %q and exit code %d, want %q and exit code %d", gotMessage, gotCode, wantMessage, wantCode)
	}
}
