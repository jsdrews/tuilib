---
type: Library Rule
title: 'Rule 38: A form is one card; let it size and place itself'
description: A form is one card; let it size and place itself
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-38-a-form-is-one-card-let-it-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/38-a-form-is-one-card-let-it.md
  title: 'tuilib: .agents/rules/38-a-form-is-one-card-let-it.md @ v0.49.0'
---

# Rule 38: A form is one card; let it size and place itself

`pkg/form` draws
every field as a label over its value inside one framed card — typed
values in a well a tone up from the card, a focus bar down the focused
field, a `Note` under each saying what it is for — then Submit and
Cancel, and a line of the keys that work. It is at most `MaxWidth` (60)
wide, exactly as tall as its fields, and centred in whatever rect it is
given, so a screen hands it the body with `layout.Sized(&s.form)` and
does no layout math. A modal puts the same node in a `ZStack` over the
screen and sets `Options.Modal`, which moves the help line inside the
card; `Height(w)` answers a host that wants the size anyway.

For an intro or sign-in screen set `Options.Banner.Text`: the form draws
a `pkg/banner` above the card — block letters with a shadow and a moving
gradient — and drops it when the rect is too small. A banner on its own
is `banner.New(t.Banner())`, a component like a spinner: batch `Init`,
forward `Update`.

`Steps` make it a wizard: a page each, Back/Next, esc back a step,
`Skip func(Values) bool` to leave a step out, one `SubmittedMsg` with
every value at the end. Enter moves to the next field and submits (or
turns the page) on the last; a `TextArea` takes enter for newlines and
is left with tab. A `Select` is an always-open list whose cursor *is*
the choice; `RequirePick` chooses on arrival, so a select is never
focused with nothing visible, and an unreached one is refused. Read
answers with `Values.String` / `Bool` / `Strings`. Carry state across a
theme swap with `State` / `Restore` (rule 4). See
`examples/appearance/form` and `docs/components/form.md`.

From [.agents/rules/38-a-form-is-one-card-let-it.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/38-a-form-is-one-card-let-it.md).
