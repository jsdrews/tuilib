---
type: Example Program
title: examples/processes
description: 'Package processes is the subprocess showcase: running commands, streaming their output, handing the terminal over, and the app-wide console that keeps everything said — on one screen, so a change that breaks an older feature shows up where you can see it.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/processes
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-processes
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/processes
  title: tuilib examples/processes @ v0.49.0
---

# examples/processes

Package processes is the subprocess showcase: running commands, streaming
their output, handing the terminal over, and the app-wide console that keeps
everything said — on one screen, so a change that breaks an older feature shows
up where you can see it.

    ┌ commands ───────────┐┌ output ─────────────────────────────────┐
    │ grouped menu:       ││ a searchable, capped logview: what a     │
    │ capture / terminal  ││ capture streams, and the synthetic tail  │
    │ / console           ││                                          │
    ├ about ──────────────┤│                                          │
    │ the highlighted one ││                                          │
    └─────────────────────┘└──────────────────────────────────────────┘

What it exercises:

  - runner.Capture (rule 15): the TUI stays live while a command streams.
    Under the shell there is no plumbing: the screen matches the three messages
    a capture emits — CaptureStarted, one CapturedLine per line, Captured —
    and the shell chains the reads. The same stream feeds the console (o) at
    the same time, with the exit status. Kill is on the action menu (a) while a
    capture runs.
  - runner.Run and RunWithNotice (rule 11): the terminal handed to an editor,
    a pager or a full-screen TUI, the result shown on return.
  - The console (rule 14): app.Info / Error, ErrorDetail's body and ErrorOf's %w
    chain, all kept after the statusbar wipes them.
  - A logview following a stream (rules 13, 18): search, n / N, G to follow,
    a cap on what is kept.
  - OnEnter's OutputClosed guard: closing the console pops back here, and the
    activation count in the about pane must not move when it does.
  - pkg/menu inside a focus.Group: tab cycles panes, [ / ] jump the menu's
    groups, enter or a double click runs the highlighted command.

It builds on [pkg/action](/packages/pkg-action.md), [pkg/app](/packages/pkg-app.md), [pkg/focus](/packages/pkg-focus.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/runner](/packages/pkg-runner.md), [pkg/screen](/packages/pkg-screen.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/processes` from the tuilib repo. Files: [commands.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/processes/commands.go), [processes.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/processes/processes.go).
