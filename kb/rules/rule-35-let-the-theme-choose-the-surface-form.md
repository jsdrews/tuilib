---
type: Library Rule
title: 'Rule 35: Let the theme choose the surface form'
description: Let the theme choose the surface form
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-35-let-the-theme-choose-the-surface-form-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/35-let-the-theme-choose-the-surface-form.md
  title: 'tuilib: .agents/rules/35-let-the-theme-choose-the-surface-form.md @ v0.50.0'
---

# Rule 35: Let the theme choose the surface form

An app is drawn in a palette
(colours) with a surface (how edges and bodies are drawn: `Outlined`,
`Filled`, `Banded`, `Elevated`, `Accented`, or one the app defines). The
user picks each independently — `Options.Palettes` / `ThemeKey`,
`Options.Surfaces` / `SurfaceKey` — and the shell composes them with
`theme.Compose` and calls `SetTheme`, so a screen needs nothing new: rule
4 already rebuilds it.

Every pane-owning component takes `Options.Surface`, and the builders
set it to the right form: the surface itself for panes, lists, tables
and the other row components; its **field form** for input, filter and
toggle, which fits the three-row slots screens give them; its **overlay
form** for confirm, alert, the menus and a form's card — anything
drawn over a screen, or raised to be filled in — which is always filled so a modal covers what is
under it, and draws its edge on that fill, so no dark rim shows around it.
On a filled surface the builders also draw buttons — toggle sides, modal
choices, a form's submit — as chips (`Options.Chips`, `form.Styles.Chips`):
the `Button` tone, the chosen one in `Accent`, the same width as
`[ label ]` so nothing moves. Under a line border they stay bracketed
text. Don't set `Surface` yourself, except to
pin one component to another surface:

```go
opts := t.Logview()
opts.Surface = t.Resolve(surface.Outlined)
```

`Options.Surface` holds a resolved surface — paired with the palette's
colours and the terminal's capabilities, after its fallback chain — so
there is no way to hand a component roles it would have to guess at.

A surface is data, so a custom one is a struct literal: start from a
built-in, copy its `Rings` before changing one, and offer it in
`Options.Surfaces` beside the built-ins. Colours are roles, never
literals, so it works in every palette. `examples/appearance/look` defines
Ruled and Lipped this way.

Filled is the default: an app that names no `Options.Surfaces`, and
`theme.New(p)`, draw it. On a terminal that can't (too few colours, a
palette with no tones) it falls back silently; the console notes a
fallback only for a surface the app chose. Outlined still draws byte for
byte what tuilib drew before surfaces. `examples/launcher`'s goldens hold
both: `testdata/outlined` pinned to Outlined, `testdata/filled` built the
way an app that names no surface is (regenerate with `-run Filled
-update` only for an intended change, and say so). Tests whose coordinates assume a one-cell border pin
Outlined too (`theme.Compose(p, surface.Outlined, caps)`) rather than
leaning on the default. See `docs/surfaces.md`.

From [.agents/rules/35-let-the-theme-choose-the-surface-form.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/35-let-the-theme-choose-the-surface-form.md).
