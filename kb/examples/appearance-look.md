---
type: Example Program
title: examples/appearance/look
description: 'Package look is the live look picker: moving a cursor redraws the whole app in that palette (app.SetPalette) or that surface (app.SetSurface) — line border, filled card, header band, drop shadow — and the glyph picker swaps the marks this screen draws with.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/look
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-appearance-look
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/look
  title: tuilib examples/appearance/look @ v0.49.0
---

# examples/appearance/look

Package look is the live look picker: moving a cursor redraws the whole app in
that palette (app.SetPalette) or that surface (app.SetSurface) — line border,
filled card, header band, drop shadow — and the glyph picker swaps the marks
this screen draws with. Enter on a palette opens every one of its fields with a
swatch. The two axes are independent (rule 35): any palette in any surface.

The preview shows what each component is handed. The list gets the surface
itself; the input and the toggle get its field form, which fits a three-row
slot; the modal — opened by the toggle — gets its overlay form, which reads as
raised above the pane it covers. The "pinned" pane ignores the app's choice —
a per-component override, t.Resolve(surface.Outlined) — so there is always an
Outlined pane to compare against.

Two of the surfaces on offer are not built in. Ruled and Lipped are defined
below as struct literals, and the launcher offers them in its Options.Surfaces
beside the built-ins: a custom surface goes through exactly the path a built-in
does. See docs/surfaces.md.

It builds on [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/focus](/packages/pkg-focus.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/palette](/packages/pkg-palette.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/surface](/packages/pkg-surface.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md).

Run it with `go run ./examples/appearance/look` from the tuilib repo. Files: [look.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/appearance/look/look.go), [palettes.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/appearance/look/palettes.go).
