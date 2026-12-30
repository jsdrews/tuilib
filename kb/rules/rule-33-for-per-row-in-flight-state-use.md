---
type: Library Rule
title: 'Rule 33: For per-row in-flight state, use `pkg/activity`'
description: For per-row in-flight state, use `pkg/activity`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-33-for-per-row-in-flight-state-use-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/33-for-per-row-in-flight-state-use.md
  title: 'tuilib: .agents/rules/33-for-per-row-in-flight-state-use.md @ v0.49.0'
---

# Rule 33: For per-row in-flight state, use `pkg/activity`

The model is two
sentences. **The server is the source of truth.** When the user starts
work locally, the row is told at once, and that claim lasts until the
truth can take over. It is the row-scale counterpart to `SetLoading`
(rule 17), which replaces a whole body; activity says "two of these forty
rows are busy".

It is three pieces, and a screen uses as many as its API needs. The
examples use `pkg/table`; `pkg/list` and `pkg/tree` have the same surface.
A list's `BusyWhen` reads a `list.KeyedItem` (with `Data`) and its reads
go through `ApplyRead(rd, items, err)`. A tree's reads a `tree.Node` —
your node type carries the data — and `ApplyRead(rd, root, err)`; its keys
are node paths. The spinner draws as a right-aligned badge on list and tree
rows, so there is no `ActivityColumn` to set.

**1. Observation: `BusyWhen`, over the row's own data.** Put the record in
`KeyedRow.Data` and say which field means "working". It does not have to
be a column:

```go
o.ActivityColumn = "Sync"              // where the spinner draws
o.BusyWhen = func(r table.KeyedRow) (string, bool) {
    phase := r.Data.(argoApp).Phase    // operationState.phase, not sync status
    return phase, phase == "Running"
}
```

Return the status for every row, busy or not: it is what the row shows
while busy and what a dispatched operation compares against to notice the
server acted. `activity.Busy(values...)` / `activity.Settled(values...)`
build the common predicates (ANSI and space stripped). Busy-ness from a
separate endpoint (`GET /jobs?status=running`) goes into `Data` too —
there is no second entrance.

Pick the field that is busy **while the work runs**. In Argo CD that is
`status.operationState.phase`; `sync.status` is a comparison (Synced /
OutOfSync) and never says Syncing, so a predicate on it never fires. Give
the `ActivityColumn` an explicit `Width` wide enough for the longest label.

**2. Fetches: `BeginRead` when issued, `ApplyRead` when landed.**

```go
func (s *Screen) fetch() tea.Cmd {
    rd := s.table.BeginRead()
    return func() tea.Msg { apps, err := s.api.List(); return fetchedMsg{rd, apps, err} }
}

case fetchedMsg:
    wasFailing := s.table.ReadsFailing()
    if s.table.ApplyRead(m.read, rowsOf(m.apps), m.err) {
        s.poll.MarkRefreshed()           // rule 24: only on a read that landed
    } else if m.err != nil && !wasFailing {
        return s, app.ErrorOf(m.err)     // once, when reads start failing
    }
```

Report an outage once, on the transition into failing, and let
`ReadsFailing()` carry it on the title after that. Posting the error on
every failed poll puts a fresh error on the statusbar every interval for
as long as the server is down.

`ReadsFailing()` and `poll.LastRefresh()` answer different questions, so
a title that shows one should usually show both: "reads failing" says the
rows can't be refreshed, and "refreshed Ns ago" says how stale they are.
The second counts from the last read that landed, so it keeps climbing
through an outage, which is exactly when it matters. Don't swap one for
the other; re-render the title on a one-second tick so N moves.

`ApplyRead` is `SetKeyedRows` with ordering: it drops a reply overtaken by
a newer one, withdraws spinners that were waiting on a read when one fails
(an outage would otherwise hold them for its length), and applies a read
taken across one of your own writes without letting it end that write's
spinner. A watch/SSE stream needs none of this — its events arrive in
order; push them with `SetKeyedRows`.

**3. Work the user starts: `Dispatch` and `Done`.** One decision per verb:
*who knows when the work ends?*

| Mode | When | Example |
|---|---|---|
| `activity.Observed` | the server's status says when it ends; the request only acknowledges | Argo sync `POST` → 202 at once |
| `activity.Held` | the request, or a job it hands back, says when it ends | Argo refresh `GET` that blocks; a job id polled to completion |

```go
Actions: []action.Action{{
    Label: "Sync",
    Multi: true,                        // acts on every marked row
    Do: func() tea.Cmd {
        // One operation per row; postSync replies answeredMsg{op, err}.
        return s.table.DispatchEach(keys, "Running", activity.Observed, s.postSync)
    },
}}

case answeredMsg:
    switch s.table.Done(m.op, m.err) {
    case activity.Withdrawn:    // the request failed
        return s, app.ErrorOf(m.err)
    case activity.Acknowledged: // Observed: accepted, still running
        return s, app.Info("Sync requested")
    case activity.Ended:        // Held: the work is over
        return s, app.Info("Refresh finished")
    }
case activity.UnobservedMsg:
    return s, app.Info("Sync finished between polls")
```

**Switch on what `Done` returns; don't assume.** After an `Observed`
request answers, the work has only been accepted (`Acknowledged`); after a
`Held` one it is over (`Ended`). A reply handler shared by both kinds of
verb that says "completed" on every reply is wrong for the Observed ones,
and nothing else will tell you.

**Dispatch one operation per row** — `DispatchEach(keys, label, mode,
request)` does it, calling `request(op, key)` for each row's command — and
call `Done` per row with that row's result. One operation over the whole
selection puts every row behind the first refusal: a 409 on one row would
stop all the others' spinners while their work is still running. A single
request that acts on the whole selection at once is the only case for
`Dispatch` over several keys. A verb that runs on a multi-selection also
needs `Multi: true`: the menu disables anything else once more than one
row is marked (`action.Set.Arity()`, which is `len(Targets)`).

**`UnobservedMsg.Label` is the claim's label**, usually `"Running"`, not the
verb. `m.Label + " finished"` reads "Running finished". Name the verb.

An `Observed` spinner ends when a read taken after `Done` reports the work
over, or after `Options.Activity.Settle` reads that repeat the pre-dispatch
status (0 for an API that sets status inline; 1–2 for a reconciler;
per verb with `DispatchWith` / `DispatchEachWith` and
`activity.DispatchOptions{Settle: &n}` when verbs face different servers). A
`Held` spinner ignores reads and ends at `Done`. If a read reports the key
busy, the server's own label replaces the claim's in either mode.

**`UnobservedMsg` is the answer to "it looked like nothing happened".**
Work that starts and ends between two polls cannot appear on the row; an
`Observed` operation that ends without any read seeing it busy is reported
so the screen can say so. `Changed` is true when the status moved.
Set `Options.Revision` to a value that moves when an operation finishes
(Argo's `operationState.finishedAt`, a job counter): a sync that ends
where it began — Succeeded, then Succeeded — then ends on the read that
sees the revision move, reported as `Changed`, instead of waiting out
`Settle`. With `Settle` at zero that is the first read after `Done`. With
an allowance it is a read after that: the status recorded at `Dispatch` is
the last poll's, and an earlier run may have finished since, unseen. So
the first read after `Done` only sets the baseline, and the move has to
show between two reads taken after the answer. Choose something that moves
when work *finishes*, not on every update.

**A failed read makes observed work `Unknown`, not idle.** Rows busy only
because the last good read said so stay, drawn static with a `?` in the
theme's `Muted` colour: clearing them would invent a read nobody took, and
animating them would claim someone is still watching. A request still
open keeps spinning. `table.ReadsFailing()` says the same for the title;
the next good read restores everything.

Claim with the server's own word (`"Running"`) so the row reads the same
from the keypress to the confirming poll. Tell the user the request was
accepted with "Sync requested", never "Sync completed": the request
returning is not the work finishing. On a `Do` verb, as in the samples
here, post it yourself with `app.Info` when the reply arrives;
`Action.Receipt` applies only to `Run` verbs, whose return the shell
reports.

**Across `SetTheme` (rule 4)**, `State()` / `Restore` carry the rows and
the activity state together, rows first so the adopted claims land on
rows that exist. The spinner's first tick has nowhere to go from
`SetTheme`, and needn't: the component re-arms a stalled spinner on the
next message it receives.

**`UnobservedMsg` and every other activity message arrive through the
component's `Update`**, on the turn after the read that ended the claim —
`ApplyRead` returns only whether it applied the read. Forward every
message to the component (rule 6) and match `activity.UnobservedMsg` in
your screen's `Update`.

Rows must be keyed (`SetKeyedRows`); on anonymous rows and under
`SetWindow` activity is inert.

**No outcome glyph, no hold timers.** A row stops spinning when the data
says so and goes back to rendering its own cell, which already says
`Failed` in the app's colours. There is no damper: when an indicator flaps
it is the read path (a doubled poll chain, mixed `SetRows`/`SetKeyedRows`,
a component rebuilt per fetch, or a replica that goes backwards — which no
client repairs).

Code written against the first surface (`ActivityWhen`, `SetBusy`,
`Expect`, the screen-side generation counters) moves over call by call:
see "Migrating from the first API" in `docs/activity-guide.md`.

See `examples/liveops` (every shape as a verb on one table, with marking
and the output console) and `docs/activity-v2.md`.

From [.agents/rules/33-for-per-row-in-flight-state-use.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/33-for-per-row-in-flight-state-use.md).
