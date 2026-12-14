---
name: systematic-debugging
description: Find the root cause of a bug before changing any code, then fix it once. Use whenever something is broken or behaves unexpectedly (failing or flaky test, crash, wrong result, build or CI failure, performance regression), when the user asks why a live system did or chose something, before proposing a fix, especially when a quick fix is tempting or earlier fixes failed. Reads the error fully, reproduces it reliably, checks what changed, gathers evidence at component boundaries, traces bad values back to their source, compares with working code, tests one hypothesis at a time, and fixes the cause with a failing test first. Stops and rethinks the design after three failed fixes. Stack-agnostic, with techniques for tracing, flaky tests, test pollution and layered validation. Also use when the user says "debug", "why does this fail", "why did prod do X", "investigate", "it's broken" or "stop guessing".
argument-hint: "[symptom, failing test or error]"
---

# Systematic debugging

Find the root cause before attempting a fix. A fix aimed at a symptom hides the
bug, moves it, or adds a new one, and each guess makes the next one harder to
read. Investigating first is faster than guess-and-check, even for bugs that
look simple, and most of all under time pressure.

Symptom: `$ARGUMENTS` if given, otherwise what the user described.

Work through the phases in order. Don't propose a fix until phase 1 has given
you a cause you can explain.

Read-only checks (logs, a database query, the code, a request to the service)
are done, not offered. Never end with "want me to look into it?": look, then
report. Ask the user only what data, config, docs and code can't tell you.

## 1. Investigate the root cause

1. **For a live system, start from the record of that exact run.** When the
   question is "why did it do X" or "why did this item come out wrong", the
   first evidence is what actually happened: the logs, job or workflow history,
   database rows of that specific run, read through the project's documented
   access path (its README, runbooks, CLAUDE.md). Reasoning from the code alone
   produces plausible stories, not answers. If that access path is blocked, say
   so in one line with the exact command that failed and what you need; don't
   quietly switch to a different channel (scraping a web UI, guessing from
   code) and present that as the answer.
2. **Check what is actually running.** Which build, branch, process, config and
   environment the symptom comes from, from live state (`ps`, the running
   version, the deployed tag), not from output you saw earlier in the session.
   A fix to code that isn't the code being run fixes nothing.
3. **Read the error completely.** The whole message, the whole stack trace,
   warnings printed before it, line numbers, error codes. It often says exactly
   what's wrong.
4. **Reproduce it reliably.** Find the exact steps or the smallest command that
   triggers it, and whether it happens every time. If it doesn't reproduce,
   gather more data (logs, environment, timing, inputs); don't guess.
5. **Check what changed.** `git log` / `git diff` since it last worked, new or
   upgraded dependencies, config, environment, data. `git bisect` with the
   reproduction command finds the commit when the history is long.
6. **Measure the scope.** Before explaining one case, sample a few others of
   the same kind (other items, other sources, other users, other runs) and say
   which it is: one case, one source or input, or systemic. Different instances
   of "the same" symptom often have different causes.
7. **In a system with several components** (CI → build → deploy, API → service
   → database), don't guess which layer breaks; measure. Add temporary
   diagnostics at each boundary (what goes in, what comes out, which config and
   environment each layer actually sees), run once, and let the output show
   where the data goes wrong. Then investigate that component.
8. **Trace the data flow.** When the error surfaces deep in the call stack,
   follow the bad value backwards to where it originates and fix it there. See
   [references/root-cause-tracing.md](references/root-cause-tracing.md).

## 2. Compare with what works

1. **Find working code** in the same codebase that does something similar.
2. **Read the reference completely.** If you're following a pattern, a library's
   documented usage or another implementation, read all of it rather than
   skimming for the part you think matters.
3. **List every difference** between working and broken, however small. Don't
   rule one out because "that can't matter" without checking.
4. **Check the dependencies and assumptions**: what other components, settings,
   environment and ordering the code needs.

## 3. Test one hypothesis at a time

1. **State it**: "X is the root cause because Y". Write it down, specifically.
2. **Test it with the smallest change** that would confirm or refute it: one
   variable at a time, often a log line or an assertion rather than a fix.
3. **Confirmed?** Go to phase 4. **Refuted?** Form a new hypothesis from what
   you learned. Undo the experiment; don't stack changes.
4. **When you don't understand something**, say so ("I don't understand why X
   happens"), then read, research, or ask the user. Don't paper over it.

## 4. Fix the cause

1. **Write a failing test** that reproduces the bug, at the lowest level that
   shows it: an automated test if the project has them, otherwise a small
   script. Watch it fail with the bug's symptom. Follow
   [test-driven-development](../test-driven-development/SKILL.md).
2. **Make one fix** that addresses the root cause. No bundled refactoring, no
   "while I'm here" improvements.
3. **Verify.** The new test passes, the project's whole check passes, and the
   original symptom is gone when you repeat the original reproduction (for a
   live system: on the next real run, once it can exist). Report what you ran
   and what it showed, following
   [verify-before-done](../verify-before-done/SKILL.md).
4. **Consider defense in depth** when bad data caused it: validate at the layers
   it passed through, so the next path to the same bug is closed too. See
   [references/defense-in-depth.md](references/defense-in-depth.md).
5. **Clean up** temporary diagnostics, debug logging and experiment leftovers.

### If the fix doesn't work

Stop and count the fixes you've tried. With fewer than three, go back to
phase 1 with what the failed fix taught you. Don't add another fix on top.

**After three failed fixes, question the design, not the next hypothesis.**
Signs of an architectural problem: each fix reveals new shared state or
coupling somewhere else; fixes need large refactors; each fix creates a new
symptom elsewhere. Stop and discuss with the user whether the approach is
sound before attempting a fourth fix.

## Reporting

Answer the question that was asked, in the first line, in plain words: "the
post took its picture from the second article because the first one had
none". Then the evidence, then the fix or the options. No internal identifiers
or invented jargon the user would have to ask about; if a term is needed, say
what it is. Say what you checked and what you didn't.

## Specific situations

- **Flaky test, timing, async.** First measure the flake: run it many times,
  under load (parallel runs, more threads than cores), and record the failure
  rate. Replace sleeps and arbitrary timeouts with waiting on the actual
  condition, see
  [references/condition-based-waiting.md](references/condition-based-waiting.md).
  After the fix, run it the same way and record the rate again.
- **Only the user's device or environment shows it** (a rendering glitch, a
  platform quirk, hardware): you can't see it, so don't ship a "probably" fix.
  First try to reproduce it yourself (an emulated viewport, device pixel ratio,
  OS, locale). Otherwise give the user a diagnostic build or switch with a few
  numbered variants, each isolating one suspect, and ask for a short result
  per variant ("1 ok, 2 broken, 3 broken"). One round of that usually beats
  several guessed fixes.
- **Something appears during the test run** (a stray file, a directory, a
  changed global) and you don't know which test causes it: bisect with
  [scripts/find-polluter.sh](scripts/find-polluter.sh), which runs test files
  one at a time and stops at the first one that creates it.
- **Passes alone, fails in the suite** (or the reverse): shared state or order
  dependence. Run in the runner's random order (`go test -shuffle=on`,
  pytest with `pytest-randomly`) and bisect the set of tests that run before it.
- **Truly external or environmental** (a flaky upstream, real timing,
  hardware): you're done investigating when you can show it. Document what you
  checked, handle it appropriately (retry, timeout, clear error), and add
  logging for next time. Most "no root cause" conclusions are an investigation
  that stopped early, so be sure first.

## Signs you're guessing

Stop and go back to phase 1 when you catch yourself thinking:

- "Quick fix for now, investigate later."
- "Let me just try changing X and see."
- "I'll make several changes and run the tests."
- "It's probably X, let me fix that."
- "I don't fully understand it, but this might work."
- "The reference does it this way, but I'll adapt it differently."
- Listing fixes before having traced the data flow.
- "One more attempt", after two have already failed.

Also watch the user's reactions. "Is that not happening?" means you assumed
without checking. "Will it show us…?" means you should have gathered evidence.
"Stop guessing" and "we're going in circles" mean exactly that.

| Excuse | Reality |
|--------|---------|
| "It's simple, no need for process" | Simple bugs have root causes too, and the process is quick for them. |
| "No time, it's urgent" | Guess-and-check thrashing is slower than investigating. |
| "I'll write the test after the fix works" | Without a test that failed first, you don't know the fix fixed it. |
| "Several fixes at once saves time" | You won't know which one worked, or which one broke something else. |
| "I see the problem" | Seeing the symptom is not understanding the cause. |
| "The code makes it clear what happened" | Read the record of the actual run first. |
| "Want me to check the logs?" | Check them, then report. |
| "That one item is broken, let me fix it" | Sample others first: one case, one source, or everywhere? |

## Background

Adapted from the `systematic-debugging` skill in
[obra/superpowers](https://github.com/obra/superpowers) (MIT, © 2025 Jesse
Vincent); see [NOTICE](../../NOTICE). David J. Agans, *Debugging: The 9
Indispensable Rules*; Andreas Zeller, *Why Programs Fail*.
