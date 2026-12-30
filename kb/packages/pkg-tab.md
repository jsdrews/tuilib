---
type: Go Package
title: pkg/tab
description: Package tab provides a tabbed container that hosts multiple screen.Screen bodies inside one parent screen.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tab
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-tab-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tab
  title: github.com/jsdrews/tuilib/pkg/tab source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/tab
---

# pkg/tab

Package `github.com/jsdrews/tuilib/pkg/tab`.

## Package documentation

Package tab provides a tabbed container that hosts multiple screen.Screen
bodies inside one parent screen. Each tab keeps its own state across switches;
the active tab's body fills the area below a single-row strip.

A tab pane is not a navigation level — it lives entirely inside one screen
and never touches the screen.Stack. The host screen forwards a small set of
callbacks to tab.Model:

    host.Update(msg)         → tabs.Update(msg)
    host.OnEnter(result)     → tabs.OnEnterActive(result)
    host.IsCapturingKeys()   → tabs.IsCapturingKeys()
    host.SetTheme(t)         → tabs.SetTheme(t)        (fans to every body)
    host.Help()              → host bindings + tabs.Help()
    host.Layout()            → layout.Sized(&s.tabs)

If a tab body returns a screen.Push command from its Update, the cmd bubbles up
through the host into the app stack, the new screen lands on top, and the host
(with the tab pane intact) is preserved underneath. When that child later pops
with a result, app.Stack delivers it to the host's OnEnter, which forwards via
OnEnterActive so the body that initiated the push is the one that receives the
result.

Tab bodies are full screen.Screen implementations, so anything you'd build as
a top-level screen drops in unchanged. Only Title() and (usually) Init() are
unused — Label is taken from the Tab struct, and most bodies do their activation
work in OnEnter.

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/remotedata](/examples/remotedata.md).

## Guidance

- Component guide: [Tabs](/docs/components/tabs.md)
- Library Rule: [Rule 6: Forward every `tea.Msg` to embedded components](/rules/rule-6-forward-every-tea-msg-to-embedded-components.md)
- Library Rule: [Rule 10: Components expose `Help() []key.Binding`](/rules/rule-10-components-expose-help-key-binding.md)
- Library Rule: [Rule 21: For tabbed sub-screens, use `pkg/tab`](/rules/rule-21-for-tabbed-sub-screens-use-pkg-tab.md)
- Library Rule: [Rule 34: Choose the component by the data's shape](/rules/rule-34-choose-the-component-by-the-data-s.md)

## Exported API

```go
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type StripPos int
    const StripTop StripPos = iota ...
type Tab struct{ ... }
```

Source: [pkg/tab](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tab) at v0.50.0.
