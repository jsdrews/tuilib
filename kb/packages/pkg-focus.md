---
type: Go Package
title: pkg/focus
description: Package focus owns "which component currently has the keyboard" for a screen with more than one interactive component.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/focus
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-focus-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/focus
  title: github.com/jsdrews/tuilib/pkg/focus source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/focus
---

# pkg/focus

Package `github.com/jsdrews/tuilib/pkg/focus`.

## Package documentation

Package focus owns "which component currently has the keyboard" for a screen
with more than one interactive component.

Before this package, every multi-component screen hand-rolled the same thing:
an int index, a switch in Update for tab/shift-tab, and an applyFocus helper
that blurred everything and focused one. Group replaces that, and adds the piece
a hand-rolled index can't do — granting focus in response to a mouse click,
which arrives at the clicked component rather than at the screen that owns the
ordering.

A screen holds a Group alongside its components, forwards messages to it,
and reads Focused to decide where its own keys go:

    func newScreen(t theme.Theme) *screen {
        s := &screen{…}
        s.focus = focus.NewGroup(&s.query, &s.results, &s.caseTgl)
        return s
    }

    func (s *screen) Update(msg tea.Msg) (screen.Screen, tea.Cmd) {
        var cmd tea.Cmd
        s.focus, cmd = s.focus.Update(msg)
        …
    }

### Click-to-focus

A component that decides a click landed on it returns Request(itself) as a
tea.Cmd. The resulting RequestMsg travels up to whatever Group holds it;
the Group blurs everything else and focuses the target. The component never has
to know its siblings exist, and the Group never has to know how any component
decides it was clicked.

A RequestMsg naming something the Group doesn't hold is ignored, so nesting
Groups is safe: each takes only the requests it recognises.

## Dependencies

It imports [pkg/help](/packages/pkg-help.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [internal/remoteview](/packages/internal-remoteview.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md), [examples/liveops](/examples/liveops.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/processes](/examples/processes.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Library Rule: [Rule 27: Compose multi-component focus with `pkg/focus`, not an int](/rules/rule-27-compose-multi-component-focus-with-pkg-focus.md)

## Exported API

```go
func Request(target Focusable) tea.Cmd
func RequestSelf(tk Token) tea.Cmd
type Capturer interface{ ... }
type Focusable interface{ ... }
type Group struct{ ... }
    func NewGroup(items ...Focusable) Group
type Identified interface{ ... }
type Keys struct{ ... }
    func DefaultKeys() Keys
type Member interface{ ... }
type RequestMsg struct{ ... }
type Token *struct{ name string }
    func NewToken() Token
```

Source: [pkg/focus](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/focus) at v0.49.0.
