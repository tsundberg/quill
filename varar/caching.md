# Caching

**Not built yet.** This page describes the plan. Today quill fetches every
include from GitHub each time.

Quill caches every fetched include on disk, keyed by the commit SHA, the
repository path, and the selector. The default cache directory is
`.quill/cache` under the working directory; the `--cache-dir` option overrides
it. Cached includes render without network access, so repeated builds are fast
and reproducible.

Rendering the include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` with an empty cache directory leaves `1` entry in the cache.

Rendering the include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` twice leaves `1` entry in the cache.

Rendering the includes `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` and `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/varar.config.json` leaves `2` entries in the cache.

The second render of the include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` produces HTML `identical` to the first render.

With the network unavailable, rendering the previously cached include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` exits `0`.

The offline render of the include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#25-34` produces HTML `identical` to the online render.

With the network unavailable, the never-cached include `@github:varar-dev/varar-examples@9f7f22eee99b42af0acf8811447a1a6e82c5acb7:java-junit-maven/src/main/java/examples/RomanNumerals.java#11-13` fails with the error `fetch failed`.

The cache key includes the selector, so a selector that was never rendered is a
cache miss even when the file itself was cached.

Rendering without a `--cache-dir` option creates the cache in `.quill/cache`.
