# Rule 19: Color cells in a table row with `ansi.CellColor`, not full lipgloss backgrounds

`pkg/table` applies the row's `SelectedStyle` (which
typically sets `Background`) on top of cell content. A cell that
contains its own `lipgloss.Render` with a full `\x1b[0m` reset will
clobber the selected row's background mid-cell. `ansi.CellColor(n,
text)` emits a foreground-only escape that closes with `\x1b[39m`,
so the row's bg stays intact across colored cells. CellColor picks
the shortest open form for the palette index (`\x1b[3Nm` for n<8,
`\x1b[9Nm` for n<16, `\x1b[38;5;Nm` for 16+).

Column truncation is ANSI-aware: `pkg/table` cuts cells via
`x/ansi.Cut`, so `Column.Width` is the visible cell width — no
escape-byte budget to add. The workbench's Health column uses
`Width: 11` for its 10-char coloured cells ("● Degraded"). (The old
bubbles/table-based example had to pad its Status column to 22 to
survive non-ANSI-aware truncation in upstream `runewidth`.) See the
Health column in `examples/workbench/workbench.go`.

For URL cells, wrap the visible label with `ansi.Hyperlink(url,
text)` so shift-click / cmd-click in alacritty/tmux/kitty/iTerm2
launches the full URL even when the column truncates the display
text. Bare URL strings get cut mid-host on narrow columns and
break the launched URL; OSC 8 decouples the underlying link from
the visible label, and `x/ansi.Cut` preserves both ends of the
OSC envelope across truncation. `ansi.ExtractHyperlink(cell)`
pulls the URL back out when the screen needs to handle "open in
browser" programmatically rather than via terminal click.
