# Output console

The app-wide log (`pkg/output`). Every statusbar notice and every
`runner.Capture` subprocess is recorded; the statusbar shows an `N output`
badge counting events. `o`, the badge, or the status message itself opens a
pushed `Output` screen; `o` or esc closes it.

## Sub-features

- `out-badge` — the badge counts *unread* events (one per notice, one per capture): `1 output`, then plain `output` once the console has been opened.
- `out-open` — `o` pushes `… › Output`; `o` again pops it.
- `out-notice` — notices are logged as `HH:MM:SS INF <screen> › <text>`.
- `out-capture` — a capture logs `$ <command>`, each line (stderr marked `┃`), then its exit status as `ERR` on failure.
- `out-live` — the capture also streams into the Processes `output` pane while the TUI stays usable.

## How to get to it (user POV)

- Press `o` anywhere outside a text field.
- Click the `N output` badge or the status message on the bottom row.
- Launcher → `Processes` → `capture` group to produce subprocess output.

## Driving it with drive

Preconditions:

- Fresh `$D start v1`. No badge on the last row.

- **Open Processes.** `$D keys v1 Down Down Down Enter`. `$D wait v1 'Examples › Processes'`; the `commands` menu shows `── capture ──` with `exit 2 after a few lines`.
- **Run a failing capture.** `$D keys v1 Down Down Enter`. `$D wait v1 'failed: exit status 2'` in the `output` pane, after `$ exit 2 after a few lines`, `building…`, `2> cc: error: undefined symbol`. The last row shows `1 output`.
- **Open the console by key.** `$D keys v1 o`. `$D wait v1 'Processes › Output'`; lines `INF exit 2 aft › $ sh -c echo building…`, `┃ cc: error: undefined symbol`, and `ERR exit 2 aft │ exit 2 after a few lines failed: exit status 2`.
- **Close.** `$D keys v1 o`. `$D wait v1 '^ Examples › Processes *$'`; the badge now reads plain `output` (nothing unread).
- **Open by badge.** `read x y < <($D find v1 'output  examples')`; `$D click v1 $x $y`. `$D wait v1 '› Output'`. `$D keys v1 Escape`; `$D wait v1 '^ Examples › Processes *$'`.
- **Notice logged.** From the `console` group run `Info — one short line` (`read x y < <($D find v1 'Info — one short line')`; `$D dclick v1 $x $y`). The badge reads `1 output` again (one new unread); `$D keys v1 o` shows a new `INF Processes` line with the notice.
- **Proof.** Snap the Processes output pane and the console; the exit status line and the stderr `┃` marker are the side effects.

## Gotchas

- `find 'output'` alone hits the Processes `output` pane title first; target the badge with `'output  examples'` (it sits just left of the version on the last row).
- If a click misses, the next `Escape` pops the *screen* instead of closing the console — `wait` for the console before sending esc.
- The console persists across screens for the session: notices from Workbench show up while you're in Processes. Start fresh when counting.
- Opening the console clears the statusbar message (by design); snap the message before pressing `o`.
- `slow build (30s)` keeps running when you leave the screen; stop it with `a` → Kill, or it outlives the step.
- The `terminal` group (`$EDITOR`, `less`, `man`, `htop`) hands the pty to another program — the screen no longer has `? help` until it exits. Quit that program with its own keys (`q` for less/man/htop, `:q` for vim).
