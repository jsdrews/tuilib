# tuilib verification map

This directory is the maintained source for verifying what a user of tuilib's
examples sees and touches. Read this index, then use the matching feature file
as the recipe. All recipes drive `examples/launcher` through `scripts/drive`.

## Baseline preconditions

- From the repo root: `D=.cursor/skills/verify-tuilib/scripts/drive` and
  `export VERIFY_RUN=<feature>-$(date +%H%M%S)`.
- `$D build` after the last source change; `$D doctor` shows no WARN.
- `$D start v1` (160x45). The screen shows breadcrumb `Examples`, the menu
  `examples · 6` with `▸ Workbench` highlighted, and `? help` bottom-left.
- Default look is Dark palette + Filled surface (isolated empty config).
- Never drive a session this run didn't start; `$D doctor` lists the socket's sessions.

## Driving conventions

- Every recipe starts from a fresh `$D start` unless it says otherwise.
  Screens keep state (filters, marks, console contents) for the session's life.
- Find click targets with `$D find`; don't hard-code coordinates.
- After each action, `$D wait` for the visible result before the next one.
- Send keys one per arg (`$D keys v1 Down Down Enter`); text with `$D type`.

## Proof and skip reporting

- Snap before and after each action (`$D snap`), and `$D note` the feature ID
  and entry point (key or mouse) it exercised.
- Colour-only state (focused pane under Filled, highlighted button, palette) is
  proved from the `.ansi` capture, not the `.txt`.
- Side effects count: notices must also show in the output console.
- If an entry point can't be reached, report the command attempted and why;
  don't report it verified through a different entry point.

## Feature entry contract

Each feature file has an H1, one paragraph, then exactly four H2s in order:
`Sub-features`, `How to get to it (user POV)`, `Driving it with drive`
(starting with `Preconditions:`, then labeled bullets pairing action → command
→ observable result), and `Gotchas`.

## Features

- [Launcher and screen stack](./launcher.md) — open a showcase, breadcrumb, esc back, quit.
- [Workbench](./workbench.md) — filterable table, click-to-focus, marking + action menu, notices, confirm and alert modals.
- [Output console](./output-console.md) — `o`, the badge, captured subprocess output and exit status.
- [Help overlay](./help-overlay.md) — `?`, grouped bindings, `/` search, close.
- [Palette and surface](./theming.md) — `t` / `T` swaps, with state surviving the rebuild.
