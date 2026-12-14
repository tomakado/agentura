---
name: branch-to-main
description: Land a finished branch on main the way the repo does it, then clean up. Use when the user says to merge, land, squash, "ship it to main", finish or wrap up a branch, worktree or session. Updates the branch from main, runs the project's full check on the result, lands it in the repo's style (one squashed commit, a PR merge, or a merge commit, with the repo's message format), waits for CI in the background, removes the branch and worktree once landed, and ends with a one-command way to try the result. Merges and pushes only because the user asked for it in this conversation.
---

# Branch to main

The user's request to merge or land is the authorization for this branch. It
doesn't extend to other branches, and it doesn't cover pushing or deploying
unless they said so or the repo's landing flow is a pull request merge.

## 1. Look at the state

- Uncommitted or untracked changes on the branch: commit what belongs to the
  task (ask only if something looks unrelated), and leave nothing behind.
- The base: which branch is main, how far behind the branch is, whether a pull
  request exists and its CI status.
- How this repo lands work, from its history and docs (CONTRIBUTING, CLAUDE.md,
  recent `git log --first-parent main`):
  - one squashed commit per task, merge commits, or rebased commits;
  - the commit subject format (`<area>: <summary>`, `<task>: <summary>`,
    conventional commits, a PR number suffix);
  - whether work lands through pull requests or locally;
  - whether commit trailers (co-author, session links) are wanted or banned.

## 2. Update from main

Bring main into the branch (rebase or merge, whichever the repo uses for
branches). Resolve conflicts by keeping both sides' intent, not by taking one
side wholesale; read what main changed in the conflicting code first.

## 3. Check the result

Run the project's full check, the same as CI (`ci`, `check`, the CI config's
commands), on the updated branch. Red means stop and fix, not land. See
[verify-before-done](../verify-before-done/SKILL.md).

## 4. Land

- **Through a pull request** (the repo uses them, or one is already open):
  push the branch, open or update the PR, wait for CI in the background
  (watch it; don't sleep on a timer, don't ask the user to tell you when it's
  done), fix failures, then merge with the method the repo uses.
- **Locally, as one commit**: `git merge --squash <branch>` on an up-to-date
  main, then one commit in the repo's message format summarizing the task (not
  the branch's commit list). Several landings of the same task in a row fold
  into one commit if the repo does that.
- **Never** put the branch's tree directly on top of main (`checkout <branch>
  -- .`, a tree copy): it silently reverts whatever main gained since. If the
  branch shares no ancestor with main (main's history was rewritten), don't
  merge it as is: compute the three-way result against the right base, then
  check that the final diff against main is exactly the branch's changes.
- Push main only if the user asked to push, or the repo's flow is a PR merge
  (which pushes by design).

## 5. Clean up

Only after confirming the work is on main (`git branch --merged`, or the PR
shows merged, or the squashed diff is in main):

- delete the branch, locally and on the remote if you pushed it;
- remove the worktree, if the branch had one;
- stop dev servers and background processes started for this branch.

Never delete a branch or worktree whose changes aren't on main.

## 6. Report

- What landed: the commit hash or PR link, and the commit subject.
- What was checked, in a line ("`just check` green on the merged result").
- What was cleaned up.
- One command to try it, using the project's own run recipe.

This differs from a "ship" flow that opens a pull request and waits for a
human to merge: this skill finishes the landing, because the user asked it to.
