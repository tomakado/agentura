---
name: test-driven-development
description: Build new behavior and fix bugs test-first. Use when implementing new logic (parsing, rules, calculations, state changes) or fixing a bug, before writing the implementation, and whenever the user mentions TDD, test-first or red/green. Red-green-refactor - write one failing test for the next behavior, run it and watch it fail for the right reason, write the least code that makes it pass, run the whole suite, then clean up. Keeps tests honest - each names the bug it catches, asserts hand-derived values, and exercises real code rather than mocks. Stack-agnostic. Also use when the user asks to "write a test for this bug". Refactors, moves, deletions and infra are guarded by the existing suite instead; prompt wording, LLM output style, eval harnesses, spikes, generated code and config get no new tests unless the user asks.
---

# Test-driven development

Write the test first. Watch it fail. Write the least code that makes it pass.
Clean up. Repeat.

The point of watching it fail: a test you never saw fail might not test
anything. It can pass because it asserts the wrong thing, never reaches the
code, or compares the code to itself. A red run against missing behavior is the
only cheap proof that the test can catch the bug it's meant to catch.

## When

**Test-first:**

- New behavior in logic you can call directly: parsers, validation, rules,
  calculations, state machines, data transformations, fetchers against a fake.
- Bug fixes: reproduce the bug as a failing test first. The test proves the fix
  and guards against regression.

**The existing suite is the guard** (no new test-first cycle):

- Refactors, moves, renames and deletions: make sure the behavior you're
  touching is covered and green before you start, keep it green after each
  step, and run the mutation check (below) on anything whose tests you
  changed. If something isn't covered, add the missing test before you move it.
- Infrastructure: CI, build, deployment, compose files, configuration.

**No new tests, unless the user asks:**

- Prompt wording and the style or format of LLM output. That is steered
  through the prompts (and judged by running them on real cases), not by
  regex or code validators that pile up in the codebase.
- Eval and test harnesses: running the evals or the suite exercises them.
- Throwaway spikes and generated code.

If you explored without tests to learn how something works,
that's fine: treat the exploration as a spike, set it aside, and build the real
thing test-first. Don't bolt tests onto the spike code afterwards; tests
written to fit existing code verify what you remembered, not what you'd have
discovered.

## 1. Learn the project's testing setup

Find the test command (Makefile/Taskfile/justfile, CI config, README), the
command CI runs (often a `ci`/`check` target that also lints), the runner, the
assertion library, fixtures and helpers, and where tests live. Use what's
there; don't introduce a second assertion library or test layout. Follow the
project's test layout: if each subject has one table test or one test with
subtests, a new behavior is a new case in it, not a new top-level test. If the
project has no tests at all, propose the language's standard setup in one line
before adding one.

## 2. Red: one failing test

Write one test for the next small behavior:

- **One behavior.** "and" in the name usually means two tests.
- **A name that states the behavior**: the scenario and the expected outcome,
  in the language's naming convention.
- **The API you wish you had.** Writing the call first is how you design it. If
  the test is awkward to write, the interface is awkward to use.
- **Real code.** Mock only what's slow, external or non-deterministic (see
  [references/writing-good-tests.md](references/writing-good-tests.md)).
- **Hand-derived expected values**: literals, not values computed by the code
  under test.

Before writing the body, name the production change that would make this test
fail. If you can't, the test isn't checking anything yet.

## 3. Verify red

Run just that test. Always; this is the step that makes it TDD.

- It must **fail**, not error. A compile error, import error or typo in the test
  is not a red; fix it and run again. (In compiled languages, a stub that makes
  the test compile and return a wrong value is the usual way to get a real
  failure.)
- The failure message must be the one you expect: missing behavior, not
  something incidental.
- **It passes?** Either the behavior already exists (then you're documenting it,
  not driving it; check whether that's what you wanted) or the test is wrong.
  Fix the test until you can see it fail.

## 4. Green: the least code that passes

Write the simplest code that makes the test pass. No options, parameters or
generality the tests don't ask for yet; no refactoring of surrounding code; no
"while I'm here". The next test will force the next piece of generality if it's
needed.

The same goes for mechanisms: a check, threshold, validator, retry, option or
dependency bump that isn't in the agreed design or the request doesn't go in.
Mention it as a one-line proposal instead.

## 5. Verify green

Run the test again, then the project's whole test command, not just your file.
A green run of the test you wrote is not a green suite.

- Your test fails: fix the code, not the test (unless the test was wrong, and
  then say so).
- Other tests fail: fix them now, or stop and report if they were already
  failing before you started. Every failure you saw goes into your report by
  name, including ones you didn't cause.
- Output stays clean: no new warnings, no stray logs.

## 6. Refactor

Only on green. Remove duplication, improve names, extract helpers, in both code
and tests. Run the tests after each step. Refactoring doesn't add behavior; a
new behavior starts with a new failing test.

Then the next test, back to step 2.

## Fixing a bug

1. Reproduce it first, by hand or from the report, so you know the symptom.
   If the cause isn't obvious, find it with
   [systematic-debugging](../systematic-debugging/SKILL.md) before writing
   the fix.
2. Write a test that fails because of the bug, at the lowest level that shows
   it. Name it after the behavior it protects, in present tense ("empty email
   is rejected"), not after the bug or the ticket.
3. Verify red: it fails with the bug's symptom.
4. Fix the cause. Verify green; run the whole suite.

## Tests that earn their place

Read [references/writing-good-tests.md](references/writing-good-tests.md) when
writing or changing tests, adding a mock, or adding a test helper. The short
version:

- Each test names the bug it catches; a test only intentional changes can fail
  is a change detector.
- Expected values are derived by hand, never by the code under test.
- Assert on the real component's behavior, never on a mock.
- Prefer real objects, then fakes, then mocks; mock the slow or external level
  and keep the rest real.
- Test your code's contract, not the language, the framework or trivial
  getters.

When the suite itself has grown bloated or slow, that's a cleanup job for
[prune-tests](../prune-tests/SKILL.md), not something to fix in passing.

## Before calling it done

For test-first work:

- Every new behavior has a test, and you watched each one fail first, for the
  expected reason.
- Edge cases and error paths that matter are covered: empty, zero, missing,
  malformed, boundary values, unauthorized.
- Mutation check: for each realistic mistake in the new code (wrong constant,
  wrong branch, missing side effect, default return, missing validation),
  at least one test would fail.

For all code changes, including refactors and infra guarded by the existing
suite:

- The project's CI-equivalent check passes (the `ci`/`check` target, which
  usually adds lint and format to the tests), plus its integration target if
  your change touches what that covers. You ran it after your last change.
  Report it as [verify-before-done](../verify-before-done/SKILL.md) describes:
  what you ran and what it printed, never green from memory.

If you wrote code before its test, the honest fix is to set the code aside,
write the test, watch it fail, and then bring the code back (or rewrite it).
That is a small cost; trusting an untested-first test is a larger one.

## When stuck

| Problem | Try |
|---------|-----|
| Don't know how to test it | Write the assertion first, then the call you wish existed. Still unclear: ask the user. |
| Test needs a huge setup | The design has too many dependencies. Extract helpers; if still huge, simplify the interface. |
| Everything has to be mocked | The code is too coupled. Inject the dependency; push I/O to the edges. |
| Can't make it fail | You're testing existing behavior, or the test doesn't reach the code. Break the code on purpose to see. |
| Test asserts timing and fails on a busy machine or a debug build | Measure CPU time, scale the budget for debug builds, or move it to a benchmark. Don't make the whole suite run optimized builds for it. |
| Test is flaky | Find the cause (time, order, shared state, sleeps) with [systematic-debugging](../systematic-debugging/SKILL.md). Don't retry until green. |

## Signs you're off track

These apply to work in the test-first tier; refactors and infra lean on the
existing suite, and prompt or harness changes get no new tests.

| Thought | Reality |
|---------|---------|
| "Too simple to test" | Simple code breaks too, and the test takes a minute. |
| "I'll add tests after" | Tests written after pass immediately, which proves nothing about them. |
| "I already tested it manually" | Manual checks leave no record and don't rerun when the code changes. |
| "It's faster to write it all and test at the end" | Until a test fails and you don't know which of twenty changes caused it. |
| "This test passed straight away, good" | A test you never saw fail is unproven. Make it fail. |
| "I'll mock it to be safe" | Mocks hide integration bugs. Mock only the slow or external part. |
| "Let me just make this one other test pass by tweaking it" | Changing an assertion to get green is deleting a test. Find out why it fails. |

## Background

Adapted from the `test-driven-development` skill in
[obra/superpowers](https://github.com/obra/superpowers) (MIT, © 2025 Jesse
Vincent); see [NOTICE](../../NOTICE). Kent Beck, *Test-Driven Development: By
Example*; the test-quality rules share their sources with
[prune-tests](../prune-tests/SKILL.md).
