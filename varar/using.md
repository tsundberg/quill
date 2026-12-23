# Using Quill

Quill reads a Markdown file and turns it into HTML. The HTML is only the
content of the post, ready to be placed in a page by a blog platform. Quill
does not add `<html>`, `<head>` or `<title>`.

Say you have a post called "hello.md":

```markdown
# Hello

This is my first post.
```

`quill hello.md` turns it into "hello.html":

```html
<h1>Hello</h1>
<p>This is my first post.</p>
```

## Including a file

An include is an empty code block that names a file on GitHub. Quill fetches the
file and shows it as code, with the file name above it as a link to GitHub. The
full commit SHA pins the version, so the post stays the same when the file
changes.

Include the same file at different commits to show how it grows. That way, a
student can see and follow each small step.

Say you have a post called "include.md":

````markdown
This is what I must not forget:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
````

`quill include.md` turns it into "include.html":

```html
<p>This is what I must not forget:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/notes">testdata/includes/notes</a></em></p>
<pre><code>Remember to say hello.
</code></pre>
```

## Including some of the lines

Add `#` and the first and last line to include only a part of a file. The link
goes to the same lines on GitHub.

Say you have a post called "lines.md":

````markdown
This is my first scenario:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#3-6
```
````

`quill lines.md` turns it into "lines.html":

```html
<p>This is my first scenario:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/greeting.feature#L3-L6">testdata/includes/greeting.feature</a></em></p>
<pre><code>  Scenario: Greeting one person
    Given a person called &quot;Ada&quot;
    When I greet them
    Then I say &quot;Hello Ada&quot;
</code></pre>
```

## Including Markdown

A Markdown file is shown as it is written, also when it contains code blocks of
its own.

Say you have a post called "markdown.md":

````markdown
This is how I greet people:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.md
```
````

`quill markdown.md` turns it into "markdown.html":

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

Say you have a post called "broken.md":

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

Say you have a post called "short.md":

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

Say you have a post called "malformed.md":

````markdown
The path is missing:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725
```
````

Running `quill malformed.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: malformed.md:3: malformed include: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725
```

## An include with too many lines

Quill stops if the file is shorter than the lines you ask for.

Say you have a post called "outside.md":

````markdown
This file has 28 lines:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#25-99
```
````

Running `quill outside.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: outside.md:3: line range outside file: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#25-99
```

## An include with lines in the wrong order

Write the first line before the last. Lines are counted from 1.

Say you have a post called "order.md":

````markdown
These lines are in the wrong order:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#6-3
```
````

Running `quill order.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: order.md:3: invalid line range: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#6-3
```

## Showing an include

To show how an include is written, put it in a code block with more backticks.
Quill leaves it as it is.

Say you have a post called "example.md":

`````markdown
An include looks like this:

````
```@github:owner/repo@commit:path
```
````
`````

`quill example.md` turns it into "example.html":

````html
<p>An include looks like this:</p>
<pre><code>```@github:owner/repo@commit:path
```
</code></pre>
````

## Images

An image path is relative to the post. Quill leaves the path as it is and does
not copy the image, so keep the HTML file next to the post.

Say you have a post called "cat.md":

```markdown
# My cat

![A sleeping cat](images/cat.png)
```

`quill cat.md` turns it into "cat.html":

```html
<h1>My cat</h1>
<p><img src="images/cat.png" alt="A sleeping cat"></p>
```

## The end of the introduction

Put `<!--more-->` on a line of its own where the introduction ends. Quill keeps
the marker, so a blog platform can show only the introduction in a list of
posts.

Say you have a post called "long.md":

```markdown
This is the introduction.

<!--more-->

This is the rest of the post.
```

`quill long.md` turns it into "long.html":

```html
<p>This is the introduction.</p>
<!--more-->
<p>This is the rest of the post.</p>
```

## Raw HTML

Quill drops all other HTML that you write in a post, and leaves a comment in its
place. Use Markdown instead.

Say you have a post called "raw.md":

```markdown
Before the video.

<iframe src="https://example.com/video"></iframe>

After the video.
```

`quill raw.md` turns it into "raw.html":

```html
<p>Before the video.</p>
<!-- raw HTML omitted -->
<p>After the video.</p>
```
