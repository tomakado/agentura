---
name: prune-tests
description: Clean up a test suite so it catches the same bugs with less code, less time and less disk/memory. Removes and merges low-value tests (duplicates, tautologies, tests of mocks or the framework, implementation-pinned tests), rewrites tests to describe current behavior instead of history, restructures them to the language's community conventions (Go table tests and subtests, pytest parametrize, a single Rust integration test binary), and speeds up the run (sleeps, oversized fixtures, leaked temp files, per-test setup that could be shared). Stack-agnostic, with references for Go, Rust and Python. Use whenever the user wants to prune, clean up, tidy, deduplicate, slim down, refactor, restructure or speed up tests, complains that tests are slow, bloated, messy, flaky or eat disk/memory, or asks to bring tests in line with best practices, even if they don't say "prune".
argument-hint: "[path or glob to limit scope]"
---

# Prune tests

Goal: a suite that catches the same bugs with fewer tests, less code, and a
faster, lighter run. A test earns its place by failing on a real regression that
no other test catches, and by being readable as a statement of what the code
does today.

Scope: `$ARGUMENTS` if given, otherwise the repository's whole test suite.

## 1. Learn the project

- Find the runner, how tests are run (Makefile/Taskfile/justfile, CI config,
  README), and the conventions already in use: assertion library, fixtures,
  helpers, table style, naming. Don't assume a stack.
- Read the language reference if there is one. Read it before judging anything,
  because "idiomatic" is language-specific:
  - Go: [references/go.md](references/go.md)
  - Rust: [references/rust.md](references/rust.md)
  - Python: [references/python.md](references/python.md)
  - Anything else: infer conventions from the language's official docs and from
    the best-written tests already in the repo, and apply the principles below.
- The project's deliberate choices win over the references: tooling and
  libraries (assertion library, fixture framework, runner, mocking tool),
  layouts, and anything enforced by a linter config or a style doc. A naming
  or structural pattern that only shows up in the tests you're cleaning is
  not a convention. Counters in names, redundant `test_` prefixes and
  one-function-per-case are exactly what this skill exists to fix. Where a
  reference sets a firm default (testify in Go), it replaces the stdlib style.
  It doesn't override a different library the project chose on purpose (e.g.
  gomega); keep that one and propose the switch in the report.
- Check the language version the project targets (`go.mod`, `rust-version` /
  `edition`, `requires-python`) before suggesting a newer API.

## 2. Baseline

Run the suite in scope and record, so the result can be compared later. These
numbers are for the report, not a benchmark: one measured run before and one
after is enough. Repeat only when the difference is within noise and that
difference is the point of a change.

- pass/fail: if it isn't green, stop and report. Pruning starts from green only,
  otherwise you can't tell what you broke.
- test count, and the number of cases inside tables/parametrized tests
- wall time, with caches bypassed (e.g. `go test -count=1`) so you measure the
  tests and not cache hits; for compiled languages note build and run
  separately. Bypass caches with flags or a throwaway location, never by
  clearing shared ones: `go clean -cache` / `-testcache` / `-modcache`, a
  global `cargo clean`, or wiping `~/.cache` hit every project on the machine.
  For a cold build, point the cache at a temp dir for that one command
  (`GOCACHE=$(mktemp -d)`, `CARGO_TARGET_DIR=$(mktemp -d)`) and delete it
  afterwards.
- peak memory (`/usr/bin/time -l` on macOS, `/usr/bin/time -v` on Linux)
- the slowest tests (the runner's per-test timing: `--durations`, `-json`,
  `-v` output)
- what the run leaves behind: files in the repo or the system temp dir, cache
  and build dirs and their size (`git status --ignored`, `du -sh`)

## 3. Find candidates

Read the tests and the code they test. Look for:

**Value**
- **Duplicate**: same behavior through the same path as another test. Different
  inputs that hit the same branch are duplicates; keep one representative —
  the most informative one: a boundary value, a non-default value. When a
  duplicate case sits next to an untested boundary of the same branch (e.g.
  `2048` next to an unchecked `< 1024` threshold), turn the duplicate into the
  boundary case instead of just deleting it: same test count, more bugs caught.
- **Cross-level duplicate**: an integration/e2e test re-checking what a unit test
  already covers. Keep the cheaper one.
- **Tautology**: can't fail. Asserts what was just set, compares a mock's
  output to its own configuration, checks a type is itself, has no assertions.
- **Tests the platform**: language, stdlib, framework, derive macros, getters and
  setters, constructors that only assign fields.
- **Tests the mocks**: so much is mocked that only the wiring is checked.
  Prefer real objects, then fakes, then mocks; don't mock types you don't own.
- **Change detector**: asserts call order, internal call counts or private
  details that can change without changing behavior. Rewrite to assert the
  observable result, or delete if the result is covered elsewhere. Not a
  change detector: a golden file or snapshot pinning a contract another
  process reads (wire format, API response, persisted keys, rendered prompt,
  generated file). That is behavior; keep it. What goes is a hand-written
  assertion repeating text a golden already pins.
- **Dead**: skipped/ignored without a reason or issue link, or targeting code
  that no longer exists.
- **Default-value data**: passes only because the expected value equals a
  default (0, "", empty, first enum value). Use distinct non-default values.
- **Flaky**: don't delete it — that loses the coverage silently. Find the cause
  (order dependence, shared state, real time, sleeps) and fix it, or report it.

**Current state, not history.** Tests are a specification of what the code does
now. History belongs in version control and the issue tracker.
- A test whose only content is "the old thing is gone" (`old format no longer
  accepted`, `legacy flag removed`, asserting `!= oldValue`) is noise: delete it,
  or if it's the only check of that path, rewrite it to assert the current
  behavior positively (`== newValue`).
- A real regression test stays — it guards a behavior that once broke — but is
  named after the behavior it protects, in present tense. `TestTotalNoLonger
  PanicsOnNil` → a `nil cart totals 0` case; `test_bug_1234` → the behavior, with
  the issue link in a comment if it's useful.
- Comments like "previously returned nil", "fixed in v2", "used to panic" are
  removed or rewritten as the current contract.

**Readability and structure**
- **Could merge**: near-identical tests that differ only in data become one
  table-driven/parameterized test, in the form the language community uses
  (see the reference). Don't force a table when cases need different setup or
  different assertions — `if tc.special` branches inside the loop mean the
  table is wrong.
- **Logic in tests**: loops, conditionals, try/except used to check results.
  Replace with parameterization and the runner's built-in raise/panic checks.
- **Eager test**: several scenarios in one test, calling the code again after
  asserting. Split along behaviors.
- **Unclear failure**: a failure message that doesn't say which input, what
  came back, and what was expected; rows identified by index.
- **Names**: describe behavior (scenario and expected outcome), following the
  language's naming convention. A test name that just mirrors the method name
  with a counter (`test_parse_2`) says nothing.
- Keep tests DAMP rather than DRY: a little repetition that keeps each test
  readable on its own is fine. Don't build a mini-framework to remove it.

**Speed and resources**
- **Sleeps**: `sleep` used to "let things settle" or wait for something. If
  nothing asynchronous is happening, delete it. Otherwise wait on the actual
  condition (channel, join, event, poll with timeout) or use a fake clock.
- **Expensive per-test setup** that is read-only: build it once and share it
  (broader fixture scope, `sync.Once`, a single integration binary). Only share
  what no test mutates.
- **Oversized fixtures**: a test that generates or loads far more data than the
  behavior needs. Shrink the data, or keep one dedicated test for the large case.
- **Leaked artifacts**: files written to fixed paths in the repo, cwd or global
  temp dir; not removed. Use the runner's per-test temp dir.
- **Global state**: env vars, cwd, singletons, fixed ports. Makes tests
  order-dependent and blocks parallelism.
- **Parallelism** where tests are isolated and the runner supports it.
- **Slow tests in the default run**: integration/network/large tests that could
  move behind the language's standard gate (build tag, marker, `#[ignore]`),
  if the project already has such a split or the user agrees to one.
- **Build cost** (compiled languages): many test binaries, heavy debug info,
  separately compiled doctests — see the language reference.

**Keep**, even if it looks redundant: the only test covering a branch or error
path; a regression test (renamed, not removed); an edge case someone clearly
added on purpose (boundaries, empty input, unicode, overflow); golden files
pinning a contract; an assertion on text when the text is the only way the
behavior shows. When unsure
whether something is covered elsewhere, check — temporarily break the code path
and see which tests fail. If unsure after that, keep it.

## 4. Plan

Present the plan before changing anything: the candidates grouped by file, one
line each, in the format of the report's "Changes" section below. Ask which to
apply. If the user approved changes up front, skip the question: apply the safe
ones and keep anything risky (shared fixtures, parallelism, new dependencies
other than one a reference prescribes,
project-wide config like build profiles) as proposals.

The reader is busy. They should get the outcome from the first screen and
reach for the details only when they doubt a specific change. So the report is
one document, written once at the end (or once with the plan, if you're waiting
for approval). Don't write a plan section and then a results section that
repeats it.

```
# Test cleanup: <scope>

| | before | after |
|---|---|---|
| tests (cases) | 15 (15) | 6 (13) |
| test code lines | 146 | 112 |
| wall time | 1.1 s | 0.2 s |
| peak memory / artifacts left | ... | ... |

Bugs still caught: <how it was checked, one line>. Production code: unchanged.

## Changes
### path/to/test_file
- `test_name` — <category>: <reason, a few words>. → <delete | merge into X | rename to Y | rewrite: ... | speed: ...> [still catches: <mutation>, for merges and rewrites]

## No longer guarded
Only if some behavior lost its last test on purpose (exact wording, pixel
layout, a decision rather than a bug). One line each, so the user can object.

## Kept on purpose
Only the non-obvious ones (looked redundant but are the sole check of something).

## Proposals (not applied)
Risky or project-wide changes, and coverage gaps noticed along the way.
```

No baseline prose, no restating the table in sentences, no list of tests that
were fine as they were. Write it in the user's language.

## 5. Apply

- Change test code only. Don't touch production code to make a test removable.
  Project config (build profiles, runner config) only with the user's approval.
  The one exception is the test dependency a language reference prescribes
  (testify in Go): add it to the manifest and list it in the report.
- Never delete or weaken a failing test to get to green.
- When merging into a table, every case that existed before exists after (unless
  it was reported as a duplicate). Count cases before and after.
- Remove helpers, fixtures and imports left unused.
- Rerun the suite. After introducing shared fixtures or parallelism, run it
  several times and in random order where the runner supports it (`-shuffle`,
  `-p randomly`, `-race` for Go) — sharing is where flakiness comes from. For
  timing-sensitive suites, also run it under load (more parallel jobs than
  cores) before and after, and report the failure rate, not just one green run.
- A speed fix that would need a new seam in production code (an injectable
  clock, a configurable timeout) is a proposal, not a change: production code
  stays as is.
- Spot-check that the pruned suite still catches bugs: for each behavior whose
  tests you deleted or merged, break it temporarily and confirm a test fails.
  Do the breaking in a throwaway copy of the project when that's practical,
  so an interrupted run can't leave real code broken. Otherwise restore the
  original exactly. One break per such
  behavior is enough; behaviors whose tests you didn't touch need none.
  Production files must be byte-identical at the end (`git diff`, or compare
  with a copy saved before the first break).
- If the cleanup lands in several branches or pull requests, repeat the
  spot-checks once on the combined result: a behavior can lose its last test
  when two separately safe deletions meet.
- Clean up anything the runs left behind.

## 6. Final message

Write the report (format above), then give the user the before/after table, one
line per kind of change, and the proposals. Point to the report for the rest.

## Background

The principles above come from: Software Engineering at Google, ch. 11–14
(test sizes, test via public APIs, behaviors not methods, DAMP not DRY, real >
fake > mock); Google Testing Blog (change-detector tests, don't overuse mocks,
narrow assertions, actionable failures); xUnit Test Patterns (obscure, eager,
fragile, slow and erratic test smells); Martin Fowler on non-determinism and the
test pyramid; Kent Beck's Test Desiderata.
