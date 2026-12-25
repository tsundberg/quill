# TDD Workflow

Test first, one small step at a time, human in the loop. Two test levels:
oaths in `varar/` specify behavior; unit tests (`go test`) cover the nitty
gritty details when that is reasonable. Oaths come first.

## The loop

1. Test list: propose the planned tests by name, wait for approval. The list
   is behavioural analysis: each line says what should happen, observable
   from outside, with no class or method names. It also lists existing
   behavior the change must not break and the negative and edge cases.
2. Propose: present the next test with a short justification and a predicted
   red (where it will fail, expected and actual values). Wait for approval.
3. Red: write the test, run it, show the failure with where, expected and
   actual. Stop and wait for the user to confirm the failure shape.
4. Green: write the simplest code that passes. Run all tests.
5. Refactor: clean up with tests green. Say "nothing to refactor" if true.
6. Revise the list: strike redundant tests and wrong ideas, add what the
   code revealed, and select the next test as the smallest step forward. If
   the planned order would throw earlier work away, say so and let the user
   decide. Say "list unchanged" and name the next test if nothing moved.
   Wait for approval if the list changed.
7. Repeat from step 2.

One test at a time. Never propose or write a new test while an earlier one
is still red.

## Rules

- Test code needs explicit user approval before it is written. Present one
  complete test at a time, with justification. Production code that follows
  an approved test does not need approval.
- Red must happen at the assertion, not at a compile error or missing
  scaffold. Add minimal scaffolding first, then show the real red.
- Never trust a test you have not seen fail for the right reason. If it
  passes on write, break the production code with a plausible defect, confirm
  the red, then restore.
- Green is minimal: no generalization before a second test forces it
  (triangulation).
- Green means the code satisfies the assertion as approved. Never delete,
  loosen or comment out an assertion to reach green, and never change an
  expected value to match what the code produced. A wrong assertion is a
  test change: stop, say why, and get it approved.
- Expected values come from the requirement, worked out without the
  production code. Never copy what the code produced into the test.
  Characterization tests are the exception: say in the justification that
  the value is observed, not specified.
- Every test asserts something observable. A test that only calls code and
  passes proves nothing.
- Asserted values are named `got` and `want` (Go convention).
- Table-driven tests with `t.Run` are allowed from the third case of the
  same shape (rule of three); the framework drives the iteration. Duplication
  is a hint, not a command. No other conditionals or loops in test bodies.
- One behavior per test. Test names describe behavior, not code.
- Minimal fixtures only. A hard-to-write test is a design signal: simplify
  the production code before enlarging the test.
- Refactor only on green, one side at a time: never refactor while a test is
  red, and change tests or production code, not both in one step. After a
  test refactoring beyond names and layout, break the production code once
  with a plausible defect to prove the test still catches it.
- Refactoring happens at two sizes: a small pass each cycle, and a boy scout
  pass over every touched file before the commit.
- The boy scout pass includes IDEA's warnings, weak ones too: check every
  touched file, fix the cause rather than silence the warning, and check again.
  Leave false warnings alone, but list them with the reason. If IDEA can't be
  reached, say that the warnings were not checked.
  Cause: the pass for `--watch` missed 10 warnings that IDEA found after the
  commit.
- Before changing production code, verify a passing safety net exists. If
  not, write characterization tests first, with approval.
- Delete in safe order: migrate callers, build and test, then remove.
- When adding a behavior, add the test that pins it, not just the code.
  Anything no test pins drifts.

## Varar specifics

- Oath examples are the behavior-level test list. Unit tests cover details.
- Oath cells written with double quotes bind with `{string}`. Backticked
  cells need literal backticks in the pattern plus a matching parameter
  type. Solving that binding is the first exploration item.
- `varar.lock` is the drift baseline. Commit it. `VARAR_UPDATE=1 go test`
  accepts drift.
- Oath fixtures are pinned GitHub files. Unit tests fake the thinnest class
  that talks to an outside system (for example the GitHub fetcher); that
  fake may stay for good, since there is nothing of ours behind it.
- `scripts/smoke-oaths.sh` guards against zero running oath examples.
  `varar.lock` catches lost step bindings, but `go test` stays green when
  `varar.config.json` matches no oaths.
- Mark a guard test as a guard in the test list and name the plausible defect
  that proves it. Strike a guard whose only possible break is vandalism.
- Drive the CLI like a user in oaths: run it, read stdout and the exit code.
