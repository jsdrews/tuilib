---
type: Library Rule
title: 'Rule 25: Reserve arrows + hjkl for scroll, library-wide'
description: Reserve arrows + hjkl for scroll, library-wide
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-25-reserve-arrows-hjkl-for-scroll-library-wide-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/25-reserve-arrows-hjkl-for-scroll-library-wide.md
  title: 'tuilib: .agents/rules/25-reserve-arrows-hjkl-for-scroll-library-wide.md @ v0.50.0'
---

# Rule 25: Reserve arrows + hjkl for scroll, library-wide

Every component
that scrolls in a given axis uses the same bindings on that axis,
and arrow keys are aliases for hjkl (not separate verbs):

- Vertical: `↑`/`k` up, `↓`/`j` down, `g`/`G` top/bottom,
  `ctrl+u`/`ctrl+d` half-page.
- Horizontal: `←`/`h` left, `→`/`l` right, `0`/`home` to the start,
  `$`/`end` to the end. `pkg/table` additionally uses `shift+←` /
  `shift+→` to snap to the previous/next column edge.

The mouse wheel is on the same axis and follows the same rule: it
does exactly what `↓`/`j` does for the component **under the
pointer** — moves the cursor in `list`/`table`/`tree`/`inspector`,
scrolls the viewport in `logview`/`textview`/`pane`. It acts on
whatever is under the pointer whether or not that pane has focus,
and never takes focus: scrolling is navigation, not a claim on the
keyboard.

The pane (`pkg/pane`) owns the horizontal axis for every component
that embeds it (`list`, `table`, `logview`, `tree`, `inspector`,
`filter`, `input`); the cursor-owning component intercepts only the
vertical keys and lets horizontal keys fall through. So no
component-specific verb is allowed to consume an arrow or hjkl key.
In particular: `pkg/tree` and `pkg/inspector` do **not** bind
`←/→/h/l` to expand/collapse — use `space` to toggle the cursor row
and `E`/`C` to expand/collapse all. Drilling into a child is two
keystrokes (`space` then `↓`/`j`), which keeps the scroll convention
consistent across the library.

From [.agents/rules/25-reserve-arrows-hjkl-for-scroll-library-wide.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/25-reserve-arrows-hjkl-for-scroll-library-wide.md).
