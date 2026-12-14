---
name: verify-before-done
description: Check before claiming. Use before saying work is done, fixed, working, passing or ready, before committing or handing over, before telling the user how a tool or UI will behave on their system, and after a subagent reports results. Every claim gets fresh evidence from this session, produced after the last change - the command run and its output, the reproduction repeated, the artifact opened, the renamed thing grepped everywhere - and the report says plainly what was verified and what wasn't. Also use when the user asks "did you check?", "are you sure?" or "is it actually done?".
---

# Verify before done

A claim the user later finds false costs more than the minute it takes to
check it, and after the second time, every claim reads as a guess. So: no
claim without evidence you produced in this session, after your last change.

## 1. List the claims

Before the final message, write down what you're about to assert: "tests
pass", "the bug is fixed", "the button now shows the count", "the dialog will
offer to save the password", "the subagent generated the files". Each one is a
claim, including the ones implied by "done".

## 2. Get evidence for each

| Claim | Evidence |
|-------|----------|
| Tests / build / lint pass | The project's CI-equivalent check (`ci`, `check`, the CI config's commands), run now, exit code and summary read |
| A bug is fixed | The original reproduction, repeated, no longer shows the symptom; the regression test fails without the fix |
| A live system behaves differently | The next real run, observed once it can exist (logs, the stored result), not a timer |
| Something looks or works right in a UI | You saw it, in every state it changed (see [ui-polish](../ui-polish/SKILL.md)) |
| A tool, dialog or setting will behave a certain way for the user | Checked for their version and environment (source, `--help`, docs for that version, a test run) |
| A rename or concept change is complete | Grepped everywhere: code, UI text, docs, tests, config, generated files |
| A subagent or background job produced something | The artifact exists on disk and is what was claimed (`ls`, open it, run it); no orphaned background process is still writing it |
| Generated output (text, images, data) is good | You read it against the intent and listed its defects yourself |

Rules for the evidence:

- **Fresh.** Run it after your last change. Output from earlier in the session
  proves nothing about the current state.
- **Live state, not memory.** Which process is running, which version is
  deployed, which branch is checked out: look now.
- **Read all of it.** Exit code, failure count, skipped tests, warnings. A
  summary line can hide a failure above it.
- **The whole thing.** The full suite, not your file; every page that shows
  the field, not the one you edited.

## 3. Fix or downgrade

Evidence contradicts a claim: fix it and check again, or drop the claim.
You can't get evidence (no access, can't reproduce the user's device, would
need a paid run): the claim becomes "not verified", with the reason and how
the user can check it.

## 4. Report

- Lead with the outcome in one line.
- For each claim, how it was verified, in a few words ("`just check`: green,
  412 tests"; "reran the failing request: 200").
- A separate, explicit line for what you did **not** verify and why. Never
  blend unverified claims into verified ones.
- No "should work", "probably fixed", "looks good" without having looked.

## Signs you're about to claim without evidence

- "It should work now."
- "The tests passed earlier."
- "The subagent says it's done."
- "I changed it in the main place, the rest follows."
- "This dialog normally shows…"
- "Ready for review" before the CI-equivalent check ran.
