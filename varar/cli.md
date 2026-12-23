# Command line

Quill renders one Markdown post per invocation.

Running `quill <post.md>` writes the rendered HTML to a file next to the post and exits `0`.

A post that fails to render exits non-zero and creates no HTML file; the
error names the post file and the failing directive on stderr.

The `--cache-dir <dir>` option overrides the default cache directory
`.quill/cache`.
