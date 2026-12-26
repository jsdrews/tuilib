# Palette and surface

`t` cycles the palette (colours) and `T` cycles the surface (how edges and
bodies are drawn: Filled, Outlined, Banded, Elevated, Accented, plus the
custom Ruled and Lipped). The shell calls `SetTheme` on the screen, which must
rebuild every component while keeping cursor, filter, marks and open state.

## Sub-features

- `theme-surface` — `T` changes border glyphs (Filled `▄▄▄`/`▀▀▀` bands → Outlined `┌ title ─┐`, etc.).
- `theme-palette` — `t` changes colours only; the text layout is identical.
- `theme-state` — a filter, cursor and marks set before a swap are all still there after it.
- `theme-look` — Appearance → Look tab redraws the whole app as the picker cursor moves.

## How to get to it (user POV)

- Press `t` or `T` on any screen outside a text field.
- Launcher → `Appearance` → `Look` tab for pickers.

## Driving it with drive

Preconditions:

- Fresh `$D start v1`, then `$D keys v1 Enter`; `$D wait v1 'deployments'`. Row 2 is a `▄▄▄` band (Filled).

- **Set up state.** `$D keys v1 /`; `$D type v1 'env:staging'`; `$D keys v1 Enter Down x`. `$D wait v1 '3 / 3'`; `$D snap v1 01-state`.
- **Swap surface.** `$D keys v1 T`. `$D wait v1 '┌ deployments'`; the filter row still reads `env:staging`, the counter `3 / 3`, and the marked row still shows its `✓`. `$D snap v1 02-outlined`.
- **Swap palette.** `$D snap v1 03-before-t`; `$D keys v1 t`; `$D snap v1 04-after-t`. The `.txt` files are identical; the `.ansi` files differ (`diff` them).
- **Proof.** The `.txt` pair proves state survived; the `.ansi` pair proves colours changed.

## Gotchas

- Palette changes are invisible in plain text — always diff `.ansi`.
- The surface and palette persist for the session (not to disk: config is isolated and the library never writes it).
- Elevated/Filled edges are deeper than one cell, so click coordinates move after `T`; re-`find` targets after a swap.
- A field-by-field restore bug shows up as a reset cursor or lost marks *only* after a swap — check cursor row and marks, not just the filter text.
