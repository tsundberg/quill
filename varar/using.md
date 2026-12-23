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

## Including a file

An include is an empty code block that names a file on GitHub. Quill fetches the
file and shows it as code, with the file name above it as a link to GitHub. The
full commit SHA pins the version, so the post stays the same when the file
changes.

Write a post in a file called "include.md":

````markdown
This is what I must not forget:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
````

Running `quill include.md` creates a file called "include.html" with this content:

```html
<p>This is what I must not forget:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/notes">testdata/includes/notes</a></em></p>
<pre><code>Remember to say hello.
</code></pre>
```

## Including Markdown

A Markdown file is shown as it is written, also when it contains code blocks of
its own.

Write a post in a file called "markdown.md":

````markdown
This is how I greet people:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.md
```
````

Running `quill markdown.md` creates a file called "markdown.html" with this content:

````html
<p>This is how I greet people:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/greeting.md">testdata/includes/greeting.md</a></em></p>
<pre><code># Greeting people

Say hello to *everyone* you meet.

```java
Greeter.greetAll(names);
```

## Saying goodbye

Wave.
</code></pre>
````

## An include that is not found

A broken include stops quill, so you never publish a post without its code. The
error names the post, the line and the include.

Write a post in a file called "broken.md":

````markdown
This file does not exist:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/missing
```
````

Running `quill broken.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: broken.md:3: not found on GitHub: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/missing
```

## An include with a short commit

GitHub often shows a commit SHA as seven characters. An include needs all 40.

Write a post in a file called "short.md":

````markdown
This commit is too short:

```@github:tsundberg/quill@c2b87ef:testdata/includes/notes
```
````

Running `quill short.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: short.md:3: the commit needs all 40 characters: @github:tsundberg/quill@c2b87ef:testdata/includes/notes
```

## An include that is malformed

An include is written as `@github:owner/repo@commit:path`. Quill stops if a part
is missing.

Write a post in a file called "malformed.md":

````markdown
The path is missing:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725
```
````

Running `quill malformed.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: malformed.md:3: malformed include: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725
```

## Showing an include

To show how an include is written, put it in a code block with more backticks.
Quill leaves it as it is.

Write a post in a file called "example.md":

`````markdown
An include looks like this:

````
```@github:owner/repo@commit:path
```
````
`````

Running `quill example.md` creates a file called "example.html" with this content:

````html
<p>An include looks like this:</p>
<pre><code>```@github:owner/repo@commit:path
```
</code></pre>
````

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

## The end of the introduction

Put `<!--more-->` on a line of its own where the introduction ends. Quill keeps
the marker, so a blog platform can show only the introduction in a list of
posts.

Write a post in a file called "long.md":

```markdown
This is the introduction.

<!--more-->

This is the rest of the post.
```

Running `quill long.md` creates a file called "long.html" with this content:

```html
<p>This is the introduction.</p>
<!--more-->
<p>This is the rest of the post.</p>
```

## Raw HTML

Quill drops all other HTML that you write in a post, and leaves a comment in its
place. Use Markdown instead.

Write a post in a file called "raw.md":

```markdown
Before the video.

<iframe src="https://example.com/video"></iframe>

After the video.
```

Running `quill raw.md` creates a file called "raw.html" with this content:

```html
<p>Before the video.</p>
<!-- raw HTML omitted -->
<p>After the video.</p>
```
