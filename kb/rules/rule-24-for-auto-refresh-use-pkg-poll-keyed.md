---
type: Library Rule
title: 'Rule 24: For auto-refresh, use `pkg/poll` + keyed rows'
description: For auto-refresh, use `pkg/poll` + keyed rows
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-24-for-auto-refresh-use-pkg-poll-keyed-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/24-for-auto-refresh-use-pkg-poll-keyed.md
  title: 'tuilib: .agents/rules/24-for-auto-refresh-use-pkg-poll-keyed.md @ v0.50.0'
---

# Rule 24: For auto-refresh, use `pkg/poll` + keyed rows

When data backing a
view changes over time (k8s deployments, Prefect runs, REST endpoints),
drive the cadence with `poll.New(poll.Options{Interval: 2*time.Second})`,
batch its `Init()` into your screen's Init, and forward every `tea.Msg`
to `m.poll.Update(msg)`. When the interval elapses, `Update` returns
`poll.RefreshMsg` — your screen matches that and kicks off the fetch
(typed result message, then `MarkRefreshed()` + push the data into the
component). Pause/Resume/SetInterval/Refresh all return `tea.Cmd`s that
handle the rescheduling — bump the cadence in response to a key, don't
reach inside.

Pair the poll with `SetKeyedItems([]list.KeyedItem{Key,Display})` (on
`pkg/list`) or `SetKeyedRows([]table.KeyedRow{Key,Cells})` (on
`pkg/table`) so the cursor sticks to the same row by Key after the
swap, even when the underlying set has reordered or partially
changed. Without keys, every refresh would either reset the cursor
or drift it onto unrelated rows. `SelectedKey()` is the pre-swap
side of the same primitive — read it before refetch, pass it back
into the snap. `pkg/inspector` does the same dance internally on
`SetFields` (preserves expansion + cursor by row path), so its
auto-refresh is just "fetch new fields, call SetFields."

The `app.Info` / `app.Error` statusbar (rule 20) is the right place
for transient refresh feedback ("refreshed 14 deployments"); the
statusbar auto-clears so it doesn't accumulate. For a persistent
"last refreshed Xs ago" indicator, mutate the component's title via
`SetTitle` from a periodic UI tick — see `examples/liveops`.

From [.agents/rules/24-for-auto-refresh-use-pkg-poll-keyed.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/24-for-auto-refresh-use-pkg-poll-keyed.md).
