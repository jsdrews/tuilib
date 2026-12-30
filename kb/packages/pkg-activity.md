---
type: Go Package
title: pkg/activity
description: 'Package activity is per-row in-flight state: the spinner and status label a table cell, list row or tree node shows while work against that specific row is running.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/activity
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-pkg-activity-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/activity
  title: github.com/jsdrews/tuilib/pkg/activity source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/activity
---

# pkg/activity

Package `github.com/jsdrews/tuilib/pkg/activity`.

## Package documentation

Package activity is per-row in-flight state: the spinner and status label a
table cell, list row or tree node shows while work against that specific row is
running.

It is the row-scale counterpart to pane.Pane's loading state. SetLoading means
"this whole component has no data yet" and replaces the body; activity means
"two of these forty rows are busy and the other thirty-eight are still true",
which the pane has no way to say.

### The model

The server is the source of truth. When the user starts work locally, the row is
told at once, and that claim lasts until the truth can take over.

A component observes its own rows on every keyed swap, a predicate says which of
them are working, and those rows spin. Every observation replaces the collection
outright; nothing accumulates.

Work the user starts is an operation (op.go): Dispatch opens a claim,
Done reports that the request answered, and the Mode says who knows when
the work ends — the server's status (Observed) or the request itself (Held).
BeginRead and Accept order reads against those answers, so a read taken across
a write cannot end its claim and a failed read withdraws what was waiting
on one. Screens reach all of this through their component — table.Dispatch,
table.ApplyRead, and the same on list and tree — and rarely touch a Set.

What remains outside all of this, as a design choice rather than an oversight:
work that somebody else began and ended between two observations is never seen.

### Held by key

Every entry is keyed by the key from SetKeyedRows / SetKeyedItems, or a tree
node's path — the same key marking uses, and for a sharper reason. The whole
premise of showing a spinner is that something is changing the data underneath,
so a polled refresh reordering the rows mid-flight is the expected case rather
than the unlucky one. An indicator held by index would drift onto a neighbour
exactly when the user is watching it.

### Never pre-styled

Render returns text the caller colors itself, through Options.Style. This
package emits no escapes, because a table cell needs a foreground-only one or it
punches a hole in the selected row's background (rule 19), while a list row can
use lipgloss freely. Only the component knows which.

### Ownership

A Set holds its own spinner and drives its own tick chain, so a component
embedding one gets the animation without a screen re-pushing rows every frame.
Derive returns a tea.Cmd the caller must propagate, exactly as pane.SetLoading
does (rule 17). The chain runs while any key is busy and stops when the last one
settles, so an idle component schedules nothing.

## Dependencies

Third-party imports: [`github.com/charmbracelet/bubbles/spinner`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/list](/packages/pkg-list.md), [pkg/table](/packages/pkg-table.md), [pkg/theme](/packages/pkg-theme.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/liveops](/examples/liveops.md).

## Guidance

- Library Rule: [Rule 33: For per-row in-flight state, use `pkg/activity`](/rules/rule-33-for-per-row-in-flight-state-use.md)
- Anti-pattern: [Don't animate a row by re-pushing the rows](/anti-patterns/don-t-animate-a-row-by-re.md)

## Exported API

```go
func Busy(values ...string) func(value string) (label string, busy bool)
func Settled(values ...string) func(value string) (label string, busy bool)
type DispatchOptions struct{ ... }
type Mode int
    const Observed Mode = iota ...
type Op struct{ ... }
type Options struct{ ... }
type Outcome int
    const Acknowledged Outcome = iota ...
type Read struct{ ... }
type Set struct{ ... }
    func New(opts Options) Set
type State struct{ ... }
type UnobservedMsg struct{ ... }
```

Source: [pkg/activity](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/activity) at v0.50.0.
