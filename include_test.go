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

func TestSpacesAtTheEndOfAnIncludeAreIgnored(t *testing.T) {
	include := "```@github:owner/repo@short:path  \n```  "

	_, _, err := resolveInclude([]byte(include))

	// Quill has read the whole include when it complains about the commit.
	if !errors.Is(err, errShortCommit) {
		t.Errorf("got %v, want %v", err, errShortCommit)
	}
}

func TestIncludeAfterAListWithCodeIsFound(t *testing.T) {
	post := "- ```java\n  int a;\n  ```\n\n```@github:owner/repo@short:path\n```\n"

	_, err := resolveIncludes("post.md", []byte(post))

	// Quill has found the include when it complains about the commit.
	if !errors.Is(err, errShortCommit) {
		t.Errorf("got %v, want %v", err, errShortCommit)
	}
}
