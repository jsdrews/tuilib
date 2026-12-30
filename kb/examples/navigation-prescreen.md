---
type: Example Program
title: examples/navigation/prescreen
description: Package prescreen demonstrates pushing a screen in front of another one on first activation, and taking a result back when it pops — the shape behind "log in before you can use this", "pick a workspace first", or "re-authenticate, that token expired".
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/prescreen
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-navigation-prescreen
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/prescreen
  title: tuilib examples/navigation/prescreen @ v0.50.0
---

# examples/navigation/prescreen

Package prescreen demonstrates pushing a screen *in front of* another one on
first activation, and taking a result back when it pops — the shape behind "log
in before you can use this", "pick a workspace first", or "re-authenticate,
that token expired".

The login is a pkg/form given the whole body, which is the shape of an intro
screen: the form centres its card, draws a pkg/banner above it, and puts the
keys that work under it. The flow is the rest of the example: a root screen
that pushes a child from OnEnter, receives the child's result when it pops,
and can re-push the same child later without the child ever living permanently
on the stack. See the appearance Form tab for every field kind.

The form lives as a regular screen.Screen — it's only on the stack while
the user is interacting with it, and is gone afterward. The trigger lives
in the root screen's OnEnter: it fires on initial push (with nil), on every
return-from-child, and is the natural hook for "if I'm not authenticated yet,
push the login screen now."

State machine, driven from the root screen's OnEnter:
  - First entry, no creds: push the login form.
  - Login pops with creds: record them and rebuild the body.
  - Login pops with nil (cancelled before authenticating): bubble the pop up so
    the user returns to whatever screen pushed this one.

The same Push call can be re-issued at any point — e.g. on a "logout" keystroke
or when a request returns 401 — to bring the form back without permanent stack
residency.

It builds on [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/navigation/prescreen` from the tuilib repo. Files: [prescreen.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/navigation/prescreen/prescreen.go).
