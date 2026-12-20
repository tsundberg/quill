# Rendering includes

Every include renders as a code block — the selected source text, HTML-escaped,
inside a `<pre><code>` element — followed by a caption that names the file and
links to it on GitHub at the pinned commit. The code block's language class is
inferred from the file's extension.

## Language class

These includes render with exactly these language classes:

| include | language class |
| --- | --- |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` | `language-java` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/varar.config.json` | `language-json` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:go-gotest/varar/hello-varar.md` | `language-markdown` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/.gitignore` | `(none)` |

## Code text

The include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` renders the code text exactly:

```java
    public static String toRoman(int num) {
        StringBuilder result = new StringBuilder();
        for (Map.Entry<String, Integer> numeral : NUMERALS) {
            while (num >= numeral.getValue()) {
                num -= numeral.getValue();
                result.append(numeral.getKey());
            }
        }
        return result.toString();
    }
```

The include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#28-31` renders the code text HTML-escaped:

```java
            while (num &gt;= numeral.getValue()) {
                num -= numeral.getValue();
                result.append(numeral.getKey());
            }
```

The include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:go-gotest/varar/hello-varar.md` renders the Markdown file as code, not as rendered Markdown:

```text
# Hello, Varar

Run `pnpm test` and watch this file run as tests.

First I greet "world" okay? I think the greeting should be "Hello, world!"

Try changing to "Hello, Varar!" and watch the test fail.

## Another example

The expression `1+1` should evaluate to `2`.
```

## Caption

The caption of the include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` reads `java-junit-maven/src/main/java/examples/RomanNumerals.java`.
It links to `https://github.com/varar-dev/varar-examples/blob/9f7f22eee99b42af0acf8811447a1a6e82c5acb7/java-junit-maven/src/main/java/examples/RomanNumerals.java#L25-L34`.

The caption of the whole-file include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/varar.config.json` links to `https://github.com/varar-dev/varar-examples/blob/9f7f22eee99b42af0acf8811447a1a6e82c5acb7/java-junit-maven/varar.config.json`.

## Plain fences are untouched

A fence whose info string does not start with `@github:` renders as an ordinary code block with `0` captions.

## Under exploration — not yet specified

Token-level syntax highlighting is open: quill could highlight server-side,
or emit the language class and the escaped code for client-side highlighting
(highlight.js) in the site template. The spec today covers the
language class and the escaped code text only.
