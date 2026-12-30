---
type: Go Package
title: pkg/geom
description: Package geom carries the geometry primitives shared by pkg/layout and the components it places.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/geom
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-geom-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/geom
  title: github.com/jsdrews/tuilib/pkg/geom source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/geom
---

# pkg/geom

Package `github.com/jsdrews/tuilib/pkg/geom`.

## Package documentation

Package geom carries the geometry primitives shared by pkg/layout and the
components it places. It is a leaf: nothing in tuilib is imported here, so both
the layout engine and the components it sizes can depend on it without pointing
at each other.

A Rect is what the layout engine hands a component during render — where it sits
in absolute terminal coordinates, not just how big it is. Components store the
rect they were last given and use it to answer "was this click mine?" without
any marker injection into the rendered string.

Typical use inside a component:

    func (m *Model) SetRect(r geom.Rect) { m.rect = r; … }

    func (m *Model) Update(msg tea.Msg) (Model, tea.Cmd) {
        if e, ok := msg.(tea.MouseMsg); ok && m.rect.Hit(e.X, e.Y) {
            …
        }
    }

### Generations

A component that wasn't drawn in the last frame still holds the rect it had
when it was last visible — a hidden tab body, a modal that's been dismissed.
Hit-testing against that stale rect would let an invisible component claim a
click.

Every rect therefore carries the render generation it was stamped with.
The root of a render calls NextGen once per frame and seeds its rect with it;
children inherit the value as it propagates down the tree. Hit reports false
unless the rect's generation is the current one, so anything not drawn last
frame silently declines every click.

The counter is package-level because bubbletea's View has a value receiver and
so cannot thread per-program state. Two concurrently-running programs in one
process would share it and invalidate each other's rects; that is not a shape
tuilib supports. Tests that build rects by hand get generation 0, which matches
the counter's initial value, so hit-testing works without rendering.

## Dependencies

Imported by [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/breadcrumb](/packages/pkg-breadcrumb.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/pane](/packages/pkg-pane.md), [pkg/statusbar](/packages/pkg-statusbar.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md).

## Exported API

```go
func Gen() uint64
func NextGen() uint64
type Rect struct{ ... }
    func AnchorIn(outer Rect, x, y, w, h int) Rect
    func CenterIn(outer Rect, w, h int) Rect
    func New(x, y, w, h int) Rect
```

Source: [pkg/geom](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/geom) at v0.49.0.
