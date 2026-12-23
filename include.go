package quill

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

// includePattern matches an include: an empty code block that names a file on
// GitHub as @github:owner/repo@commit:path.
var includePattern = regexp.MustCompile("(?m)^```(@github:([^/\\s]+/[^@\\s]+)@([^:\\s]+):(\\S+))\n```$")

var (
	errShortCommit = errors.New("the commit needs all 40 characters")
	errNotFound    = errors.New("not found on GitHub")
)

// gitHub is the client that fetches files. The timeout keeps a slow network
// from hanging quill.
var gitHub = http.Client{Timeout: 30 * time.Second}

// resolveIncludes replaces every include in post with Markdown: a link to the
// file on GitHub, followed by its content as a code block. An error says where
// in the file called name the broken include is.
func resolveIncludes(name string, post []byte) ([]byte, error) {
	var resolved bytes.Buffer
	end := 0
	for _, match := range includePattern.FindAllSubmatchIndex(post, -1) {
		include, repo := post[match[2]:match[3]], post[match[4]:match[5]]
		commit, path := post[match[6]:match[7]], post[match[8]:match[9]]
		content, err := fetchFile(repo, commit, path)
		if err != nil {
			line := bytes.Count(post[:match[0]], []byte("\n")) + 1
			return nil, fmt.Errorf("%s:%d: %w: %s", name, line, err, include)
		}
		resolved.Write(post[end:match[0]])
		fmt.Fprintf(&resolved, "*[%s](https://github.com/%s/blob/%s/%s)*\n\n", path, repo, commit, path)
		fmt.Fprintf(&resolved, "```\n%s```", content)
		end = match[1]
	}
	resolved.Write(post[end:])
	return resolved.Bytes(), nil
}

// fetchFile returns the content of the file at path in a repository on GitHub,
// as it was at commit.
func fetchFile(repo, commit, path []byte) ([]byte, error) {
	if len(commit) != 40 {
		return nil, errShortCommit
	}
	return fetch(fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", repo, commit, path))
}

// fetch returns the content at url. Any answer but 200 OK is an error, so an
// error page never ends up in a post.
func fetch(url string) ([]byte, error) {
	response, err := gitHub.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return io.ReadAll(response.Body)
}
