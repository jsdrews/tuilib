# Workbench

Every row component on one screen over one fake cluster: a filterable,
sortable, markable `deployments` table; a searchable `cluster` tree; a `pods ·
<deployment>` list; a `detail · <name>` inspector; and an `operations` menu
that fires statusbar notices, a confirm modal and an alert modal. tab cycles
panes, a click focuses one, `a` (or right click) opens verbs for the focused
pane's selection.

## Sub-features

- `wb-filter` — `/` in the table, `key:value` scoped terms, enter commits; the counter reads `N / 8`.
- `wb-follow` — moving the table cursor (key or click) retitles `pods · <name>` and `detail · <name>`.
- `wb-mark-actions` — `x` marks, `a` opens `Actions · <target>` with read/write/danger/other groups.
- `wb-notice` — `Save document` / `Report an error` put a message in the statusbar and the console.
- `wb-confirm` — `Delete build cache` asks; `y` confirms with a statusbar notice, esc cancels with none.
- `wb-alert` — `Connect to server` shows `Error · Connect to server`; enter dismisses.

## How to get to it (user POV)

- Launcher → `Workbench` (enter, or double click).
- Table filter: `/` while the table has focus (it does on arrival).
- Operations: tab to the operations pane and enter, or double click an item.
- Actions: `a` or right click, with any pane focused.

## Driving it with drive

Preconditions:

- Fresh `$D start v1`, then `$D keys v1 Enter` and `$D wait v1 'deployments'`.
- The table shows 8 deployments, prod and staging; bottom-left counter `8 / 8`.

- **Filter.** `$D keys v1 /`; `$D type v1 'env:staging'`; `$D keys v1 Enter`. `$D wait v1 '3 / 3'`; the table holds `api-server`, `web-frontend`, `batch-runner`, each `staging`, and the filter row reads `/ env:staging`.
- **Click follows.** `read x y < <($D find v1 'batch-runner')`; `$D click v1 $x $y`. `$D wait v1 'pods · batch-runner'`; the list shows `batch-runner-7f3a` and `batch-runner-9b21`.
- **Actions menu.** `$D keys v1 a`. `$D wait v1 'Actions · staging/batch-runner'`; groups `read`, `write`, `danger`, `other` with `Describe`, `Restart`, `Scale to zero`, `Delete`, `Clear marks`. `$D keys v1 Escape` closes it.
- **Notice.** `read x y < <($D find v1 'Save document')`; `$D dclick v1 $x $y`. `$D wait v1 'Saved users.go.'` on the last row, with `1 output` beside it. Side effect: `$D keys v1 o`; `$D wait v1 'INF Workbench  › Saved users.go.'`; `$D keys v1 o`.
- **Confirm.** `read x y < <($D find v1 'Delete build cache')`; `$D dclick v1 $x $y`. `$D wait v1 'Delete the build cache\?'` with buttons `Cancel` and `Delete`. `$D keys v1 y`. `$D wait v1 'Deleted build cache — 412 MB freed.'`.
- **Alert.** `read x y < <($D find v1 'Connect to server')`; `$D dclick v1 $x $y`. `$D wait v1 'Error · Connect to server'` and `Connection refused: localhost:8080.` with `Dismiss`. `$D keys v1 Enter`; `$D gone v1 'Error · Connect'`.
- **Proof.** Snap before and after each bullet; `.ansi` for which pane is focused.

## Gotchas

- Filter text is typed into whichever component has focus. After a click on another pane, `/` opens *that* pane's filter.
- Under Filled, focus and the highlighted modal button are colour only — check `.ansi`. Confirm starts on `Cancel` (safe default), so enter cancels.
- `x` toggles: `x`, `j`, `x` on the last row marks and then unmarks the same row (j can't move past the end). Marked rows show a `✓` gutter; with no marks the action target is the cursor row.
- The console only logs statusbar notices; an alert's text does not appear there.
- `find` returns the first match on screen; `api-server` exists in prod and staging, in the table and the tree. Search for something unique or narrow with the filter first.
