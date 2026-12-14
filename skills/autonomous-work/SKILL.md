---
name: autonomous-work
description: Keep working without the user until every agreed stage is done, then report once. Use when the user says they're leaving or going to sleep and will check the result later, hands over a list of tasks to run in order, says "merge when green" or "do it all, I'll look tomorrow", sets a long-running goal, or approves a design and walks away. Checks access up front while the user is still there, never stops to ask mid-run, makes calls inside the agreed scope and logs each as a ruling (what, why, cost if wrong), parks out-of-scope findings, waits on CI and jobs in the background instead of sleeping or asking, verifies each stage, cleans up, and ends with one report. Only does irreversible steps (merge, push to main, deploy, delete) that the user explicitly authorized.
---

# Autonomous work

When the user is away, every stop costs them the whole time they're gone. The
goal is that they come back to finished work and a short list of decisions you
made for them, not to a question you asked an hour after they left.

## 1. Before they leave

As soon as the handoff is clear, while the user may still be there:

- **Restate the scope in one or two lines**: which stages, in which order, and
  where it ends ("plan, implement, review and fix all three parts; open PRs;
  merge each on green").
- **Note the authority you have.** Irreversible or outward steps (merging,
  pushing to main, tagging, deploying, deleting branches or data, posting
  anywhere) happen only if the user said so for this run. If they didn't, you
  prepare everything up to that step and put the request in the final report.
- **Check access now.** Try the credentials, remote access, CI, deploy tooling
  and anything else a later stage needs, and say at once what's blocked. A
  blocker found at 3 a.m. can't be fixed by a user who is asleep.

## 2. While they're away

- **No questions.** Don't stop to ask "shall I start the next part?",
  "merge?", or which of two options. Decide.
- **Decide within the agreed scope** and record each decision as a ruling in a
  log next to the plan (or `docs/…-rulings.md`, or the PR description):
  `what — why — what it costs if wrong`. Technical and product calls inside the
  spec are yours to make; use the product judgement the user would expect
  (see brainstorming's "Making calls").
- **Park, don't expand.** Findings outside the scope (a bug elsewhere, a
  refactor idea, a missing feature) go to a follow-ups list with one line
  each. Don't do them.
- **Review findings get fixed**, minor ones included, unless a fix would
  contradict the spec; then it's a ruling or a follow-up.
- **Wait on conditions, not clocks.** Watch CI, a job or a deploy in the
  background and act when its state changes. No `sleep 900`, no asking the user
  whether it finished.
- **Route around capability limits, never around denials.** If a tool is
  unavailable or can't launch (a sub-session that won't start from an
  automated turn, a command that needs an interactive terminal), do that stage
  another way: in this session, or with a subagent or background worktree.
  Don't stop at "here are the commands to run" when you're authorized to run
  them. But if a permission prompt was denied or a policy blocks the action,
  that's a "no": never retry it by another route. Log it under "Blocked" and
  continue with work that doesn't depend on it.
- **Verify every stage** before moving to the next, as in
  [verify-before-done](../verify-before-done/SKILL.md).
- **Keep a progress trail** the user can check without asking you: PR links,
  commit hashes, times, CI results, in the log or the PR.

### When to actually stop

Only when continuing would do something irreversible you weren't authorized
to do, or when the spec contradicts itself in a way that changes what gets
built. Even then: park that item, record why, and continue with everything
that doesn't depend on it.

## 3. Clean up

Delete branches and worktrees you created once their work has landed (never
unmerged work), stop background processes and servers you started, and remove
temporary files.

## 4. The final report

One message, in this order:

1. **Outcome**: what's done, one line per stage, with links or hashes.
2. **Rulings**: the decisions you made for them, each `what — why`, most
   consequential first.
3. **Needs your yes**: irreversible steps you prepared but weren't authorized
   to take (merge this PR, push main, deploy), each with the exact action.
4. **Blocked or not verified**: what couldn't be done or checked, and why.
5. **Follow-ups**: the parked list.

No questions about what to do next beyond "Needs your yes".
