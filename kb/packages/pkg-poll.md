---
type: Go Package
title: pkg/poll
description: Package poll is a thin interval-driven ticker for screens that need to auto-refresh remote state — k8s deployment status, Prefect runs, REST endpoints — without re-implementing the same tea.Tick + generation- counter dance every time.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/poll
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-pkg-poll-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/poll
  title: github.com/jsdrews/tuilib/pkg/poll source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/poll
---

# pkg/poll

Package `github.com/jsdrews/tuilib/pkg/poll`.

## Package documentation

Package poll is a thin interval-driven ticker for screens that need to
auto-refresh remote state — k8s deployment status, Prefect runs, REST endpoints
— without re-implementing the same tea.Tick + generation- counter dance every
time.

The shape: construct a Model with an Interval, batch Init() into your screen's
Init() (returns the first tick cmd), and forward every tea.Msg to its Update.
When the interval elapses, Update returns RefreshMsg alongside the next tick —
your screen matches RefreshMsg in its own Update, kicks off the fetch, and (when
the fetch completes) calls MarkRefreshed so LastRefresh() reflects the success.

Pause/Resume are first-class: Pause stops emitting RefreshMsg until Resume
returns the cmd that re-arms the next tick. SetInterval changes the cadence
and reschedules. An already-scheduled tick from the prior cadence is dropped on
arrival instead of firing under the new state.

Every scheduled tick carries a serial number and a Model honours only the
one it most recently issued, so a tick delivered more than once advances the
schedule once. That matters because Update re-arms on every tick it accepts:
without the check, a duplicate delivery would return two RefreshMsg and arm
two successors, and the chain would double every interval until the screen was
fetching continuously. Two ways to deliver one tick twice are easy to write —
calling Update twice in a single pass, and one screen instance sitting in the
message path twice, which the screen stack's fan-out (rule 6) makes reachable —
and neither looks wrong at the call site.

Polling is opt-in to the parent: this package never touches its data,
only signals "now is a good time to refetch." Pair with the keyed-row APIs on
pkg/list and pkg/table (SetKeyedItems / SetKeyedRows + the matching SelectedKey
accessors) so cursor position survives the swap when the underlying set has
reordered or partially changed.

## Dependencies

It imports [internal/tick](/packages/internal-tick.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Used by the examples [examples/liveops](/examples/liveops.md).

## Guidance

- Library Rule: [Rule 6: Forward every `tea.Msg` to embedded components](/rules/rule-6-forward-every-tea-msg-to-embedded-components.md)
- Library Rule: [Rule 24: For auto-refresh, use `pkg/poll` + keyed rows](/rules/rule-24-for-auto-refresh-use-pkg-poll-keyed.md)
- Library Rule: [Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination](/rules/rule-29-back-a-table-with-a-remote-source.md)
- Anti-pattern: [Don't animate a row by re-pushing the rows](/anti-patterns/don-t-animate-a-row-by-re.md)

## Exported API

```go
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type RefreshMsg struct{}
```

Source: [pkg/poll](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/poll) at v0.49.0.
