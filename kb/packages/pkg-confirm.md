---
type: Go Package
title: pkg/confirm
description: Package confirm provides a modal yes/no dialog component.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/confirm
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-confirm-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/confirm
  title: github.com/jsdrews/tuilib/pkg/confirm source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/confirm
---

# pkg/confirm

Package `github.com/jsdrews/tuilib/pkg/confirm`.

## Package documentation

Package confirm provides a modal yes/no dialog component. It renders a bordered
titled pane with a message body and two side-by-side buttons, and resolves to a
ConfirmedMsg or CancelledMsg via tea.Cmd when the user commits a choice.

The component is meant to be hosted in the standard modal pattern:

    if s.confirmUp {
        return layout.ZStack(
            baseLayout,
            layout.Center(48, 7, layout.Sized(&s.confirm)),
        )
    }
    return baseLayout

While the modal is up, the parent screen returns true from IsCapturingKeys()
so the app shell suppresses its global keys (q, t, esc-pop) and the modal
owns input. The parent also forwards every tea.Msg to the confirm and matches
confirm.ConfirmedMsg / confirm.CancelledMsg in its own Update to dismiss the
modal and act on the result.

Keys (always active when the modal is rendered):

    left / right / h / l   move selection
    tab / shift+tab        move selection
    y / Y                  commit Yes
    n / N                  commit No
    enter                  commit current selection
    esc                    commit No

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/output](/packages/pkg-output.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Confirm](/docs/components/confirm.md)
- Library Rule: [Rule 22: For yes/no modals, use `pkg/confirm`](/rules/rule-22-for-yes-no-modals-use-pkg-confirm.md)
- Library Rule: [Rule 23: For "stop and acknowledge" modals, use `pkg/alert`](/rules/rule-23-for-stop-and-acknowledge-modals-use-pkg.md)
- Anti-pattern: [Don't roll your own confirm modal](/anti-patterns/don-t-roll-your-own-confirm-modal.md)

## Exported API

```go
type CancelledMsg struct{}
type ConfirmedMsg struct{}
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
```

Source: [pkg/confirm](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/confirm) at v0.50.0.
