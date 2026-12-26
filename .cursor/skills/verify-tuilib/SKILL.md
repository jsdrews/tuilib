---
name: verify-tuilib
description: Drive tuilib's real TUI — the examples launcher (examples/launcher) or any example main package — in an isolated tmux session with keys, text and mouse clicks, and capture screen transcripts as proof. Use after changing anything under pkg/, internal/ or examples/ that a user would see or touch (rendering, keys, mouse, focus, modals, statusbar, output console, theming), before claiming it works.
---

# Verify tuilib

tuilib is a Go TUI library, so "the app" is its examples: `examples/launcher`
is the single entry point (a menu of six showcase screens) and is what
`task examples` runs. Unit/golden tests (`task test`) prove functions; this
skill proves the behaviour a person at a terminal gets.

The harness is `scripts/drive` (next to this file): a bash wrapper over a
**private tmux server** (`tmux -L tuilib-verify`). It never touches the user's
own tmux, and runs in parallel with any other tuilib instance — each session is
its own process with its own pty, and the examples' demo API is in-process by
default, so there is no shared port or data dir.

Invoke it from the repo root:

```sh
D=.cursor/skills/verify-tuilib/scripts/drive
export VERIFY_RUN=my-change-$(date +%H%M%S)   # one evidence dir for the whole run
```

`$D help` prints every subcommand.

## Launch

```sh
$D build                       # go build ./examples/launcher -> .task/verify/app
$D start v1                    # tmux session "v1", 160x45; returns once "? help" is drawn
```

- `build [pkg]` builds any main package, e.g. `$D build ./examples/quickstart`.
  Rebuild after every source change — the session runs the binary, not `go run`.
- `start <sess> [cols] [rows]` waits until the statusbar's `? help` is on screen
  (that is "ready": the shell has laid out and drawn the root screen). It fails
  with the exit status if the app dies first.
- Each start gets `XDG_CONFIG_HOME=.task/verify/config` (empty) and no
  `TUILIB_THEME`, so the user's `~/.config/tuilib/config.yaml` can't change the
  palette, surface or double-click timing. Default look: **Dark palette, Filled
  surface**.
- Live ops / Remote data use an in-process demo API. To drive them against the
  real HTTP server instead: `task demo:start`, then
  `TUILIB_DEMO_API=http://127.0.0.1:8099 $D start v1`, and `task demo:stop`
  afterwards. Port 8099 is shared — check `task demo:status` first and don't
  stop a server you didn't start.
- Teardown: `$D stop v1` (esc ×3 then `q`, kill if still up), then `$D cleanup`.

## Doctor

```sh
$D doctor v1
```

Read-only. Reports tmux/go versions, the binary's package and git rev, a WARN
if any `.go` file is newer than the binary or HEAD moved (→ rebuild), whether
session `v1` is alive with its pane pid and size, whether the `? help` chrome
is visible (if not, a modal/overlay is up or the app isn't drawn), the current
breadcrumb, and other sessions on the socket. If the session died it prints the
recorded exit status. Run it first whenever anything looks off.

## Drive

| Command | Does |
|---|---|
| `$D keys v1 Enter` / `Escape` / `Tab` / `BTab` / `Up` / `Down` / `S-Right` / `C-d` / `j` / `/` / `?` | tmux key names, one per arg, sent 120ms apart (so two `Escape`s aren't read as alt+esc) |
| `$D type v1 'env:staging'` | literal text, for filters and inputs |
| `read x y < <($D find v1 'Save document')` | 1-based column/row of the first occurrence of a string (character columns, not bytes) |
| `$D click v1 $x $y` / `dclick` / `rclick` / `shiftclick` | SGR mouse press+release; the launcher sets `app.MouseClick` |
| `$D wheel v1 $x $y down` | one wheel notch |
| `$D wait v1 'regex' [secs]` / `$D gone v1 'regex'` | poll the screen (grep -E) until it appears / disappears; on timeout prints the screen and exits 1 |
| `$D screen v1` | print the screen as plain text |

Stable handles, in order of preference: **visible labels** (menu items, row
text, pane titles on the border like `deployments`, `pods · api-server`),
the **breadcrumb** on row 1 (`Examples › Workbench › Output` — it names the
screen stack), and the **statusbar** on the last row (`? help`, the message
slot, the `N output` badge, `examples`). Locate click targets with `find`
rather than hard-coding coordinates — layout reflows with size and surface.

Global keys in the launcher (from `examples/launcher/main.go`): `q` quit,
`esc` back, `?` help overlay, `t` palette, `T` surface, `a` actions menu,
`o` output console, `ctrl+z` suspend, `tab`/`shift+tab` pane focus,
`shift+←/→` or `1–9` tabs.

## Evidence

```sh
$D snap v1 01-before     # .task/verify-evidence/$VERIFY_RUN/01-before.txt + .ansi
$D keys v1 Enter
$D snap v1 02-after
$D note "workbench-filter: typed env:staging, 3/3 rows, all staging"
```

- `.txt` is the plain screen; `.ansi` keeps colours (`cat` it in a terminal, or
  grep escapes). Colour-only facts — which modal button is highlighted, which
  pane is focused under Filled, the active palette — are **only** in `.ansi`.
- `log.txt` in the same dir collects `note` lines. Record the feature ID and
  the entry point (key vs. click) with each artifact.
- Snap before *and* after each action, not just the end state.
- Proof standards: drive the real user path (keys, clicks) in the real binary —
  never call setters from a test and call it verified. Verify side effects too:
  a statusbar notice should also appear in the output console (`o`); a capture
  should end with its exit status logged; a `$EDITOR` run should have written
  its file. Theme/surface swaps must keep cursor, filter and marks — check the
  state, not just that colours changed.
- Evidence lives under `.task/verify-evidence/`, which `$D cleanup` keeps.
  **`task clean` deletes all of `.task/`** — copy evidence out first if needed.

## Cleanup

```sh
$D stop v1      # per session
$D cleanup      # kills the tuilib-verify tmux server only, removes .task/verify/
```

Never `pkill` by name — the user may have their own launcher open. Cleanup
removes the binary, the isolated config and exit-code files; it never touches
`.task/verify-evidence/`. Run it after failed attempts too.

## Helpers

- `scripts/drive` — the whole harness; `$D help` for usage. Needs `tmux`, `go`,
  `perl` (for `find`), all present on macOS + Homebrew.

## Feature map

`features/README.md` indexes per-feature recipes. Pick the file for what you
changed and drive every entry point it lists, not just the convenient one.
