---
type: Go Package
title: pkg/glyph
description: Package glyph collects the single-character marks tuilib components draw — row cursors, expand arrows, scrollbar thumbs, rules, sort indicators — into one vocabulary so a theme can set them once and every component agrees.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/glyph
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-glyph-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/glyph
  title: github.com/jsdrews/tuilib/pkg/glyph source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/glyph
---

# pkg/glyph

Package `github.com/jsdrews/tuilib/pkg/glyph`.

## Package documentation

Package glyph collects the single-character marks tuilib components draw — row
cursors, expand arrows, scrollbar thumbs, rules, sort indicators — into one
vocabulary so a theme can set them once and every component agrees.

It exists for the same reason pkg/geom and pkg/query do: more than one component
needs the identical values, and none of them should import another to get them.
It imports nothing from tuilib.

Glyphs are raw text, never pre-styled. Color is the caller's business —
pkg/table wraps its separators via pkg/ansi so a selected row's background
survives, while a list styles its cursor with lipgloss. Putting an escape in a
Set here would take that choice away from the component drawing it.

The zero Set means "use the defaults". Fill it through Resolve rather than
reading fields off a Set you did not build, so a caller that set two fields does
not get empty strings for the rest.

## Dependencies

Imported by [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/pane](/packages/pkg-pane.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md).

## Exported API

```go
type Set struct{ ... }
    func Default() Set
```

Source: [pkg/glyph](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/glyph) at v0.50.0.
