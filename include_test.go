package quill

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestFileThatWasFetchedBeforeNeedsNoNetwork(t *testing.T) {
	useEmptyCache(t)
	repo, commit, path := []byte("owner/repo"), bytes.Repeat([]byte("a"), 40), []byte("path")
	fakeGitHub(t, reply(http.StatusOK, "content\n"))
	if _, err := fetchFile(repo, commit, path); err != nil {
		t.Fatal(err)
	}
	fakeGitHub(t, noNetwork)

	got, err := fetchFile(repo, commit, path)

	want := "content\n"
	if string(got) != want || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

func TestSameFileAtAnotherCommitIsFetchedAgain(t *testing.T) {
	useEmptyCache(t)
	fakeGitHub(t, func(request *http.Request) (*http.Response, error) {
		return reply(http.StatusOK, request.URL.Path)(request)
	})
	repo, path := []byte("owner/repo"), []byte("path")
	if _, err := fetchFile(repo, bytes.Repeat([]byte("a"), 40), path); err != nil {
		t.Fatal(err)
	}

	got, err := fetchFile(repo, bytes.Repeat([]byte("b"), 40), path)

	want := "/owner/repo/" + strings.Repeat("b", 40) + "/path"
	if string(got) != want || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

func TestFileThatWasNotFoundIsFetchedAgain(t *testing.T) {
	useEmptyCache(t)
	repo, commit, path := []byte("owner/repo"), bytes.Repeat([]byte("a"), 40), []byte("path")
	fakeGitHub(t, reply(http.StatusNotFound, "404: Not Found"))
	if _, err := fetchFile(repo, commit, path); !errors.Is(err, errNotFound) {
		t.Fatalf("got %v, want %v", err, errNotFound)
	}
	fakeGitHub(t, reply(http.StatusOK, "content\n"))

	got, err := fetchFile(repo, commit, path)

	want := "content\n"
	if string(got) != want || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

func TestFileIsFetchedWhenTheCacheCannotBeWritten(t *testing.T) {
	useEmptyCache(t)
	// A file with the name of the home directory is in the way.
	home := filepath.Join(t.TempDir(), "home")
	if err := os.WriteFile(home, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	fakeGitHub(t, reply(http.StatusOK, "content\n"))

	got, err := fetchFile([]byte("owner/repo"), bytes.Repeat([]byte("a"), 40), []byte("path"))

	want := "content\n"
	if string(got) != want || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

func TestOtherLinesOfAFetchedFileNeedNoNetwork(t *testing.T) {
	useEmptyCache(t)
	commit := strings.Repeat("a", 40)
	include := "```@github:owner/repo@" + commit + ":path"
	fakeGitHub(t, reply(http.StatusOK, "first\nsecond\n"))
	if _, _, err := resolveInclude([]byte(include + "#1\n```")); err != nil {
		t.Fatal(err)
	}
	fakeGitHub(t, noNetwork)

	got, _, err := resolveInclude([]byte(include + "#2\n```"))

	want := "\n*[path](https://github.com/owner/repo/blob/" + commit + "/path#L2)*\n\n```\nsecond\n```"
	if string(got) != want || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

func TestIncludeCannotWriteOutsideTheCache(t *testing.T) {
	useEmptyCache(t)
	folder, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	fakeGitHub(t, reply(http.StatusOK, "content\n"))
	path := []byte("../../../../outside")

	if _, err := fetchFile([]byte("owner/repo"), bytes.Repeat([]byte("a"), 40), path); err != nil {
		t.Fatal(err)
	}

	got, err := filepath.Glob(filepath.Join(folder, "*"))
	want := []string{filepath.Join(folder, "quill")}
	if !slices.Equal(got, want) || err != nil {
		t.Errorf("got %q and error %v, want %q and no error", got, err, want)
	}
}

// useEmptyCache gives the test a home directory of its own, so it neither reads
// nor changes the files that quill has fetched for the user.
func useEmptyCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
}

// answer is what a fake GitHub does with a request.
type answer func(*http.Request) (*http.Response, error)

func (a answer) RoundTrip(request *http.Request) (*http.Response, error) {
	return a(request)
}

// reply answers every request with the given status and body.
func reply(status int, body string) answer {
	return func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

// noNetwork is the answer when GitHub cannot be reached.
func noNetwork(*http.Request) (*http.Response, error) {
	return nil, errors.New("no network")
}

// fakeGitHub answers all requests with a, instead of GitHub, until the test ends.
func fakeGitHub(t *testing.T, a answer) {
	before := gitHub.Transport
	gitHub.Transport = a
	t.Cleanup(func() { gitHub.Transport = before })
}
