---
type: Anti-pattern
title: Don't validate a form outside the form
description: Don't validate a form outside the form.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.50.0'
---

# Don't validate a form outside the form

**Don't validate a form outside the form.** `pkg/form` owns it:
`TextOptions.Required` for emptiness, `Validate func(any) error` on any
field for everything else, and `SelectOptions.RequirePick` for "must be
chosen deliberately" (a select always has a cursor, so required means
something different there). Required is checked first, so a blank field
reports "required" rather than whatever a format rule makes of `""`.
Validation runs **on submit**, then live for fields already flagged —
nothing nags mid-typing, but a correction is acknowledged at once. An
invalid submit is *refused*: no `SubmittedMsg`, focus moves to the first
offender, and `InvalidMsg{Keys}` lets the screen react optionally. A
screen can therefore never act on bad data by forgetting to check.
Errors render on the field's own label row (the label tinted, the
message right-aligned) so nothing reflows — layout must not shift while
the user is correcting it. Required fields carry a `*` on their label,
which is a standing property distinct from the tint, which is a
complaint. A wizard validates each step as the user leaves it, and every
step again on submit. Cross-field rules (password confirmation, date
ranges) are not supported: they have no field to attach to.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
