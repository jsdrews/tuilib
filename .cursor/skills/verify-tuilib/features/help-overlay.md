# Help overlay

`?` (or clicking `? help` on the statusbar) opens a modal listing every binding
the current screen responds to, grouped by function: `Global` first, then
`Focus`, then each component's groups, qualified by pane when more than one is
on screen (`deployments · Navigate`). `/` searches it; esc, `q`, `?` or a click
outside close it.

## Sub-features

- `help-open` — `?` and a click on `? help` both open the overlay.
- `help-groups` — `Global` lists `o output`, `a actions`, `? close this`, `t palette`, `T surface`, `esc back`, `^z suspend`; pane groups are qualified.
- `help-search` — `/` filters the listed bindings.
- `help-close` — esc closes the overlay only; it does not also pop the screen.

## How to get to it (user POV)

- Press `?` on any screen outside a text field.
- Click `? help` at the bottom left.

## Driving it with drive

Preconditions:

- Fresh `$D start v1`, then `$D keys v1 Enter`; `$D wait v1 'Examples › Workbench'`.

- **Open by key.** `$D keys v1 ?`. `$D wait v1 'close this'`; a `Global` group with `esc          back` and a `Focus` group with `next pane` / `prev pane`, then `deployments · Navigate` with `↑/k`, `↓/j`, `^u`, `^d`, `g`, `G`.
- **Search.** `$D keys v1 /`; `$D type v1 'sort'`. Only sort-related bindings remain.
- **Close with esc.** `$D keys v1 Escape Escape`. `$D gone v1 'close this'`; the breadcrumb still reads `Examples › Workbench` (escape closed the overlay, not the screen).
- **Open by click.** `read x y < <($D find v1 '? help')`; `$D click v1 $x $y`. `$D wait v1 'close this'`. `$D keys v1 ?` closes it.
- **Proof.** Snap the open overlay and the screen after closing; the breadcrumb row proves no pop happened.

## Gotchas

- In the root menu with no focus.Group the pane groups are unqualified; expect `Navigate`, not `<pane> · Navigate`.
- While the overlay's search has input, the first esc clears/blurs search and the second closes. Send them as separate keys (drive does).
- The overlay scrolls when it's taller than the screen; at small sizes groups below the fold need `j`/`G`.
