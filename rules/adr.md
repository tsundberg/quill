# ADRs

Architecture Decision Records live in `docs/adr/`, one file per decision,
numbered sequentially and gapless: `0001-go-cli.md`,
`0002-varar-documentation.md`.

## When to write one

Write an ADR when a decision could be reversed independently of others and
costs real effort to reverse: language, framework, documentation tool,
project layout. Not for naming, formatting or other small choices.

## Format

- File: `docs/adr/NNNN-short-title.md`, next free number.
- Sections: Context, Decision, Consequences. Status and date at the top.
- Voice: first person, terse, plain sentences. No em dashes. Say what was
  decided and why, including what was considered and rejected.

## Habits

- Accepted ADRs are not edited. A new decision gets a new ADR that
  supersedes the old one. Ask the user before editing an accepted ADR.
- If a decision is dropped before it is adopted, delete its ADR and renumber
  so the list stays gapless.
- When an ADR is added, removed or renumbered, find and update every link
  that points at it. Find them mechanically, not from memory:
  `grep -rn "docs/adr" --include="*.md" .` from the repo root. Known locations
  today: the README Stack section and the pointer in `rules/project.md`.
- If a decision in conversation contradicts an existing ADR, stop and flag
  it. Do not quietly work around it.

## Agent help

- When the user makes a decision that qualifies, offer to write the ADR:
  "want an ADR for this?" Draft it in the format above and present it for
  approval before saving.
- Draft in the user's voice: first person, short sentences, no em dashes.
- After adding, removing or renumbering an ADR, run the grep above, fix the
  links it finds, and say what you changed.

## Later

When the ADR list grows long, give the README a separate ADRs section that
indexes them, instead of inline links in the Stack section. Not yet: keep the
current inline links while the list is short.
