---
type: Go Package
title: pkg/layout
description: Package layout is a tiny declarative engine for composing Bubble Tea view strings.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/layout
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-layout-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/layout
  title: github.com/jsdrews/tuilib/pkg/layout source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/layout
---

# pkg/layout

Package `github.com/jsdrews/tuilib/pkg/layout`.

## Package documentation

Package layout is a tiny declarative engine for composing Bubble Tea view
strings. Every layout is a tree of Node; each Node knows how to render itself
into a given geom.Rect. VStack and HStack split their allotment among Fixed- and
Flex-sized children; ZStack overlays children.

The point is to remove hand-written "m.h-2" math from callers. You describe what
goes where and let the stack engine divide the pixels.

Typical use:

    root := layout.VStack(
        layout.Fixed(1, layout.RenderFunc(func(r geom.Rect) string { ... })),
        layout.Flex(1, body),
        layout.Fixed(1, layout.RenderFunc(func(r geom.Rect) string { ... })),
    )
    return root.Render(geom.New(0, 0, termW, termH))

### Rects, not sizes

A Node receives a geom.Rect rather than a bare (width, height): it learns where
it sits in absolute terminal coordinates, not merely how big it is. Components
store the rect they were handed and use it to answer mouse events without any
marker injection into the rendered string — see pkg/geom.

The root of a render calls geom.NextGen once per frame and seeds its rect with
geom.New; every child inherits that generation as the rect propagates down.
A nested root (pkg/tab rendering its active body's layout) must not call NextGen
— it renders inside an existing frame and passes the generation from the rect it
was given.

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md). Third-party imports: [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/output](/packages/pkg-output.md), [pkg/screen](/packages/pkg-screen.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/pane](/examples/appearance-pane.md), [examples/appearance/textview](/examples/appearance-textview.md), [examples/launcher](/examples/launcher.md), [examples/liveops](/examples/liveops.md), [examples/navigation](/examples/navigation.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/processes](/examples/processes.md), [examples/quickstart](/examples/quickstart.md), [examples/remotedata](/examples/remotedata.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Library Rule: [Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`](/rules/rule-1-default-to-pkg-app-pkg-screen-pkg.md)
- Library Rule: [Rule 28: Mouse support comes from rects, not from markers](/rules/rule-28-mouse-support-comes-from-rects-not-from.md)

## Exported API

```go
type Item struct{ ... }
    func Fixed(size int, node Node) Item
    func Flex(weight int, node Node) Item
type Node interface{ ... }
    func Bar(s Sizer) Node
    func Center(naturalW, naturalH int, child Node) Node
    func HStack(items ...Item) Node
    func Sized(s Sizer) Node
    func VStack(items ...Item) Node
    func ZStack(base, overlay Node) Node
type RenderFunc func(r geom.Rect) string
type Sizer interface{ ... }
```

Source: [pkg/layout](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/layout) at v0.49.0.
