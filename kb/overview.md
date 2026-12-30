---
type: Project
title: tuilib
description: A Go library for building terminal UIs over remote systems — themed components, a screen stack, and an app shell that owns the chrome around them — built on Bubble Tea.
resource: https://github.com/jsdrews/tuilib
tags:
- tuilib
- overview
- architecture
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-29T21:28:50Z'
sources:
- id: tuilib-docs-architecture-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/docs/architecture.md
  title: 'tuilib: docs/architecture.md @ v0.49.0'
---

# tuilib

tuilib is built on [Bubble Tea](/external/bubbletea.md): every component is a synchronous
Bubble Tea-style model, and the [app shell](/packages/pkg-app.md) is the
`tea.Model` handed to `tea.NewProgram`. It styles with [Lip Gloss](/external/lipgloss.md)
and reuses a few [Bubbles](/external/bubbles.md) pieces (key bindings, text input,
spinner, viewport).

The layers are in [architecture](/docs/architecture.md). The vocabulary is in the
[glossary](/glossary/index.md), and the conventions every app should follow are the
[rules](/rules/index.md) and [anti-patterns](/anti-patterns/index.md).
Packages are listed under [packages](/packages/index.md); start with
[pkg/app](/packages/pkg-app.md), [pkg/screen](/packages/pkg-screen.md)
and [pkg/layout](/packages/pkg-layout.md)
([rule 1](/rules/rule-1-default-to-pkg-app-pkg-screen-pkg.md)). The guides start
at the [docs home](/docs/home.md) and the [quickstart](/docs/quickstart.md);
the [changelog](/docs/changelog.md) records every consumer-visible change
([rule 37](/rules/rule-37-record-every-change-a-consumer-can-observe.md)).

Rules 30 and 31 have no page: they are reserved by the
[actions design doc](/docs/actions.md) for `pkg/action` and the reserved-key table
([rule 32](/rules/rule-32-for-multi-select-set-options-markable-and.md)).

## How messages flow

_Excerpt from [docs/architecture.md](/docs/architecture.md) § How messages flow @ v0.49.0._[^tuilib-docs-architecture-md]

Bubble Tea delivers every message to `app.Model.Update`. From there:

1. **Shell-level messages** are handled and consumed: window resize, theme
   swap, statusbar requests (`app.Info`, `app.Error`), stack operations,
   console and action-menu traffic.
2. **Global keys** are checked next, unless the active screen reports
   `IsCapturingKeys()`. A focused text field gets `q` as a letter, not as
   quit.
3. **Everything else goes to the stack**, which routes by kind:
    - `tea.KeyMsg` and `mouse.Msg` go to the **top screen only**. A covered
      screen must not act on input meant for what covers it.
    - All other messages (timers, fetch results, spinner ticks) **fan out to
      every screen on the stack**, so a polling screen keeps polling while a
      child is pushed over it and its data is current when you return.
4. **Inside a screen**, forward every message to every component. Each
   component decides what to act on. The exceptions are about user input
   aimed at what's on screen:
    - with a `focus.Group`, keys go to the **focused** component only, while
      mouse events go to **all** components (each tests its own rect);
    - `pkg/tab` sends keys and mouse to the **active** tab body only; other
      messages fan out to every body.

## Package map

_Excerpt from [docs/architecture.md](/docs/architecture.md) § Package map @ v0.49.0._[^tuilib-docs-architecture-md]

| Layer | Packages |
|---|---|
| Shell and navigation | `app`, `screen`, `tab` |
| Layout and geometry | `layout`, `geom` |
| Look | `theme`, `palette`, `surface`, `glyph`, `ansi`, `config` |
| Input | `focus`, `mouse`, `help`, `action` |
| Containers and text | `pane`, `textview`, `logview` |
| Data views | `list`, `table`, `tree`, `inspector`, `eventlog`, `metrics` |
| Inputs and modals | `filter`, `input`, `toggle`, `form`, `confirm`, `alert` |
| Bars | `breadcrumb`, `statusbar` |
| Data plumbing | `poll`, `source`, `remote`, `query`, `activity`, `resume` |
| Processes and logs | `runner`, `output` |

Leaf packages (`geom`, `query`, `glyph`, `activity`, `runner`) import
nothing else from tuilib, so any package can depend on them without a cycle.

[^tuilib-docs-architecture-md]: tuilib: docs/architecture.md @ v0.49.0
