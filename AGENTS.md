# Agent guidance for tuilib

tuilib is a Go library for terminal UIs, built on Bubble Tea. This file is
short on purpose: the rules, packages and examples are in the knowledge
bundle, and you read only what the task needs.

## Before writing code

Open [`kb/index.md`](kb/index.md) and follow its **Using this bundle**
section: the rules and anti-patterns indexes first, then the page for each
package you use, then the closest example.

The rules almost every task touches:

- A TUI is a root `screen.Screen` handed to `app.New`; its `Layout()` is a
  `layout.VStack`/`HStack` of `Fixed`/`Flex` nodes, never `height - N` math
  (rules 1, 2).
- Components start from a theme builder (`t.List()`), and `SetTheme` rebuilds
  them carrying `State()` / `Restore` (rules 3, 4).
- `IsCapturingKeys()` is true while a field or filter owns input, and every
  message is forwarded to every component (rules 5, 6).

## Working on tuilib itself

- **Where things are.** Rules and anti-patterns are agent-written and live in
  [`.agents/rules/`](.agents/rules/), one file per rule; numbers are stable and
  cited as "rule N" across the code. Add or change a rule there when you learn
  something an agent must not get wrong again. Agent notes:
  [where to look](.agents/where-to-look.md) for each package and the
  [layout cheat sheet](.agents/layout-cheatsheet.md). Glossary: `CONTEXT.md`.
  Human docs: `docs/`, the GitHub Pages site (nav in `zensical.toml`; `task
  docs:build` checks it).
- **Generated; never edit.** `kb/` (except `kb/log.md`), built by `task
  kb:generate` from `.agents/`, `CONTEXT.md`, `docs/`, `README.md`,
  `CHANGELOG.md`, Go doc comments and `examples/`. Change any of those and
  regenerate in the same change. The bundle's authored prose is in
  `scripts/kb/concepts.yaml`.
- **Docs code compiles.** Go blocks in `docs/`, `.agents/` and `README.md` are
  type-checked against the API (`task docs:snippets`). An excerpt may use
  `s.list`, `t` or `msg` undeclared: `internal/docsnippets/testdata/skeleton.go`
  supplies them. A block meant not to compile takes
  `<!-- snippet: skip — why -->` on the line before its fence.
- **Every consumer-visible change goes in `CHANGELOG.md`** under Unreleased,
  in the same change (rule 37).
- **Checks.** `task check` (build, vet, tests, integration tests). `task
  kb:ci` is the required `kb` check on pull requests; `task kb:mutants` proves
  each of its checks can fail. `.cursor/skills/verify-tuilib` drives the real
  TUI in tmux for anything a user would see.
