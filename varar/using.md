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

## Markup in the title

A level 1 heading can contain markup. The heading keeps it, but the title in
the HTML file is plain text.

Write a post in a file called "markup.md":

```markdown
# My *first* post about `quill`

It has markup in the heading.
```

Running `quill markup.md` creates a file called "markup.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>My first post about quill</title>
  </head>
  <body>
<h1>My <em>first</em> post about <code>quill</code></h1>
<p>It has markup in the heading.</p>
  </body>
</html>
```

## Special characters in the title

Characters that have a meaning in HTML are escaped, so they show up as you
wrote them.

Write a post in a file called "special.md":

```markdown
# Tips & tricks for `<title>`

It has special characters in the heading.
```

Running `quill special.md` creates a file called "special.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>Tips &amp; tricks for &lt;title&gt;</title>
  </head>
  <body>
<h1>Tips &amp; tricks for <code>&lt;title&gt;</code></h1>
<p>It has special characters in the heading.</p>
  </body>
</html>
```

## Titles over two lines

A heading underlined with `=` can span several lines. The title in the HTML
file is a single line, with a space where the lines met.

Write a post in a file called "long.md":

```markdown
A long heading that
continues on the next line
==========================

It has a heading over two lines.
```

Running `quill long.md` creates a file called "long.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>A long heading that continues on the next line</title>
  </head>
  <body>
<h1>A long heading that
continues on the next line</h1>
<p>It has a heading over two lines.</p>
  </body>
</html>
```

## Links in the title

A link in the heading is plain text in the title.

Write a post in a file called "link.md":

```markdown
# News from <https://example.com>

It has a link in the heading.
```

Running `quill link.md` creates a file called "link.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>News from https://example.com</title>
  </head>
  <body>
<h1>News from <a href="https://example.com">https://example.com</a></h1>
<p>It has a link in the heading.</p>
  </body>
</html>
```

## Posts without a title

A post does not need a level 1 heading. Without one, the HTML file has no
`<title>`, which is useful when the blog platform adds the title itself.

Write a post in a file called "note.md":

```markdown
Just a short note.
```

Running `quill note.md` creates a file called "note.html" with this content:

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
  </head>
  <body>
<p>Just a short note.</p>
  </body>
</html>
```
