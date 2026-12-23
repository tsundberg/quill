# Using Quill

Quill reads a Markdown file and turns it into a complete HTML file.

Write a post in a file called "hello.md":

```markdown
# Hello

This is my first post.
```

Running `quill hello.md` creates a file called "hello.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>Hello</title>
  </head>
  <body>
<h1>Hello</h1>
<p>This is my first post.</p>
  </body>
</html>
```
