---
type: Example Program
title: examples/appearance/form
description: 'Package form is the pkg/form showcase: a two-step sign-up wizard holding every field kind on one card.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/form
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-appearance-form
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/form
  title: tuilib examples/appearance/form @ v0.49.0
---

# examples/appearance/form

Package form is the pkg/form showcase: a two-step sign-up wizard holding every
field kind on one card.

    Account  Text with a format rule, Password with a length rule, both
             required and each with a note saying what it is for
    Profile  a Select that must be picked (it chooses on arrival), a
             MultiSelect that needs at least one, a TextArea, and a Confirm

Enter moves down and, on a step's last field, on to the next step; esc goes back
a step. Submitting replaces the form with what it submitted. A theme swap keeps
every answer, the step and the focus (rule 4).

It builds on [pkg/app](/packages/pkg-app.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/appearance/form` from the tuilib repo. Files: [form.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/appearance/form/form.go).
