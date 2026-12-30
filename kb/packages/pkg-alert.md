---
type: Go Package
title: pkg/alert
description: Package alert provides a modal acknowledgement dialog component.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/alert
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-alert-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/alert
  title: github.com/jsdrews/tuilib/pkg/alert source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/alert
---

# pkg/alert

Package `github.com/jsdrews/tuilib/pkg/alert`.

## Package documentation

Package alert provides a modal acknowledgement dialog component. It renders a
bordered titled pane with a message body and a single "OK" button, and resolves
to a DismissedMsg via tea.Cmd when the user commits.

Use it for "stop and read this" notifications — surfaced errors,
destructive-action results, anything the user must acknowledge before
continuing. For passive feedback (success notices, transient warnings) prefer
the lighter app.Info / app.Error statusbar messages.

The component is meant to be hosted in the standard modal pattern — identical to
pkg/confirm. Fixed-size shape:

    if s.alertUp {
        return layout.ZStack(
            baseLayout,
            layout.Center(48, 7, layout.Sized(&s.alert)),
        )
    }
    return baseLayout

Autosize shape (set Options.Autosize = true) — the modal measures its message
and centers itself inside whatever bounds it gets, so the caller drops the outer
Center wrapper:

    if s.alertUp {
        return layout.ZStack(baseLayout, layout.Sized(&s.alert))
    }
    return baseLayout

Reach for autosize whenever the message body is dynamic (subprocess stderr,
wrapped API errors) — the fixed size clips those. The modal caps at 80% terminal
width (40-col floor) × 60% terminal height, word-wraps against the effective
width, and scrolls the message region internally when content overflows;
the OK button stays pinned to the last inner row throughout.

While the modal is up, the parent screen returns true from IsCapturingKeys()
so the app shell suppresses its global keys (q, t, esc-pop) and the modal
owns input. The parent forwards every tea.Msg to the alert and matches
alert.DismissedMsg in its own Update to dismiss the modal and act.

Keys (always active when the modal is rendered):

    enter / space / esc / o / O   dismiss

Extra keys in autosize mode when content overflows the viewport (rule 23 —
arrows + hjkl are reserved for scroll library-wide):

    ↑ / k                          scroll up one line
    ↓ / j                          scroll down one line
    g / G                          jump to top / bottom
    ctrl+u / ctrl+d                half-page up / down
    pgup / pgdown                  page up / down

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Alert](/docs/components/alert.md)
- Library Rule: [Rule 23: For "stop and acknowledge" modals, use `pkg/alert`](/rules/rule-23-for-stop-and-acknowledge-modals-use-pkg.md)
- Anti-pattern: [Don't roll your own alert modal](/anti-patterns/don-t-roll-your-own-alert-modal.md)

## Exported API

```go
type DismissedMsg struct{}
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
```

Source: [pkg/alert](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/alert) at v0.49.0.
