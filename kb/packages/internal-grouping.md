---
type: Go Package
title: internal/grouping
description: 'Package grouping lays items out under group headers for the two menus that draw them, pkg/menu and pkg/action''s Menu, so both follow one set of rules: - headers appear only when the items name two or more groups; - groups appear in the order first seen, header text as written; - items without a gro…'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/grouping
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-grouping-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/grouping
  title: github.com/jsdrews/tuilib/internal/grouping source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/grouping
---

# internal/grouping

Package `github.com/jsdrews/tuilib/internal/grouping`.

## Package documentation

Package grouping lays items out under group headers for the two menus that draw
them, pkg/menu and pkg/action's Menu, so both follow one set of rules:

  - headers appear only when the items name two or more groups;
  - groups appear in the order first seen, header text as written;
  - items without a group go last, under Other, merged with any group the caller
    named Other;
  - within a group, items keep the order they were given in;
  - the cursor, clicks and jumps land on items, never on headers.

A Layout is display order only. It holds indices into the caller's items,
so each menu keeps its own item type and its cursor stays an item index.

## Dependencies

It imports [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/action](/packages/pkg-action.md), [pkg/menu](/packages/pkg-menu.md).

## Guidance

- Library Rule: [Rule 36: For a set of places to go, use `pkg/menu`; file verbs with `Action.Group`](/rules/rule-36-for-a-set-of-places-to-go.md)

## Exported API

```go
const Other = "other"
func Grouped(groups []string) bool
func Joins(s surface.Surface) bool
func Name(group string) string
func Width(group string) int
type Layout struct{ ... }
    func New(groups []string, keep func(int) bool) Layout
type Row struct{ ... }
type Styles struct{ ... }
```

Source: [internal/grouping](https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/grouping) at v0.50.0.
