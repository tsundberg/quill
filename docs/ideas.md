# Ideas

Things quill might do one day. None of this works today. When an idea is built,
it becomes a section in [Using](../varar/using.md) and leaves this list.

- **Anchors.** Include from the one line that contains a certain text to the end
  of its block, or to a line with a stop text. Braces in strings and comments
  must not count when looking for the end of the block. An anchor that matches
  no line, or more than one, stops quill.
- **A whole scenario.** An anchor on a Gherkin scenario includes all of it.
- **A whole section.** An anchor on a Markdown heading includes its section.
- **Language class.** Name the language on the code block, such as
  `language-java`, based on the file name.
- **Syntax highlighting.** Color the code in quill, or leave it to a script on
  the blog. The script needs the language class.
- **Private repositories.** Fetching from them needs a GitHub token.
- **A cache.** Keep fetched files on disk, so posts render faster and without a
  network. A file at a pinned commit never changes, so it never needs to be
  fetched again.
- **Render again when a post changes.** `quill --watch post.md` creates the HTML
  again each time the post is saved. It only writes the file, there is no web
  server. A broken include is reported without ending the watch.
- **Install without Go.** Download a finished program from GitHub instead of
  building quill. Macs with Apple silicon are enough. This needs releases with
  version numbers, and `quill --version`.
- **Update itself.** Quill looks for a new release once in a while when it runs,
  installs it in the background and uses it the next time, the way Claude Code
  does. It should say when the version has changed, since the HTML may change
  too. Without a network, quill works as usual. Perhaps overkill, but fun. This
  needs the releases above.
