# Broken includes

Quill creates no HTML from a post with a broken include, so you don't publish a
post without its code. The error names the post, the line and the include. Then
quill stops, unless you [run it with
`--watch`](using.md#breaking-an-include-while-you-write).

## An include that is not found

Check the repository, the commit and the path. GitHub gives the same answer
whichever of them is wrong.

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

An include is written as `@github:owner/repo@commit:path`. It is broken if a part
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

An include is broken if the file is shorter than the lines you ask for.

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

## An include in a quote

Quill can't include a file in a quote. Put the include outside it.

Say you have a post called "quote.md":

````markdown
> This is in a quote:
>
> ```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
> ```
````

Running `quill quote.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: quote.md:3: include in a quote: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```

## An include in a list

Quill can't include a file in a list either. Put the include outside it.

Say you have a post called "list.md":

````markdown
- ```@github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
  ```
````

Running `quill list.md` creates no HTML file, exits `1` and prints this on stderr:

```text
quill: list.md:1: include in a list: @github:tsundberg/quill@c2b87ef94c958da3b4c8edb0faf68003f2ce7725:testdata/includes/notes
```
