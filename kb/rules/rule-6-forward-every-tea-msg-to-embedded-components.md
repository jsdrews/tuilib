---
type: Library Rule
title: 'Rule 6: Forward every `tea.Msg` to embedded components'
description: Forward every `tea.Msg` to embedded components
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-06-forward-every-tea-msg-to-embedded-components-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/06-forward-every-tea-msg-to-embedded-components.md
  title: 'tuilib: .agents/rules/06-forward-every-tea-msg-to-embedded-components.md @ v0.49.0'
---

# Rule 6: Forward every `tea.Msg` to embedded components

Don't conditionally
skip forwarding — each component decides what to act on. Even if you
intercepted a key for your own shortcut, still forward it so focus +
viewport behavior stays correct.

The screen stack routes the same way, for the same reason `pkg/tab` does
(rule 21): `tea.KeyMsg` and `mouse.Msg` reach the **top screen only**, and
everything else fans out to **every screen on the stack**. A covered screen
must not act on input meant for what covers it — but it must keep receiving
timers, because a self-chained `tea.Tick` survives only while the ticks it
asked for come back. Delivered top-only, a spinner froze and a `pkg/poll`
stopped polling the moment the user glanced at the output console, and
neither resumed on the way back: the chain was gone and nothing re-armed it.
So a covered screen keeps working, which is also why the data is current
when you return rather than as stale as the moment you left.

Two deliberate exceptions, both about *user input aimed at what's on
screen*. A screen with a focus.Group sends `tea.KeyMsg` to the
focused component only — otherwise typing in an input would also
drive a list's cursor — but sends `mouse.Msg` to **every** component,
since each tests the position against its own rect and only the one
it landed in acts. `pkg/tab` inverts the second half: mouse goes to
the *active body only*, because hidden bodies aren't on screen
(rule 21).

From [.agents/rules/06-forward-every-tea-msg-to-embedded-components.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/06-forward-every-tea-msg-to-embedded-components.md).
