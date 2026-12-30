---
type: Go Package
title: pkg/banner
description: Package banner draws a title in large block letters with a drop shadow, its faces swept by a colour gradient — the heading of an intro or sign-in screen.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/banner
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-banner-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/banner
  title: github.com/jsdrews/tuilib/pkg/banner source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/banner
---

# pkg/banner

Package `github.com/jsdrews/tuilib/pkg/banner`.

## Package documentation

Package banner draws a title in large block letters with a drop shadow, its
faces swept by a colour gradient — the heading of an intro or sign-in screen.

    opts := t.Banner()
    opts.Text = "deploy"
    b := banner.New(opts)

The letters are six rows tall and drawn from A–Z, 0–9, space and - . ! ? :.
Lower case is drawn as upper case, and anything else as a space, so a banner
never refuses its text.

The gradient moves on a timer, so a banner is a component like a spinner:
batch Init into the screen's Init and forward every message to Update. With
Options.Static, or fewer than two colours, it draws once and asks for no ticks.
Every tick carries the banner's identity and a serial number, and a banner
honours only the one it most recently issued, so two banners on a screen don't
advance each other and a tick delivered twice doesn't double the animation.

A banner has no pane: it is a heading drawn straight onto the screen.
It is as wide as its text needs; check Fits before placing one in a narrow rect,
and fall back to a plain title when it doesn't.

## Dependencies

It imports [internal/tick](/packages/internal-tick.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/lucasb-eyer/go-colorful`](/external/go-colorful.md), [`github.com/muesli/termenv`](/external/termenv.md). Imported by [pkg/form](/packages/pkg-form.md), [pkg/theme](/packages/pkg-theme.md).

## Guidance

- Component guide: [Banner](/docs/components/banner.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 38: A form is one card; let it size and place itself](/rules/rule-38-a-form-is-one-card-let-it.md)

## Exported API

```go
const DefaultPeriod = 4 * time.Second
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
```

Source: [pkg/banner](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/banner) at v0.50.0.
