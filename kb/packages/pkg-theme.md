---
type: Go Package
title: pkg/theme
description: Package theme collapses every color used by more than one tuilib component into a single struct.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/theme
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-theme-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/theme
  title: github.com/jsdrews/tuilib/pkg/theme source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/theme
---

# pkg/theme

Package `github.com/jsdrews/tuilib/pkg/theme`.

## Package documentation

Package theme collapses every color used by more than one tuilib component into
a single struct. Components still accept raw lipgloss values — theme just makes
the common case (one palette, many components) a one-liner.

Usage:

    th := theme.New(palette.Dark())
    bc := breadcrumb.New(th.Breadcrumb())                     // header
    h  := help.New(th.Help())                                 // inline hints
    sb := statusbar.New(th.Statusbar(h.ShortView(), "v0.1.0")) // footer
    p  := pane.New(th.Pane())                                 // body

Theme fills in the chrome tokens — colors, and the surface's border shape and
slot brackets — so every component drawn from one palette agrees. Anything you
need to override for a single component (a custom width, a deliberately heavier
border on one pane) you set on the returned Options before passing it to that
component's New; a per-instance value always wins over the theme.

## Dependencies

It imports [pkg/action](/packages/pkg-action.md), [pkg/activity](/packages/pkg-activity.md), [pkg/alert](/packages/pkg-alert.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/banner](/packages/pkg-banner.md), [pkg/breadcrumb](/packages/pkg-breadcrumb.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/palette](/packages/pkg-palette.md), [pkg/pane](/packages/pkg-pane.md), [pkg/statusbar](/packages/pkg-statusbar.md), [pkg/surface](/packages/pkg-surface.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Third-party imports: [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/muesli/termenv`](/external/termenv.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/output](/packages/pkg-output.md), [pkg/screen](/packages/pkg-screen.md), [pkg/tab](/packages/pkg-tab.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/pane](/examples/appearance-pane.md), [examples/appearance/textview](/examples/appearance-textview.md), [examples/launcher](/examples/launcher.md), [examples/liveops](/examples/liveops.md), [examples/navigation](/examples/navigation.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/processes](/examples/processes.md), [examples/quickstart](/examples/quickstart.md), [examples/remotedata](/examples/remotedata.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Exported API

```go
type Theme struct{ ... }
    func Compose(p palette.Palette, s surface.Surface, caps surface.Caps) Theme
    func New(p palette.Palette) Theme
```

Source: [pkg/theme](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/theme) at v0.50.0.
