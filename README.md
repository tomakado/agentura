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

## Layout

```
.claude-plugin/
  marketplace.json   # this repo as a marketplace
  plugin.json        # this repo as a plugin
skills/<name>/SKILL.md
```

## License

[MIT](LICENSE)
