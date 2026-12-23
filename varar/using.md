# Using Quill

Quill reads a Markdown file and turns it into HTML. The HTML is only the
content of the post, ready to be placed in a page by a blog platform. Quill
does not add `<html>`, `<head>` or `<title>`.

Write a post in a file called "hello.md":

```markdown
# Hello

This is my first post.
```

Running `quill hello.md` creates a file called "hello.html" with this content:

```html
<h1>Hello</h1>
<p>This is my first post.</p>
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
<h1>My cat</h1>
<p><img src="images/cat.png" alt="A sleeping cat"></p>
```
