package quill

import "testing"

func TestCodeWithoutFinalLineBreakStillEndsTheCodeBlock(t *testing.T) {
	got := codeBlock([]byte("last line"))

	want := "```\nlast line\n```"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
