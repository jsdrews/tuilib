# Launcher and screen stack

The launcher is a menu of six showcases with an about pane that follows the
cursor. Enter or a double click pushes the highlighted showcase; the breadcrumb
names the stack, esc (or clicking a crumb) goes back, and `q` quits.

## Sub-features

- `launcher-about` — moving the cursor rewrites the about pane (`examples/<dir>` title + blurb).
- `launcher-open-key` — enter pushes the showcase.
- `launcher-open-click` — double click on a menu row pushes it; a single click only moves the cursor.
- `launcher-back` — esc pops; clicking the `Examples` crumb pops to root.
- `launcher-quit` — `q` at root exits with status 0.

## How to get to it (user POV)

- Run `task examples`; the menu is the first screen.
- Arrows/`j`/`k` to move, enter to open, esc to go back, `q` to quit.
- Mouse: click to move, double click to open, click a breadcrumb crumb to go back.

## Driving it with drive

Preconditions:

- Fresh `$D start v1`; `$D doctor v1` shows breadcrumb `Examples`.

- **About follows cursor.** `$D keys v1 Down`. `$D wait v1 'examples/liveops'` — the right pane title reads `examples/liveops` and the body starts `Live ops`.
- **Single click moves only.** `read x y < <($D find v1 'Processes')`; `$D click v1 $x $y`. `$D wait v1 'examples/processes'`; row 1 still reads ` Examples` (nothing pushed).
- **Open with enter.** `$D keys v1 Up Up Up Enter`. `$D wait v1 'Examples › Workbench'`; a `deployments` pane appears.
- **Back with esc.** `$D keys v1 Escape`. `$D wait v1 '^ Examples *$'`.
- **Open with double click.** `read x y < <($D find v1 'Navigation')`; `$D dclick v1 $x $y`. `$D wait v1 'Examples › Navigation'`.
- **Crumb click.** `read x y < <($D find v1 'Examples')`; `$D click v1 $x $y`. `$D wait v1 '^ Examples *$'`.
- **Quit.** `$D keys v1 q`. `$D doctor v1` reports the session not running and `exited with status 0`.
- **Proof.** `$D snap` after each step; the breadcrumb row is the evidence of the stack.

## Gotchas

- `find 'Examples'` matches the breadcrumb on row 1 only while it's the first occurrence; on root it's the crumb itself.
- The menu filters on `/`; while the filter has input, `q` types instead of quitting (rule 5). Press esc first.
- A double click needs both presses within the double-click threshold (default config); `dclick` sends them 50ms apart.
