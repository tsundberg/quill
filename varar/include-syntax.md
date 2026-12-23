# Include syntax

Quill embeds files from GitHub into Markdown posts. An include is a code fence
whose entire info string is a `@github:` directive — no language name. Any file
can be included, whatever its type, and every include is rendered as code.

The commit is pinned with its full 40-character SHA. A directive is
`@github:owner/repo@<sha>:<path>` followed by an optional selector.

## Line ranges

A line range `#N-M` selects lines N through M, 1-based, both ends inclusive.

These line-range includes embed exactly these lines:

| include | embedded lines |
| --- | --- |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` | `25-34` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#11-13` | `11-13` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#1-1` | `1-1` |

## Whole files

A directive with no selector embeds the entire file, whatever its type.

These whole-file includes embed exactly these lines:

| include | embedded lines |
| --- | --- |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java` | `1-35` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/varar.config.json` | `1-14` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:go-gotest/varar/hello-varar.md` | `1-11` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/.gitignore` | `1-1` |

## Anchors

An anchor `anchor="..."` embeds from the one line containing the fingerprint to
the end of that line's innermost enclosing block. The end is deducted from the
beginning: blocks are matched on braces, and braces inside string literals and
comments never open or close a block. The fingerprint must match exactly one line.

These anchor includes embed exactly these lines:

| include | embedded lines |
| --- | --- |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="public final class RomanNumerals"` | `6-35` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="public static String toRoman"` | `25-34` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="StringBuilder result"` | `25-34` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="while (num >= numeral.getValue())"` | `28-31` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="num -= numeral.getValue();"` | `28-31` |

## Anchor with stop

A `stop="..."` fingerprint ends the range at the first line at or after the
anchor line that contains it; the stop line itself is included. With a stop, no
brace matching is needed, so any file type can be ranged this way.

These anchor-and-stop includes embed exactly these lines:

| include | embedded lines |
| --- | --- |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="public static String toRoman" stop="return result.toString();"` | `25-33` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="public static String toRoman" stop="StringBuilder"` | `25-26` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:go-gotest/varar/hello-varar.md :: anchor="First I greet" stop="Try changing"` | `5-7` |

## Braces in strings and comments are ignored

These anchors embed exactly these lines, although the blocks contain braces
inside string literals and comments:

| include | embedded lines |
| --- | --- |
| `@github:varar-dev/varar@7768464f8aba00ea97fef3c89e57a8070150e825:java/core/src/test/java/dev/varar/core/DriftTest.java :: anchor="parseReadsAVersion2LockAsParagraphTexts"` | `244-251` |
| `@github:varar-dev/varar@7768464f8aba00ea97fef3c89e57a8070150e825:java/core/src/test/java/dev/varar/core/StepIndexTest.java :: anchor="anEscapedCharacterIsReadAsTheLiteralItStandsFor"` | `69-72` |

## Several includes in one post

A post carrying the includes `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` and `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#11-13` renders `2` code blocks.
The blocks span `25-34` and `11-13` in that order.

## Fail loud

Quill never renders an empty or wrong block. A broken include fails the build.

These broken includes fail with exactly these errors:

| broken include | build error |
| --- | --- |
| `@github:varar-dev/varar-examples@0000000000000000000000000000000000000000:java-junit-maven/src/main/java/examples/RomanNumerals.java#1-2` | `not found on GitHub` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/NoSuchFile.java#1-2` | `not found on GitHub` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#1-99` | `line range outside file` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#0-2` | `invalid line range` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#5-2` | `invalid line range` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#abc` | `malformed directive` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="noSuchMethod"` | `anchor not found` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="Map.entry"` | `anchor ambiguous` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="package examples"` | `no enclosing block` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java :: anchor="public static String toRoman" stop="noSuchStop"` | `stop not found` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34 :: anchor="public static String toRoman"` | `malformed directive` |
| `@github:varar-dev/varar-examples@9f7f22e:java-junit-maven/src/main/java/examples/RomanNumerals.java#1-2` | `the commit needs all 40 characters` |
| `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7` | `malformed directive` |

Every failure exits non-zero, writes no HTML, renders no empty code block, and
names the post file, the line and the failing directive in the error message.

## Under exploration — not yet specified

These ideas are deliberately not part of the executable spec yet:

- Language-aware anchor ends. For well-known structures such as a Java method
  or class, the beginning fingerprint already deducts the end through brace
  matching. Whether to go further — syntax-aware ends for languages without
  braces — is open.
- Markdown includes may want a start fingerprint and an end fingerprint with
  section semantics, for example a heading anchor that embeds its whole
  section. Anchor with stop covers the explicit start-and-end case today.
- Fetching private repositories needs GitHub authentication (a token); today
  only public repositories work over raw.githubusercontent.com.
