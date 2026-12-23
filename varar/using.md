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

## Images

An image path is relative to the post. Quill leaves the path as it is and does
not copy the image, so keep the HTML file next to the post.

Write a post in a file called "cat.md":

```markdown
# My cat

![A sleeping cat](images/cat.png)
```

Running `quill cat.md` creates a file called "cat.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>My cat</title>
  </head>
  <body>
<h1>My cat</h1>
<p><img src="images/cat.png" alt="A sleeping cat"></p>
  </body>
</html>
```
