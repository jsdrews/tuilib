---
name: verify-activity
description: Bounded model check of pkg/activity's row-activity Set — the claim/read/acknowledgement ordering behind table/list/tree Dispatch, Done, BeginRead and ApplyRead. Use when a change touches pkg/activity/activity.go or op.go (observe, retire, stateOf, Dispatch, Done, BeginRead, Accept), or the thin wrappers in pkg/table|list|tree/activity.go, to check that a row never stops spinning while the user's work is pending and never spins forever after it ends.
---

# Verify pkg/activity (row spinners)

## What is checked, in plain words

Every order of these events, up to the bounds below, driving the **real**
`activity.Set` (no hand model of it): the user dispatches a verb on a row
(`Observed` or `Held`); the request reaches the server, answers OK, or is
refused; the server's reconciler starts and finishes the run; the server starts
a sync of its own; polls are issued (`BeginRead`), answered from the server's
state at some moment between issue and landing, and land (`Accept` +
`ObserveRows`, i.e. `ApplyRead`) or fail.

- **NoFalseIdle** — while the user's request is open, or the work it started is
  queued or running, the row shows a spinner. *Harm if broken:* the user thinks
  the action was ignored and does it again. (Allowed exception, by design: a
  failed poll withdraws an acknowledged `Observed` claim — rule 33.)
- **NoStuckSpinner** — once the work is over and no request is open, the row
  stops spinning after at most `Settle + 1` successful polls issued after that.
  *Harm if broken:* a row claims work that isn't happening, forever.

Only the server and the network are modelled (in the test file). The model:
one row (`app`); status `Running` (busy) or `Synced`; `Revision` = a counter
that moves on every finish when enabled; reconciler lag = at most `lag` polls
answered after the request was acknowledged while the run is still queued
(`lag ≤ Settle`, which is what `Options.Settle` promises to tolerate; `lag=0`
means the handler sets status inline).

## Run it

```sh
S=.cursor/skills/verify-activity/scripts/modelcheck
$S            # ~12s. exit 0 = every config's outcome matches the golden
$S show       # every config's outcome, with each counterexample as steps
$S mutants    # ~2min. breaks each guard in a temp copy; all must be CAUGHT
```

`$S` is `go test -count=1 -tags modelcheck ./pkg/activity -run '^TestModelCheck$'`.
The build tag keeps it out of `go test ./...` and CI. Pure Go, no extra tools.

Files: `pkg/activity/modelcheck_test.go` (checker + server model),
`pkg/activity/testdata/modelcheck.golden` (expected outcome of every config),
`scripts/modelcheck` (runner + mutants).

## Bounds and scopes

All configs: `settle/lag ∈ {0/0, 1/1, 2/2}`, `Revision` on and off, both modes.
Breadth-first, so every counterexample is a shortest one.

| Scope | Shape | Polls in total | Expected |
|---|---|---|---|
| `clean/polls=1` | 1 operation, no server-started sync, one poll at a time | 5 | PASS |
| `clean/polls=2` | same, two polls in flight, answered in issue order | 5 | PASS |
| `earlier-run` | 2 operations + 1 server-started sync, one poll at a time | 4 | PASS |
| `reordered-polls` | 1 operation, two polls in flight answered in either order | 4 | PASS at `settle=0`; FAIL at `settle≥1` (known limit) |

## Fixed findings

Both were found by this check, filed, and fixed in the working tree on top of
`e069588`. Each has a unit test and a mutant that reverts the fix.

- **#140: a poll from before the dispatch ended the claim.** `retire` deleted
  an `Observed` claim on any busy poll, even one issued before the `Dispatch`
  or before the request answered. The next poll could then show the old status
  and stop the row while the request was still open. Now `claim.judgedBy(at)`
  gates every ending: only an acknowledged `Observed` claim, judged by a poll
  issued after the answer. A busy poll issued after the `Dispatch` sets
  `claim.seen`, so no `UnobservedMsg` is sent for work a poll saw. Tests:
  `TestABusyReadFromBeforeTheDispatchCannotEndTheClaim`,
  `TestABusyReadBeforeTheAnswerCountsAsSeen`. Mutant: `confirm-before-answer`.
- **#139: a stale baseline cancelled the Settle allowance.** The claim's
  before-status is the last poll's (`s.statuses`), which an earlier run can
  outdate. With allowance left, the first judging poll that shows a different
  status now becomes the baseline and spends one (`claim.judged`). Only a change
  between two judging polls ends the claim early. With `Settle: 0`, behaviour is
  unchanged. Test: `TestAStaleBaselineDoesNotCancelTheAllowance`. Mutant:
  `stale-baseline`.

## Known limit (not a bug)

`reordered-polls` at `settle≥1`: two polls, both issued after the answer. The
server answers the later one from older state (still queued) and the earlier one
from newer state (running). The earlier one lands first and confirms the claim.
The later one lands last and replaces the row with the older state, so the row
goes idle while the run is going. The Set orders polls by issue, which is all a
client can know. The anti-patterns call this "a replica that goes backwards — which no
client repairs". With `settle=0` (status set inline) it can't happen, because
every poll after the answer sees the run.

## Reading a result

- **Exit 0**: outcome identical to the golden — no new counterexample, none fixed.
- **Non-zero**: the test prints the first differing golden line and the full
  result. Then:
  - **A `clean/…` config now FAILs** → read its steps (they are the shortest
    path). If each step is something the real system can do, it's a **real
    regression**: report it in the code's words; do not edit the golden.
  - **An `earlier-run` config now FAILs** → treat it like a clean failure.
    These configs carry #140 and #139, so check first whether the trace is one
    of those coming back (compare with "Fixed findings").
  - **A `reordered-polls` trace changed, or one of them now PASSes** → the
    code changed behaviour around the known limit. Read the steps, confirm with
    `$S show`, then `$S update`, and update "Known limit".
  - **Only state counts changed** → the model or the Set's fields changed
    shape; check it's intended, then `$S update`.
- **Modelling error vs. real bug**: a counterexample is a modelling error only
  if some step can't happen in a real app — e.g. a poll answered before it was
  issued, a reconciler slower than `lag`, a dispatch while the server is
  running. Fix the model in `successors`, never by weakening `check`.

## When the covered code changes

Coverage (what the check exercises): `pkg/activity/activity.go` —
`ObserveRows`, `observe`, `retire`, `claim.judgedBy`, `setScope`, `visible`,
`stateOf`, `State`;
`pkg/activity/op.go` — `Dispatch`, `DispatchWith`, `Done`, `BeginRead`,
`Accept`. Assumed thin (not exercised): `ApplyRead`, `Dispatch`, `Done`,
`BeginRead` in `pkg/table/activity.go`, `pkg/list/activity.go`,
`pkg/tree/activity.go` — the checker calls `Accept` then `ObserveRows` exactly
as `table.ApplyRead` → `SetKeyedRows` → `observe` does.

**Last confirmed in sync at commit `e069588` plus the uncommitted fixes for
#139 and #140** (v0.46.0). Once those fixes are committed, move this to that
commit, after `$S` and `$S mutants` pass on it.

Check whether a change needs another look:

```sh
git diff e069588 -- pkg/activity/activity.go pkg/activity/op.go \
  pkg/table/activity.go pkg/list/activity.go pkg/tree/activity.go
```

- If `Set` or `claim` gains a field, add it to `cloneSet` (maps must be deep
  copied) and to `fingerprint` in modelcheck_test.go — otherwise distinct states
  merge and the check silently explores less.
- If a wrapper stops being "Accept then ObserveRows", model what it does.
- After `$S` and `$S mutants` both come back as expected and you have read
  the covered code at the new commit, move the commit above forward. Not
  before.
- If a mutant reports `STALE`, its pattern no longer matches the code: rewrite it
  to break the same guard in the new code.

## Not covered

Several rows or multi-key operations; `Adopt` (theme swap), `Render`/`Badge`,
the spinner tick chain, `Unknown` rendering, `UnobservedMsg` contents, nil
`BusyWhen`, per-op `DispatchOptions.Settle`; `Held` work that also shows busy on
the row (the model's `Held` request shows nothing, like Argo's refresh); a
request that times out after the server applied it; more than 5 polls (4 in
the `earlier-run` and `reordered-polls` scopes) or 2 operations; and the components' own rendering. A PASS covers these bounds and
this server model, not the whole system.
