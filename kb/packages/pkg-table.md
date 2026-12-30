---
type: Go Package
title: pkg/table
description: Package table provides a cursor-driven, optionally filterable tabular view inside a bordered pane.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/table
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-table-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/table
  title: github.com/jsdrews/tuilib/pkg/table source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/table
---

# pkg/table

Package `github.com/jsdrews/tuilib/pkg/table`.

## Package documentation

Package table provides a cursor-driven, optionally filterable tabular view
inside a bordered pane. Each Row is a []string of cell text aligned against a
fixed-width Column slice. The header pins to the top of the pane (it does not
scroll out of view as the cursor moves), but it scrolls horizontally with the
body so columns stay aligned with their titles when the user scrolls a wide
table left/right.

Cells are rendered ANSI-aware via x/ansi.Cut, so colored content
(foreground-only escapes such as pkg/ansi.CellColor) survives column truncation
without leaking color into adjacent cells. There is no "+8 budget for the ANSI
escape" caveat — column Width is the visible width of the cell and that's what
truncation respects. Lipgloss styles are also fine inside cells (header/selected
styling applies on top of any inner styling), but inner full-reset SGR sequences
will still clobber the selected-row background; prefer foreground-only color
escapes for status-style cells when you need the row highlight to pass through
unbroken.

Filter syntax (when Filterable=true): the input is split on whitespace into
AND-ed terms. A bare term matches any cell as a case-insensitive substring.
A term shaped "key:value" scopes the match to the column whose Title
case-insensitively starts with key (e.g. "region:europe"); an ambiguous or
unknown key falls through as a literal bare term, which is also how to search
for a literal colon. A term whose value starts with "~" is compiled as a
case-insensitive Go regex (e.g. "~^new", "region:~^euro"); compile errors
fall back to a literal substring including the tilde, so the parser never
refuses input. While the user is mid-typing a "key:val" term the filter pane's
bottom-left slot lists the column's distinct values matching val, and tab
completes val to the longest common prefix of the remaining candidates — regex
terms skip the hint since enumerating regex matches isn't useful. The grammar
itself lives in pkg/query, so a caller translating the same filter into a remote
request gets the identical parse without importing this package.

Horizontal nav: ←/→ (or h/l) scroll by HScrollStep cells; 0/home jump to the
leftmost edge; $/end jump to the rightmost edge; shift+←/shift+→ snap the
viewport to the previous / next column boundary so a wide table can be stepped
column-by-column instead of cell-by-cell.

Sort: set Column.Sortable to opt a column in. Keys are "[" / "]" to step
the active sort column among Sortable columns and "s" to toggle direction;
the active column gets a ▲ / ▼ marker after its title. Default comparator
is case-insensitive on the ANSI-stripped cell text; override per-column
with Column.Less for numeric, date, or unit-aware sort. SortColumn() /
SortDescending() / SetSort(col, desc) carry sort state across SetTheme rebuilds
the same way Cursor / Value do.

Remote sources: Options.FilterMode and Options.SortMode decide whether the table
answers the filter and sort itself or reports them for someone else to answer.
Under FilterRemote / SortRemote the table displays its rows exactly as given
and emits QueryChangedMsg when the user commits a filter or requests a sort;
the screen turns that into a request and pushes the result back through SetRows
/ SetKeyedRows. Filter hints come from SetDistinct rather than from the rows on
screen, since a single page of a larger set completes to values that are wrong
rather than merely incomplete. The two modes are independent — a table can sort
remotely while filtering the page it holds, or the reverse.

SetWindow(rows, offset, total, answered) is the other half: the table holds
only the logical indices [offset, offset+len(rows)) of a set total rows long,
while the cursor, the scrollbar and the counters all work against total.
Indices the window doesn't hold render as Options.Placeholder and report
ok=false from Selected, so scrolling past the loaded range shows filler rather
than wrong data and a screen can't act on a row it never received. Pair it with
ViewportChangedMsg, which reports the logical range now on screen — that is the
signal to fetch the next window.

A slow source is the table's to present, not the screen's. It compares the
committed query — what the user last asked for — with the answered one each
window arrives with. Before any answer the body is Loading. After that a
committed query makes the rows stale: they stay on screen, dimmed, and the
border names the query they answer and the one loading, until an answer to the
committed query lands and the cursor goes to the top. SetFailed keeps them stale
and says the query failed; committing it again retries. Under SortRemote, sort
input is staged and commits once it has been quiet for Options.SortDebounce,
so stepping across columns is one request. A screen driving a remote table never
calls SetLoading or moves the cursor on a query change.

## Dependencies

It imports [internal/remoteview](/packages/internal-remoteview.md), [internal/tick](/packages/internal-tick.md), [pkg/activity](/packages/pkg-activity.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/query](/packages/pkg-query.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/remote](/packages/pkg-remote.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Table](/docs/components/table.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 19: Color cells in a table row with `ansi.CellColor`, not full lipgloss backgrounds](/rules/rule-19-color-cells-in-a-table-row-with.md)
- Library Rule: [Rule 24: For auto-refresh, use `pkg/poll` + keyed rows](/rules/rule-24-for-auto-refresh-use-pkg-poll-keyed.md)
- Library Rule: [Rule 25: Reserve arrows + hjkl for scroll, library-wide](/rules/rule-25-reserve-arrows-hjkl-for-scroll-library-wide.md)
- Library Rule: [Rule 27: Compose multi-component focus with `pkg/focus`, not an int](/rules/rule-27-compose-multi-component-focus-with-pkg-focus.md)
- Library Rule: [Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination](/rules/rule-29-back-a-table-with-a-remote-source.md)
- Library Rule: [Rule 32: For multi-select, set `Options.Markable` and read `Selection()`](/rules/rule-32-for-multi-select-set-options-markable-and.md)
- Library Rule: [Rule 33: For per-row in-flight state, use `pkg/activity`](/rules/rule-33-for-per-row-in-flight-state-use.md)
- Anti-pattern: [Don't emit a query per keystroke](/anti-patterns/don-t-emit-a-query-per-keystroke.md)
- Anti-pattern: [Don't use `bubbles/table` directly](/anti-patterns/don-t-use-bubbles-table-directly.md)

## Exported API

```go
const DefaultSortDebounce = 400 * time.Millisecond
type ActivatedMsg struct{ ... }
type Answer = remoteview.Answer
type Borders struct{ ... }
type Column struct{ ... }
type FilterMode int
    const FilterLocal FilterMode = iota ...
type KeyedRow struct{ ... }
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type QueryChangedMsg struct{ ... }
type Row []string
type RowFocusedMsg struct{ ... }
type SortMode int
    const SortLocal SortMode = iota ...
type SortRefusedMsg struct{ ... }
type State struct{ ... }
type ViewportChangedMsg struct{ ... }
```

Source: [pkg/table](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/table) at v0.49.0.
