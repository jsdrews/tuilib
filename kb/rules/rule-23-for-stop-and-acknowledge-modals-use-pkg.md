---
type: Library Rule
title: 'Rule 23: For "stop and acknowledge" modals, use `pkg/alert`'
description: For "stop and acknowledge" modals, use `pkg/alert`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-23-for-stop-and-acknowledge-modals-use-pkg-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/23-for-stop-and-acknowledge-modals-use-pkg.md
  title: 'tuilib: .agents/rules/23-for-stop-and-acknowledge-modals-use-pkg.md @ v0.50.0'
---

# Rule 23: For "stop and acknowledge" modals, use `pkg/alert`

Same shape as
`pkg/confirm` but with a single OK button and an `alert.DismissedMsg`
result. Reach for it when the user *must* see and dismiss something
before continuing — surfaced errors, destructive-action results,
blocking notices. For passive feedback (success notices, transient
warnings) prefer the lighter `app.Info` / `app.Error` statusbar
messages from rule 20; the modal is heavier and breaks flow. The
chrome from `theme.Alert()` is intentionally neutral: for an
error-tinted look, override `ActiveColor` with `t.ErrorBG` (and
optionally `OKStyle` foreground with the same, or its background with
`t.ErrorFG` text when `Options.Chips` is set) — the component is
palette-agnostic and the semantics live in the override. For
dynamic-length messages (subprocess stderr, `%w`-chained errors,
multi-line API responses) set `Options.Autosize = true`: the modal
word-wraps at 80% terminal width (40-col floor), caps height at
60%, and scrolls the message region internally with the OK button
pinned to the last inner row (scroll keys per rule 25:
`↑↓`/`j`/`k`, `g`/`G`, `ctrl+u/d`, `PgUp/PgDn`). In autosize the
host composes with `layout.Sized(&s.modal)` alone — the modal
centers itself inside whatever bounds it gets, so the outer
`layout.Center(w, h, ...)` wrapper is redundant. Hosting,
`IsCapturingKeys`, `Help()` composition, and ZStack placement all
follow rule 22. See `examples/workbench`.

From [.agents/rules/23-for-stop-and-acknowledge-modals-use-pkg.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/23-for-stop-and-acknowledge-modals-use-pkg.md).
