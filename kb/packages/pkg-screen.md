---
type: Go Package
title: pkg/screen
description: Package screen defines a richer navigation model for pkg/app.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/screen
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-screen-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/screen
  title: github.com/jsdrews/tuilib/pkg/screen source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/screen
---

# pkg/screen

Package `github.com/jsdrews/tuilib/pkg/screen`.

## Package documentation

Package screen defines a richer navigation model for pkg/app. A Screen owns its
own layout tree, lifecycle, help bindings, and (optionally) a focus signal so
the surrounding app shell can route global keys correctly.

The Stack manages push/pop with result passing: a child can Pop with a value,
and the parent's OnEnter receives it. This makes drilldown flows ("pick
something, come back with the pick") trivially composable.

## Dependencies

It imports [pkg/layout](/packages/pkg-layout.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/theme](/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/output](/packages/pkg-output.md), [pkg/tab](/packages/pkg-tab.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/pane](/examples/appearance-pane.md), [examples/appearance/textview](/examples/appearance-textview.md), [examples/launcher](/examples/launcher.md), [examples/liveops](/examples/liveops.md), [examples/navigation](/examples/navigation.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/processes](/examples/processes.md), [examples/quickstart](/examples/quickstart.md), [examples/remotedata](/examples/remotedata.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Library Rule: [Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`](/rules/rule-1-default-to-pkg-app-pkg-screen-pkg.md)

## Exported API

```go
func Pop(result any) tea.Cmd
func PopTo(depth int, result any) tea.Cmd
func Push(s Screen) tea.Cmd
func Replace(s Screen) tea.Cmd
type PopMsg struct{ ... }
type PopToMsg struct{ ... }
type PushMsg struct{ ... }
type ReplaceMsg struct{ ... }
type Screen interface{ ... }
type Stack struct{ ... }
    func NewStack(root Screen) Stack
```

Source: [pkg/screen](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/screen) at v0.49.0.
