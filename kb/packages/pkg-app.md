---
type: Go Package
title: pkg/app
description: 'Package app is the standard TUI shell: a breadcrumb header, a flex body that renders the active screen''s layout, and a statusbar footer.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/app
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-app-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/app
  title: github.com/jsdrews/tuilib/pkg/app source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/app
---

# pkg/app

Package `github.com/jsdrews/tuilib/pkg/app`.

## Package documentation

Package app is the standard TUI shell: a breadcrumb header, a flex body that
renders the active screen's layout, and a statusbar footer. It owns the nav
stack, cycles themes, and routes global keys (quit, theme swap) around any
screen-owned input focus.

Callers provide a root screen and a theme list; the app handles the rest.
Screens implement pkg/screen.Screen and return their own layout trees, so each
screen can have a different body composition without any shell changes.

## Dependencies

It imports [pkg/action](/packages/pkg-action.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/breadcrumb](/packages/pkg-breadcrumb.md), [pkg/config](/packages/pkg-config.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/output](/packages/pkg-output.md), [pkg/palette](/packages/pkg-palette.md), [pkg/runner](/packages/pkg-runner.md), [pkg/screen](/packages/pkg-screen.md), [pkg/source](/packages/pkg-source.md), [pkg/statusbar](/packages/pkg-statusbar.md), [pkg/surface](/packages/pkg-surface.md), [pkg/theme](/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Used by the examples [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/look](/examples/appearance-look.md), [examples/launcher](/examples/launcher.md), [examples/liveops](/examples/liveops.md), [examples/processes](/examples/processes.md), [examples/quickstart](/examples/quickstart.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Library Rule: [Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`](/rules/rule-1-default-to-pkg-app-pkg-screen-pkg.md)
- Library Rule: [Rule 20: Send transient feedback through `app.Info` / `app.Error` / `app.ClearStatus`](/rules/rule-20-send-transient-feedback-through-app-info-app.md)
- Anti-pattern: [Don't handle `q`, `t`, or esc-pop inside a screen](/anti-patterns/don-t-handle-q-t-or-esc.md)
- Anti-pattern: [Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`](/anti-patterns/don-t-wire-breadcrumb-statusbar-by-hand.md)

## Exported API

```go
func ClearStatus() tea.Cmd
func Error(s string) tea.Cmd
func ErrorDetail(summary, body string) tea.Cmd
func ErrorOf(err error) tea.Cmd
func Info(s string) tea.Cmd
func InfoDetail(summary, body string) tea.Cmd
func SetPalette(name string) tea.Cmd
func SetSurface(name string) tea.Cmd
type Model struct{ ... }
    func New(opts Options) Model
type MouseMode int
    const MouseOff MouseMode = iota ...
type Options struct{ ... }
type OutputClosed = output.Closed
type SetPaletteMsg struct{ ... }
type SetSurfaceMsg struct{ ... }
type StatusClearMsg struct{}
type StatusErrorMsg struct{ ... }
type StatusInfoMsg struct{ ... }
```

Source: [pkg/app](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/app) at v0.50.0.
