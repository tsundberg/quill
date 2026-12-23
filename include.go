package quill

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// fencePattern matches a line that starts or ends a code block: the > signs if
// it is in a quote, the fence and the text after it.
var fencePattern = regexp.MustCompile("(?m)^([ \t>]*)(`{3,}|~{3,})[ \t]*([^`\n]*)$")

// includePattern matches a whole include: an empty code block that names a file
// on GitHub as @github:owner/repo@commit:path, optionally followed by the first
// and last line to include as #first-last, or #Lfirst-Llast as GitHub writes it.
// Without the last line, only the first is included. Spaces at the end of a line
// are ignored, since nobody can see them.
var includePattern = regexp.MustCompile("(?m)\\A```@github:([^/\\s]+/[^@\\s]+)@([^:\\s]+):([^#\\s]+)(?:#L?([0-9]+)(?:-L?([0-9]+))?)?[ \t]*\n```[ \t]*$")

var (
	errMalformed   = errors.New("malformed include")
	errShortCommit = errors.New("the commit needs all 40 characters")
	errInQuote     = errors.New("include in a quote")
	errNotFound    = errors.New("not found on GitHub")
	errLineRange   = errors.New("invalid line range")
	errOutsideFile = errors.New("line range outside file")
)

// gitHub is the client that fetches files. The timeout keeps a slow network
// from hanging quill.
var gitHub = http.Client{Timeout: 30 * time.Second}

// resolveIncludes replaces every include in post with Markdown: a link to the
// file on GitHub, followed by its content as a code block. An include inside
// another code block is an example and stays as it is. An error says where in the
// file called name the broken include is.
func resolveIncludes(name string, post []byte) ([]byte, error) {
	var resolved bytes.Buffer
	end := 0
	block := "" // the fence that started the code block we are in, if any
	for _, match := range fencePattern.FindAllSubmatchIndex(post, -1) {
		start, fence, info := match[0], string(post[match[4]:match[5]]), post[match[6]:match[7]]
		quoted := bytes.Contains(post[match[2]:match[3]], []byte(">"))
		include := bytes.HasPrefix(info, []byte("@github:"))
		switch {
		case start < end:
			// The last line of the include that was just resolved.
		case quoted && (block != "" || !include):
			// A code block in a quote never starts or ends one outside it.
		case block != "":
			if strings.HasPrefix(fence, block) && len(info) == 0 {
				block = ""
			}
		case !include:
			block = fence
		default:
			markdown, length, err := resolveInclude(post[start:])
			if err != nil {
				line := bytes.Count(post[:start], []byte("\n")) + 1
				return nil, fmt.Errorf("%s:%d: %w: %s", name, line, err, info)
			}
			resolved.Write(post[end:start])
			resolved.Write(markdown)
			end = start + length
		}
	}
	resolved.Write(post[end:])
	return resolved.Bytes(), nil
}

// resolveInclude returns the Markdown that replaces the include at the start of
// text, and the length of that include.
func resolveInclude(text []byte) (markdown []byte, length int, err error) {
	if bytes.HasPrefix(bytes.TrimLeft(text, " \t"), []byte(">")) {
		return nil, 0, errInQuote
	}
	include := includePattern.FindSubmatch(text)
	if include == nil {
		return nil, 0, errMalformed
	}
	repo, commit, path := include[1], include[2], include[3]
	content, err := fetchFile(repo, commit, path)
	if err != nil {
		return nil, 0, err
	}
	anchor := ""
	if first, last := string(include[4]), string(include[5]); first != "" {
		anchor = "#L" + first
		if last == "" {
			last = first
		} else {
			anchor += "-L" + last
		}
		if content, err = selectLines(content, first, last); err != nil {
			return nil, 0, err
		}
	}
	markdown = fmt.Appendf(nil, "*[%s](https://github.com/%s/blob/%s/%s%s)*\n\n%s", path, repo, commit, path, anchor, codeBlock(content))
	return markdown, len(include[0]), nil
}

// selectLines returns the lines of content from first to last, both included.
// The first line of a file is line 1.
func selectLines(content []byte, first, last string) ([]byte, error) {
	lines := bytes.SplitAfter(bytes.TrimSuffix(content, []byte("\n")), []byte("\n"))
	from, fromErr := strconv.Atoi(first)
	to, toErr := strconv.Atoi(last)
	if fromErr != nil || toErr != nil || from < 1 || to < from {
		return nil, errLineRange
	}
	if to > len(lines) {
		return nil, errOutsideFile
	}
	return bytes.Join(lines[from-1:to], nil), nil
}

// codeBlock returns content as a Markdown code block. The fences have more
// backticks than any run of them in content, so content never ends the block.
// The closing fence needs a line of its own, also when content has no final
// line break.
func codeBlock(content []byte) string {
	fence := "```"
	for bytes.Contains(content, []byte(fence)) {
		fence += "`"
	}
	code := string(content)
	if !strings.HasSuffix(code, "\n") {
		code += "\n"
	}
	return fence + "\n" + code + fence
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
