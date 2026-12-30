---
type: Go Package
title: pkg/breadcrumb
description: Package breadcrumb renders a single-line breadcrumb trail like "Root › Modules › dev" for use as a TUI header bar.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/breadcrumb
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-breadcrumb-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/breadcrumb
  title: github.com/jsdrews/tuilib/pkg/breadcrumb source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/breadcrumb
---

# pkg/breadcrumb

Package `github.com/jsdrews/tuilib/pkg/breadcrumb`.

## Package documentation

Package breadcrumb renders a single-line breadcrumb trail like "Root › Modules ›
dev" for use as a TUI header bar. It is a pure view component — feed it []string
and it returns a styled line.

The convention is: all crumbs except the last are "past" (drawn with the crumb
style); the last is "current" (drawn with the current style, usually bold).
When the rendered line exceeds width, leftmost crumbs are replaced with an
ellipsis so the current crumb is always visible.

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/theme](/packages/pkg-theme.md).

## Guidance

- Component guide: [Breadcrumb and statusbar](/docs/components/bars.md)

## Exported API

```go
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
```

Source: [pkg/breadcrumb](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/breadcrumb) at v0.49.0.
