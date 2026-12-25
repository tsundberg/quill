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

Quill only needs the network the first time it includes a file, so you can go on
writing offline.

## Including a file right after the text

You don't need empty lines around an include.

Say you have a post called "tight.md":

````markdown
This is what I must not forget:
```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
Now I remember.
````

`quill tight.md` turns it into "tight.html":

```html
<p>This is what I must not forget:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/notes">testdata/includes/notes</a></em></p>
<pre><code>Remember to say hello.
</code></pre>
<p>Now I remember.</p>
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

## Copying the lines from GitHub

When you select lines on GitHub, the address ends with something like `#L3-L6`.
You can paste that as it is.

Say you have a post called "selected.md":

````markdown
This is my first scenario:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#L3-L6
```
````

`quill selected.md` turns it into "selected.html":

```html
<p>This is my first scenario:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/greeting.feature#L3-L6">testdata/includes/greeting.feature</a></em></p>
<pre><code>  Scenario: Greeting one person
    Given a person called &quot;Ada&quot;
    When I greet them
    Then I say &quot;Hello Ada&quot;
</code></pre>
```

## Including a single line

Leave out the last line to include only one.

Say you have a post called "line.md":

````markdown
This is the name of the scenario:

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/greeting.feature#L3
```
````

`quill line.md` turns it into "line.html":

```html
<p>This is the name of the scenario:</p>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/greeting.feature#L3">testdata/includes/greeting.feature</a></em></p>
<pre><code>  Scenario: Greeting one person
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

## When an include is broken

Quill creates no HTML and says which line in the post to fix. [Broken
includes](broken-includes.md) shows what can go wrong.

## Rendering while you write

Add `--watch` to keep quill running while you write. It creates the HTML at
once, and again each time you save the post. Press Ctrl+C to stop.

Say you have a post called "draft.md":

```markdown
# My draft
```

`quill --watch draft.md` starts by creating "draft.html":

```html
<h1>My draft</h1>
```

Then you save "draft.md" with a new line:

```markdown
# My draft

Now it says more.
```

Without running quill again, "draft.html" becomes:

```html
<h1>My draft</h1>
<p>Now it says more.</p>
```

## Breaking an include while you write

A broken include doesn't stop a quill that is watching. It prints the error and
keeps the last HTML that worked. Fix the post and save it again to go on.

Say you have a post called "notes.md":

```markdown
# My notes
```

`quill --watch notes.md` starts by creating "notes.html":

```html
<h1>My notes</h1>
```

Then you save "notes.md" with a broken include:

````markdown
# My notes

```@github:tsundberg/quill@c2b87ef:testdata/includes/notes
```
````

Quill keeps running and prints this on stderr:

```text
quill: notes.md:3: the commit needs all 40 characters: @github:tsundberg/quill@c2b87ef:testdata/includes/notes
```

The last HTML that worked is still in "notes.html":

```html
<h1>My notes</h1>
```

Then you save "notes.md" with the include fixed:

````markdown
# My notes

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
````

Without running quill again, "notes.html" becomes:

```html
<h1>My notes</h1>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/notes">testdata/includes/notes</a></em></p>
<pre><code>Remember to say hello.
</code></pre>
```

## Starting with a broken include

You can start watching a post that has a broken include. Quill creates the HTML
when you have fixed it.

Say you have a post called "start.md":

````markdown
# My start

```@github:tsundberg/quill@c2b87ef:testdata/includes/notes
```
````

`quill --watch start.md` creates no HTML file and prints this on stderr:

```text
quill: start.md:3: the commit needs all 40 characters: @github:tsundberg/quill@c2b87ef:testdata/includes/notes
```

Then you save "start.md" with the include fixed:

````markdown
# My start

```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
````

Without running quill again, "start.html" becomes:

```html
<h1>My start</h1>
<p><em><a href="https://github.com/tsundberg/quill/blob/c2b87ef94c958da3b4c8edb0faf68003f2ce7725/testdata/includes/notes">testdata/includes/notes</a></em></p>
<pre><code>Remember to say hello.
</code></pre>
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

## The details

You don't need to read these until the day you need them:

- [Command line](cli.md) — what quill prints and how it exits
- [Broken includes](broken-includes.md) — what quill says when an include is
  broken
