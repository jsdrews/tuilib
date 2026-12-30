---
type: Library Rule
title: 'Rule 20: Send transient feedback through `app.Info` / `app.Error` / `app.ClearStatus`'
description: Send transient feedback through `app.Info` / `app.Error` / `app.ClearStatus`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-20-send-transient-feedback-through-app-info-app-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/20-send-transient-feedback-through-app-info-app.md
  title: 'tuilib: .agents/rules/20-send-transient-feedback-through-app-info-app.md @ v0.49.0'
---

# Rule 20: Send transient feedback through `app.Info` / `app.Error` / `app.ClearStatus`

Screens don't touch the statusbar directly — they
return one of these `tea.Cmd`s from `Update` and the shell paints the
bar's center slot. Use `Info` for successful operations ("Run
completed", "Deployment triggered"), `Error` for surfaced failures
("Error: API request failed"), `ClearStatus` to wipe a stale message
on a non-key event. Messages auto-clear on the next `tea.KeyMsg`, so
don't try to manage their lifetime — set the message in response to
the action that produced it and let the next keypress retire it. The
auto-clear runs *before* the screen handles the key, so a screen can
set a fresh message in response to the same key without it being
immediately wiped. Don't read or mutate `m.sb` directly from outside
`pkg/app`; the shell rebuilds the statusbar on every update and only
preserves message state through `Message()` round-trips.

From [.agents/rules/20-send-transient-feedback-through-app-info-app.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/20-send-transient-feedback-through-app-info-app.md).
