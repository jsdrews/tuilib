---
type: Go Package
title: pkg/textview
description: Package textview is a read-only viewer for static text content, wrapped in a pane.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/textview
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-textview-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/textview
  title: github.com/jsdrews/tuilib/pkg/textview source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/textview
---

# pkg/textview

Package `github.com/jsdrews/tuilib/pkg/textview`.

## Package documentation

Package textview is a read-only viewer for static text content, wrapped in a
pane. Reach for it when the payload is a rendered document — a README, a diff,
a kubectl describe, a PR body — where logview's streaming shape (append / follow
/ filter mode / MaxLines trim) is noise. textview drops all of that and keeps
the machinery that read- static-text actually needs: scroll, search, wrap.

The body is a pkg/pane.Pane (so ↑↓/j/k/PgUp/PgDn scrolling work out of the box),
plus an optional pkg/filter.Model for the "/-to-search" overlay. Content is
replaced wholesale via SetContent; there is no Append or Clear — see pkg/logview
for the streaming case.

Behavior:
  - SetContent replaces the buffer and resets scroll to the top.
  - Wrap is on via theme.TextView(): long lines wrap to the pane's inner width
    (ANSI-aware via x/ansi.Wrap). Toggle at runtime with `w`. Wrap-off mode
    falls back to pane's own truncation + horizontal scroll (rule 16).
  - "/" focuses an embedded filter input; typing highlights case- insensitive
    substring matches inline; enter blurs (keeps the query active for n/N);
    esc clears.
  - n / N step to the next / previous match.
  - g / G jump to top / bottom (rule 23: no `gg` — single g means top
    library-wide).
  - ctrl+u / ctrl+d half-page; pgup / pgdown full-page.
  - No filter mode. No follow. No MaxLines. If you want streaming + filter drop
    + tail-mode, use pkg/logview.

## Dependencies

It imports [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/textview](/examples/appearance-textview.md), [examples/launcher](/examples/launcher.md), [examples/navigation](/examples/navigation.md), [examples/processes](/examples/processes.md).

## Guidance

- Component guide: [TextView](/docs/components/textview.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Anti-pattern: [Don't use `pkg/logview` for static text](/anti-patterns/don-t-use-pkg-logview-for-static.md)

## Exported API

```go
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/textview](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/textview) at v0.50.0.
