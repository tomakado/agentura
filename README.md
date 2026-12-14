# agentura

Skills, plugins and other bits for agentic development, shared across personal
projects. Built for Claude Code first; skills follow the
[Agent Skills](https://agentskills.io) layout (`skills/<name>/SKILL.md`), so other
agents that read that format can use them too.

## Install (Claude Code)

As a marketplace:

```
/plugin marketplace add tomakado/agentura
/plugin install agentura@agentura
```

For a single session from a local checkout:

```
claude --plugin-dir /path/to/agentura
```

## Skills

| Skill | What it does |
|-------|--------------|
| `/prune-tests [path]` (or `/agentura:prune-tests`) | Cleans up a test suite: removes or merges tests that cost more than they catch, rewrites history-describing tests as current behavior, restructures to community conventions, and cuts run time, memory and leftover artifacts. Measures before/after and spot-checks that bugs are still caught. Stack-agnostic, with references for Go, Rust and Python. |
| `/brainstorming [idea]` (or `/agentura:brainstorming`) | Turns a half-formed idea into an agreed design before any code: reads the project and checks real data first, infers the intent instead of interrogating it, asks only the decisions that change what gets built (batched, each with a recommendation), lays out viable approaches, and writes a short design doc for approval. Can show mockups and options in a local browser tab (needs Node.js). |
| `/test-driven-development` (or `/agentura:test-driven-development`) | Red-green-refactor: one failing test, watched failing for the right reason, the least code to pass, the whole suite green, then cleanup. Includes rules for tests that catch real bugs rather than mocks. |
| `/systematic-debugging [symptom]` (or `/agentura:systematic-debugging`) | Root cause before any fix: reproduce, check what changed, gather evidence at boundaries, trace bad values back, test one hypothesis at a time, fix with a failing test first; rethink the design after three failed fixes. |
| `/verify-before-done` (or `/agentura:verify-before-done`) | Before claiming done, fixed or passing: fresh evidence for every claim (the CI-equivalent check, the reproduction repeated, artifacts opened, renames grepped), and an explicit list of what wasn't verified. |
| `/ui-polish` (or `/agentura:ui-polish`) | Looks at the UI before the user does: every changed surface in every theme, state and size, checked for consistency, each feedback item mapped to its change and evidence, plus what couldn't be seen. |
| `/autonomous-work` (or `/agentura:autonomous-work`) | For "I'm away, finish it": checks access up front, never stops to ask, logs its rulings, parks out-of-scope findings, waits on CI in the background, and ends with one report. Irreversible steps only when authorized. |
| `/branch-to-main` (or `/agentura:branch-to-main`) | Lands a finished branch in the repo's style (squash, PR merge or merge commit), after updating from main and running the full check; then removes the branch and worktree and gives a one-command way to try it. |

## Layout

```
.claude-plugin/
  marketplace.json   # this repo as a marketplace
  plugin.json        # this repo as a plugin
skills/<name>/SKILL.md
```

## License

[MIT](LICENSE). Some skills are adapted from
[obra/superpowers](https://github.com/obra/superpowers) (MIT); see [NOTICE](NOTICE).
