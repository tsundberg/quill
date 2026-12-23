package quill

import (
	"errors"
	"testing"
)

func TestCodeWithoutFinalLineBreakStillEndsTheCodeBlock(t *testing.T) {
	got := codeBlock([]byte("last line"))

	want := "```\nlast line\n```"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLineRangeStartingAtLineZeroIsInvalid(t *testing.T) {
	_, err := selectLines([]byte("first\nsecond\n"), "0", "2")

	if !errors.Is(err, errLineRange) {
		t.Errorf("got %v, want %v", err, errLineRange)
	}
}
