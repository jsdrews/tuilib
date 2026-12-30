---
type: Documentation Page
title: Layout cheat sheet
description: 'A `geom.Rect` is `{X, Y, W, H, Gen}`: absolute terminal position, size, and the render generation it was stamped in.'
resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/layout-cheatsheet.md
tags:
- docs
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-layout-cheatsheet-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/layout-cheatsheet.md
  title: 'tuilib: .agents/layout-cheatsheet.md @ v0.49.0'
x-okfgen-repo-path: .agents/layout-cheatsheet.md
---

# Layout cheat sheet

```go
layout.VStack(                                   // stack children top-to-bottom
    layout.Fixed(1,  layout.Bar(&m.breadcrumb)), // 1 row, full width
    layout.Flex(1,   layout.HStack(              // middle takes the rest
        layout.Fixed(24, layout.Sized(&m.side)), // 24 cols
        layout.Flex(1,   layout.Sized(&m.body)), // whatever's left
    )),
    layout.Fixed(1,  layout.Bar(&m.statusbar)),
)
```

- `Fixed(n, node)` reserves exactly `n` cells on the main axis.
- `Flex(weight, node)` takes a share of what's left; sibling weights set
  the ratio.
- `Sized(&c)` adapts any `SetRect(geom.Rect) + View()` component.
- `Bar(&c)` is `Sized` under a name that says "this renders one row".
- `RenderFunc(func(r geom.Rect) string)` — escape hatch; render inline at
  `r.W` × `r.H`.
- `ZStack(base, overlay)` composites overlay over base. Both layers get
  the same rect; occluding the base is the host screen's job (rule 22).
- `Center(w, h, node)` renders `node` at a fixed size, centered in the
  parent's rect — the standard modal pattern (use inside a `ZStack`).
  The child's rect is offset to where it is actually drawn, so a
  centered modal hit-tests against its visible position.

A `geom.Rect` is `{X, Y, W, H, Gen}`: absolute terminal position, size,
and the render generation it was stamped in. The root of a render calls
`geom.NextGen()` once per frame and seeds its rect with `geom.New`;
children inherit. Use `Rect.Hit(x, y)` rather than `Contains` for click
routing — it also rejects a rect from an earlier frame, which is what
stops an undrawn component claiming a click.

## Manual layout reference (only when not using `pkg/app`)

If you genuinely can't use the app shell, here are the row costs. They are
for Outlined, a one-cell border; any other surface's edge is deeper, so read
`Insets()` from the pane rather than these numbers when a surface is set. Size
components with `SetRect(geom.Rect{W: w, H: h})`; a zero X/Y is fine when
you aren't hit-testing, and mouse support needs the app shell anyway
(it's what translates `tea.MouseMsg` into `mouse.Msg`).

| Component | Rows consumed |
|---|---|
| `breadcrumb.Model` | 1 |
| `statusbar.Model` | 1 |
| `filter.Model` | 3 (border + content + border) |
| `pane.Pane` | caller-controlled, min 3 (4 when `HScrollbar=true` — one inner row reserved for the bar) |
| `list.Model` (Filterable=false) | caller-controlled |
| `list.Model` (Filterable=true) | caller-controlled; the filter is 2 inner rows (row + rule) inside the same pane |
| `table.Model` (Filterable=false) | caller-controlled, all body (header consumes 1 inner row, leaving `VisibleRows()-1` data rows) |
| `table.Model` (Filterable=true) | caller-controlled, the filter is 2 inner rows inside the same pane (then the column header consumes 1) |
| `logview.Model` (Searchable=false) | caller-controlled, all body |
| `logview.Model` (Searchable=true) | caller-controlled, the filter is 2 inner rows (row + rule) inside the same pane |
| `textview.Model` (Searchable=false) | caller-controlled, all body |
| `textview.Model` (Searchable=true) | caller-controlled, the filter is 2 inner rows (row + rule) inside the same pane |
| `tree.Model` (Searchable=false) | caller-controlled, all body |
| `tree.Model` (Searchable=true) | caller-controlled, the filter is 2 inner rows (row + rule) inside the same pane |
| `inspector.Model` (Filterable=false) | caller-controlled, all body |
| `inspector.Model` (Filterable=true) | caller-controlled, the filter is 2 inner rows (row + rule) inside the same pane |

Typical body height:
- Plain body pane: `m.h - 2`
- Any filterable component: `m.h - 2` — the filter is inside the pane, so
  there is no sibling to subtract for.

Prefer `pkg/layout` — this table exists for edge cases, not as the default
path.
