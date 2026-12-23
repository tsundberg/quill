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
