---
type: Go Package
title: pkg/mouse
description: Package mouse carries the mouse event tuilib components actually handle, and the click-counting that turns raw presses into single and double clicks.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/mouse
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-mouse-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/mouse
  title: github.com/jsdrews/tuilib/pkg/mouse source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/mouse
---

# pkg/mouse

Package `github.com/jsdrews/tuilib/pkg/mouse`.

## Package documentation

Package mouse carries the mouse event tuilib components actually handle,
and the click-counting that turns raw presses into single and double clicks.

Components never see bubbletea's tea.MouseMsg. The app shell translates it into
a mouse.Msg first, adding the one thing a component can't work out on its own:
whether this press is the second of a double click. Detection needs a timestamp,
a previous position, and a configurable threshold, and keeping all three in the
shell means no component holds mouse state and no component needs a threshold
plumbed into its Options.

A component handles mouse input by matching mouse.Msg and testing the rect it
was last given:

    case mouse.Msg:
        if !m.rect.Hit(msg.X, msg.Y) {
            return m, nil          // not ours — let a sibling claim it
        }
        if msg.IsDoubleClick() {
            return m, m.activate()
        }
        if msg.IsPress() {
            return m, focus.Request(m)
        }

Rect.Hit already rejects events aimed at a component that wasn't drawn in the
current frame, so a hidden pane declines everything without needing to know it's
hidden.

## Dependencies

Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md), [examples/launcher](/examples/launcher.md).

## Exported API

```go
const DefaultDoubleClickInterval = 500 * time.Millisecond
type Msg struct{ ... }
type Tracker struct{ ... }
    func NewTracker(interval time.Duration) Tracker
```

Source: [pkg/mouse](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/mouse) at v0.50.0.
