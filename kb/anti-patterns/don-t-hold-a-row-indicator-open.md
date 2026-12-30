---
type: Anti-pattern
title: Don't hold a row indicator open past what the data says
description: Don't hold a row indicator open past what the data says.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.49.0'
---

# Don't hold a row indicator open past what the data says

**Don't hold a row indicator open past what the data says.** A row spins
because the last observation reported it busy, and stops because the next one
didn't. Anything that keeps it moving longer — a grace period so a poll
"might catch" work the user just dispatched, a hold so an outcome stays
readable, a damper against a status that keeps changing its mind — is the
client asserting something the server has not said. Too short does nothing,
too long lies, and the right number is a poll interval the component does not
know. If the row genuinely needs to say more than the data says, that is a
design question for `docs/activity.md`, not a timer.

`Options.Settle` is the one exception and is not a counterexample: it counts
*observations that repeated the pre-dispatch value*, so it holds nothing open
past what the data said — it declines to treat a read that said nothing as
having said something. It has no duration in it to be too short or too long,
and it is a ceiling, so the wait always ends.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
