# Command line

Quill renders one Markdown post per invocation.

Running `quill <post.md>` writes the rendered HTML to a file next to the post and exits `0`.

A post that fails to render exits non-zero and creates no HTML file; the
error names the post file and the failing directive on stderr.

With `--watch`, quill keeps running and renders the post again each time you
save it. [Using](using.md#rendering-while-you-write) shows how.

## Missing post

Quill needs to know which post to render.

Running `quill` without a post prints "usage: quill [--watch] <post.md>" on stderr and exits `1`.

## More than one post

Quill renders one post at a time.

Running `quill hello.md cat.md` prints "usage: quill [--watch] <post.md>" on stderr and exits `1`.

## A post that does not exist

Running `quill missing.md` prints "quill: open missing.md: no such file or directory" on stderr, exits `1` and creates no HTML file.

## Fetched files

Quill fetches an included file from GitHub once, and then uses its own copy.

The copies are kept in `~/Library/Caches/quill` on a Mac, `~/.cache/quill` on Linux and `%LocalAppData%\quill` on Windows.

You can delete that folder at any time. Quill has not been tried on Windows, so
that location is a best guess.
