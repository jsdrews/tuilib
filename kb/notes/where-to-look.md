---
type: Documentation Page
title: Where to look
description: Notes on each part of the library and where its details live.
resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/where-to-look.md
tags:
- docs
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-where-to-look-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/where-to-look.md
  title: 'tuilib: .agents/where-to-look.md @ v0.49.0'
x-okfgen-repo-path: .agents/where-to-look.md
---

# Where to look

Notes on each part of the library and where its details live.

- **Run the launcher:** `task examples`. The examples are six showcase
  screens, each putting many features on one screen so a change that breaks
  an older one is visible at a glance; the explanation of one component at a
  time belongs in the component docs. Each is a package exposing
  `New(theme.Theme) screen.Screen`, and the tabbed ones keep each tab in its
  own sub-package.

  | Example | Holds |
  |---|---|
  | `workbench/` | every row component over one dataset — filterable, sortable, markable table; markable tree; markable list; inspector detail; grouped menu — in one `focus.Group`, with the action menu, the confirm and alert modals and statusbar notices |
  | `liveops/` | everything that changes while you watch — row activity against demoapi with one verb per operation shape, `pkg/metrics` cells, an events log, one `pkg/poll` driving all three panes, per-pane loading |
  | `remotedata/` | data too large for one request, one `pkg/tab` tab per shape (rule 34): `records` (Seekable table), `events` (Seekable, Growing eventlog, live and finished), `anchored` (search_after), `podlogs` (Streamed) |
  | `processes/` | running commands three ways from one grouped menu — `runner.Capture` into a searchable logview, `runner.Run` / `RunWithNotice` handing the terminal over, statusbar notices the console keeps — with the `OutputClosed` guard |
  | `navigation/` | a grouped, filterable `pkg/menu` home whose navigation group opens `stack`, `prescreen`, `drilldown` and `tabs`, and whose other groups exercise the menu itself |
  | `appearance/` | `look` — palette, surface and glyph pickers redrawing the app live beside what each component kind is handed (custom surfaces Ruled and Lipped are defined there) — then tabs for `form`, `textview`, `pane` and `layouts` |

  When something new needs showing, add it to the showcase whose subject it
  belongs to rather than a new example.

  A showcase screen's own tests (`examples/workbench/workbench_test.go`)
  assert what its package comment promises, so a showcase that quietly stops
  showing something fails rather than reading as a broken feature.
- **Closest examples first:** `examples/navigation/stack/stack.go` for nav + data
  flow, `examples/appearance/layouts/layouts.go` for layout primitives across
  five sub-screens. Copy one and strip what you don't need.
- **Launcher pattern:** `examples/launcher/main.go` shows how to compose
  multiple screens into a single app — a filterable menu pushing the
  selected example onto the stack.
- **Package overview:** `go doc ./pkg/<name>` prints the package doc
  comment + every exported symbol's signature and doc.
- **Full config surface:** `go doc ./pkg/<name>.Options`.
- **Color vocabulary:** `pkg/palette/palette.go` — field comments on the
  `Palette` struct name every semantic slot; `theme.Theme` embeds it.
- **Palette and surface:** an app offers `Options.Palettes` and
  `Options.Surfaces` (default `[surface.Filled]`), cycled by `ThemeKey`
  and `SurfaceKey`; the shell composes the pair with `theme.Compose` and
  hands the result to `SetTheme`. `app.New` picks where each starts from
  (1) `Options.PaletteEnvVar` / `SurfaceEnvVar`, (2)
  `~/.config/tuilib/config.yaml`'s `palette:` (or the old `theme:`) and
  `surface:`, (3) the first entry. Set `Options.SkipConfig = true` to
  disable this (tests, or apps pinned to one look). Config is opt-in: the
  library never writes the file. Unknown names fall through silently;
  malformed YAML surfaces only via `config.Load` directly. Outside the
  shell, `theme.New(p)` is a palette drawn Filled. See `docs/surfaces.md`.
- **User config in general:** `pkg/config` owns the YAML file shape
  (`Config`, `Path`, `Load`, `LoadFrom`). Cross-component knobs go here
  as fields on `Config`. Other packages should import `pkg/config`
  (not `pkg/theme`) when they grow their own user-tunable defaults.
  Today it carries `palette:` (and its old name `theme:`), `surface:`,
  `block_glyphs:` and `double_click_ms:`.
- **Geometry:** `pkg/geom` is a leaf holding `Rect{X,Y,W,H,Gen}` plus
  `Contains` / `Hit` / `Fresh` / `Inset` / `CenterIn`, and the
  render-generation counter (`NextGen`, `Gen`). Both `pkg/layout` and
  every component depend on it; it depends on nothing in tuilib, which
  is why it exists as its own package rather than living in `layout`.
  `CenterIn` mirrors `lipgloss.Place`'s centering exactly, so a
  component that draws itself centered can hit-test where it landed.
- **Filter grammar:** `pkg/query` is the second leaf — `Term`, `Parse`,
  `ColumnByPrefix`, `Match`/`MatchAll`, plus the completion half
  (`Distinct`, `ActiveTerm`, `Candidates`, `Complete`). It owns the
  "bare substring / `key:value` column scope / `~regex`" syntax
  `pkg/table`'s filter bar exposes, and it imports nothing from tuilib
  for the same reason `pkg/geom` doesn't: the component that applies a
  filter to rows it holds and a coordinator that turns the same filter
  into a remote request need the identical parse, and neither should
  import the other to get it. `Term.Title` carries the resolved column
  title (not the prefix the user typed) so a scoped term maps onto a
  query parameter directly. A scoped term can compare instead of contain —
  `name=x`, `status!=done`, `year>1950`, `>=`, `<`, `<=` — and `Term.Op`
  says which (`OpContains` is the zero value, so existing callers read
  every term as before). `MatchAll` applies the op to rows held locally —
  numerically when both sides parse as numbers — so local and remote
  filtering agree on meaning; a remote coordinator maps `Op` to its own
  parameter and reads the value as typed from `Term.Text` (`Value` is
  lowercased). Bare terms take no op. `Parse` never fails — an
  unresolvable key, a missing value or an uncompilable regex degrades to a
  literal substring, so the filter bar never refuses input. Feeding `Distinct` values scraped from one
  page of a paged source produces completions that are *wrong* rather
  than merely incomplete; a remote caller should pass facet values
  instead.
- **Eventlog component:** `pkg/eventlog` shows Events and Lines from a
  paged source (rule 34). Items (`Key`, `Lines`, `Data`, `Hole`) are the
  unit: a multi-line event is a block, one with no output draws a dim
  `· no output` line (so the gutter never skips a number), the
  cursor moves by item. Seekable data arrives through `SetPage` and
  merges into one range; `Options.Anchored` makes it a span grown with
  `Append` / `Prepend` (keys are cursors; `Edges()` gives them back). It
  shares `internal/remoteview` with `pkg/table` — stale dimming, the
  border suffix, Loading before the first answer, `✗ failed` — and adds
  follow (`SetGrowing`, `↓ N new`), a brief highlight on the line
  numbers of items that just loaded beside ones already on screen — a
  page reached by scrolling or a search, new items while following, or
  what arrived while you were away when `G` brings you back; a load that
  replaces everything marks nothing (`NewFor`, default 2s) — search that jumps (`/`, `n`/`N` locally, then `FindMsg`; a
  remote hit lands only once its line is loaded, and presses while it is
  on the way are answered by that landing, not queued past it), a filter
  that narrows (`f`, `QueryChangedMsg`), and `ActivatedMsg` for an
  inspector. A gutter
  down the left gives the reader something fixed to measure the cursor
  against: `Item.Mark` when set (a counter, a timestamp — what you'd
  quote), else the position for Seekable data, else nothing, since
  Anchored data has no positions (`NoGutter` hides it). A timestamp mark
  is always the source's own (`@timestamp`, the kubelet's line time),
  never the client's fetch time; when the line text already carries the
  application's timestamp, leave `Mark` empty rather than show two. `logview` has
  the opt-in counterpart, `Options.LineNumbers`, which skips marker
  lines. See `examples/remotedata/events` and `theme.Eventlog()`.
- **Resuming a coarse-timestamp stream:** `pkg/resume` is stern's
  algorithm for pod logs with no I/O — `Observe`, `Resume` → `(since,
  skip)`, `Drop`, `Reconnected`, and `OlderCut` / `ObserveOlder` for
  "load older" merged with `logview.Prepend`. Mark reconnects and
  restarts with `logview.AppendMarker`.
- **Binding a view to a remote source:** `pkg/remote` is where to start.
  `NewEventlog(opts, shape)` and `NewTable(opts, shape)` embed their
  component (its whole surface is promoted) and own a source; `shape` is
  `Seekable[T]{Page, Find}` or `Anchored[T]{Edge, Find}` — synchronous
  functions over typed requests (`Window`, `Edge`, `Find`, each carrying
  the committed `Filter`), run off the UI goroutine under a context the
  binding cancels when superseded. The screen calls `Init`, forwards
  `Update`, and swaps themes with `Restyle`; `SetGrowing` and `Refresh`
  are the only other verbs, plus `SetAnchor` for Anchored data, which
  starts wherever `Anchored.Anchor` says (`source.Newest()` by default,
  `Oldest()`, or `At(cursor)`, which lands on that item). `pkg/source`, `pkg/table` and `pkg/eventlog`
  stay public for anything it doesn't cover.
- **Large remote data in general:** `docs/remote-data.md` classifies each
  source we build TUIs for (Prefect, AWX, Elasticsearch, pod logs, generic
  REST) and names the component and paging mode for it. See rule 34.
- **Remote paging:** `pkg/source` is the coordinator between "the user
  scrolled here" and "ask the server for that range" — `Query`,
  `RequestMsg`, `Page`, and a `Model` that owns the held window, the
  logical total, and a generation per request. `ByOffset` (default)
  addresses rows numerically and can jump anywhere; `ByCursor` walks an
  opaque continuation token forward only, accumulating into one growing
  window at offset 0. `Options.PageSize` sets the window size requests
  align to (so scrolling within a page asks for nothing); `Prefetch`
  pulls extra pages ahead of the screen to hide the placeholder flash at
  boundaries; `ViewportDelay` makes scrolling ask once it settles.
  Each request carries a `Ctx` cancelled when it is superseded
  (`Options.Context` is the parent, `Cancel()` stops everything), and
  `Page.Err` reports a failed fetch through the same `Deliver`. The query
  history leaves as `QueryAnsweredMsg` / `QueryFailedMsg` /
  `QueryCancelledMsg`, which `pkg/app` writes to the output console —
  prefixed with `Options.Name` when set, so two sources on one screen
  can be told apart ("books: filter x → answered in 1.2s"). It
  imports `pkg/query` (and `internal/tick` for its timers) and nothing
  else from tuilib —
  deliberately not `pkg/table`, so the dependency points one way and the
  screen does the translating. See rule 29 and `examples/remotedata/records`.
- **Focus composition:** `pkg/focus` is `Group` (ordered focusables,
  cycling, click grants), the `Focusable` interface every component
  satisfies, and the optional `Capturer` that answers rule 5. Components
  identify themselves in focus requests by `Token` rather than by
  pointer — bubbletea's value receiver on `Update` means a component
  cannot name its own address. See rule 27 and `examples/workbench`.
- **Mouse:** `pkg/mouse` is the `Msg` components actually handle
  (bubbletea's event plus a resolved `Clicks` count) and the `Tracker`
  that counts rapid repeat presses in the same cell. The app shell owns
  one tracker, so no component carries mouse state or a threshold. See
  rule 28 and `examples/workbench`; run the launcher to try it, since
  `app.Options.Mouse` is set there for the whole suite.
- **Help footer + key overlay:** the statusbar's left slot shows a
  `? help` affordance (and, with `app.Options.HelpVerbose`, as many of
  the active screen's `Help()` bindings as fit inline before it).
  Pressing `?` — configurable via `app.Options.HelpKey`, and clickable —
  opens `help.Overlay`: a bordered modal listing every binding the
  screen exposes, **grouped into sections**, scrollable, and searchable
  (`/`, on by default; `app.Options.DisableHelpSearch` turns it off).
  Esc, `q`, `?` again, or a click outside close it.

  The grouping is where the value is, and it is **by function, not by
  owner** (rule 10): Navigate, Scroll, Sort, Filter, Select. The shell
  writes a **Global** group itself — quit or esc-back depending on stack
  depth, theme, suspend, and the opt-in output and actions keys a screen
  has no reason to know about — then each component contributes its own
  groups, qualified by pane ("files · Navigate") only when more than one
  pane is on screen. `help.Suppress` drops from a screen's groups
  anything the shell's globals already claim, so a screen that lists `q`
  and `t` in its own `Help()` is not punished for it; repeats *across*
  panes are kept, because two panes binding `↑/k` are two different
  verbs, not one duplicate.

  The list runs top to bottom in one column and scrolls when it
  overflows, so a group keeps a fixed place instead of moving between
  columns as the terminal changes width.
  A screen that doesn't implement `help.Sectioned` still works: it gets
  one group titled with its own name, which is the flat list the footer
  would have shown.

  The affordance is the source of truth for whether `?` does anything:
  no affordance, no overlay. Screens contribute by returning the right
  bindings from `Help()` (rule 10) and, when they have more than one
  component, by grouping them. See `pkg/help` for both renderers and
  `pkg/app` for the wiring.
- **Statusbar messages from a screen:** `app.Info(s)` / `app.Error(s)` /
  `app.ClearStatus()` return `tea.Cmd`s that the shell intercepts and
  paints into the statusbar's center slot. Auto-clears on the next
  `tea.KeyMsg`. See `examples/workbench` and rule 20.
- **Confirm modal:** `pkg/confirm` is a yes/no dialog meant to live in a
  ZStack overlay. Resolves via `confirm.ConfirmedMsg` / `confirm.CancelledMsg`
  as `tea.Cmd`s the parent matches in its own `Update`. See
  `examples/workbench` and rule 22.
- **Alert modal:** `pkg/alert` is the acknowledgement counterpart to
  confirm — a single OK button, `alert.DismissedMsg` result, identical
  hosting pattern. Override `ActiveColor` with `t.ErrorBG` for an
  error-tinted look. Use it for "stop and acknowledge" feedback; prefer
  `app.Info` / `app.Error` for passive notices. See `examples/workbench`
  and rule 23.
- **Atomic screen swap:** `screen.Replace(s)` swaps the active top of the
  stack in one tick. Use it for "fresh instance of this view" (reset
  filter, reset scroll, refetch from scratch) — pop+push flickers and
  fires `OnEnter` on the parent below, which is wrong for a self-refresh.
  Pass the new screen with its theme already applied, same as Push.
- **List nav keys:** `pkg/list` handles `↑↓`/`j`/`k` per row, `g`/`G` for
  jump-to-top/bottom, and `ctrl+u`/`ctrl+d` for half-page jumps. Half-page
  is half the pane's `VisibleRows()` (floor 1) so it always moves at least
  one row even on tiny panes. The keys are gated on `Filtering()`, so
  typing `G` into the filter doesn't trigger the jump. Long rows scroll
  horizontally with `←→` / `h` / `l` when `HScrollbar` is enabled (default
  via `theme.List()`).
- **Multi-select (marking):** `pkg/list/mark.go`, `pkg/table/mark.go` and
  `pkg/tree/mark.go` —
  `Options.Markable`, `space` / `A`, `Marks` / `SetMarks` /
  `ClearMarks` / `MarkCount`, and `Selection` / `SelectionLabel`, which
  are the two a screen actually calls. Held by key, so marks survive a
  filter, a keyed swap and a theme rebuild; inert on anonymous data and
  under `SetWindow`. The contract is asserted once across both components
  in `internal/componenttest/marking_test.go` rather than in any one
  package, for the reason the "don't test shared behaviour in one
  component's package" anti-pattern gives. See rule 32,
  `examples/workbench`, and `docs/actions.md` decisions 19-20.
- **Keyed items / rows:** `pkg/list` (`SetKeyedItems` + `KeyedItem{Key,
  Display}` + `SelectedKey`) and `pkg/table` (`SetKeyedRows` +
  `KeyedRow{Key, Cells}` + `SelectedKey`) are the auto-refresh primitive.
  When the data backing a list/table changes over time, swap rows via
  the keyed setter so the cursor snaps to the same Key after the swap;
  the previous-cursor index is the fallback only when the key is gone.
  `SetItems`/`SetRows` clear any keys, so reach for the keyed variant
  consistently across a screen — mixing them resets the keys mid-flight.
  Pair with `pkg/poll` for the cadence; see `examples/liveops`.
- **Table component:** `pkg/table` is the cursor-driven tabular companion
  to `pkg/list`. `Column{Title, Width, Align, Sortable, Less, Flex,
  MaxWidth}` declares the layout; rows are `[]string` cells. The
  header pins to the top of the body (it does not scroll out as the
  cursor moves down) but scrolls horizontally with the body so column
  titles stay aligned with their data. Cell truncation is ANSI-aware
  via `x/ansi.Cut`, so `Width` is the visible cell width. Sizing
  modes: `Width > 0, Flex == 0` → fixed; `Width == 0, Flex == 0` →
  content-auto (sized to max of title and any cell value, ANSI
  stripped, floor 4); `Flex > 0` → column absorbs a share of leftover
  inner width by Flex weight after every column's base is accounted
  for (Width acts as a minimum). `MaxWidth` (when > 0) caps any
  column's effective width — when a flex column hits its cap, the
  surplus redistributes to remaining uncapped flex columns; when all
  flex columns are capped, leftover space stays unused on the right
  edge. Effective widths recompute on
  `SetRows`/`SetKeyedRows`/`SetColumns`/`SetRect`, so flex
  columns reflow on resize and content-auto re-fits when data swaps.
  When the table is narrower than the sum of base widths, flex
  columns don't grow — overflow goes to h-scroll, never to a column
  reflow surprise. Same nav verbs as list (`g`/`G`, `ctrl+u/d`,
  `↑↓`/`j`/`k`), same `Filterable` story (filter matches
  case-insensitively across all cells, with ANSI stripped before
  matching). Filter input is split on whitespace into AND-ed terms; a
  term shaped `key:value` scopes the match to the column whose Title
  case-insensitively starts with `key` (e.g. `region:europe pop:5`).
  Bare terms still match any cell, so existing single-word filters keep
  working. An ambiguous or unknown `key` falls through as a literal
  bare term, which is also how you'd search for a literal colon. A term
  whose value starts with `~` is compiled as a case-insensitive Go regex
  (`~^new`, `region:~^euro`); compile errors fall back to a literal
  substring including the tilde, so the parser never refuses input.
  While the user is mid-typing a `key:val` term, the filter pane's
  bottom-left slot lists the column's distinct values matching `val` so
  they don't have to guess what's there; `tab` completes `val` to the
  longest common prefix of the remaining candidates (regex terms skip
  the hint — enumerating regex matches isn't useful). Same `SetLoading`
  / `SetTheme` ergonomics. Set
  `Column.Sortable = true` to opt a column into sort: `[`/`]` step the
  active sort column among Sortable columns and `s` toggles direction
  (asc/desc indicator ▲/▼ renders after the active column's title).
  Default comparator is case-insensitive on the ANSI-stripped text;
  override with `Column.Less func(a, b string) bool` for numeric, date,
  or unit-aware columns ("8.3M") — see `healthLess` in `examples/workbench`.
  The sort comes back with everything else in `State()`/`Restore` across
  a `SetTheme` rebuild (rule 4). For
  colored cells inside a row, prefer `pkg/ansi.CellColor` over
  `lipgloss.Render` so the selected-row background passes through
  unbroken (rule 19). Internal separators are configurable via
  `Options.Borders{Vertical, HeaderRule}` — both fields are pre-styled
  glyph strings (use `pkg/ansi.CellColor` so the selected-row bg passes
  through). `Vertical` replaces the inter-column space with `" <glyph> "`;
  `HeaderRule` repeats its first visible rune as a horizontal rule
  between header and data rows. `theme.Table()` ships with subdued
  light-line defaults (`│` and `─` in palette index 240); override per
  screen for a different glyph or color, or set fields to `""` to
  disable. `Options.FilterMode` / `Options.SortMode` decide who answers
  the filter and the sort: the defaults (`FilterLocal` / `SortLocal`)
  keep today's behavior, while `FilterRemote` / `SortRemote` make the
  table display its rows exactly as given and emit `QueryChangedMsg`
  instead. The two are independent — sort remotely while filtering the
  page you hold, or the reverse. The message carries the raw text, the
  parsed `[]query.Term` (each scoped term already resolved to its column
  Title, so `?region=europe` needs no lookup), and the active sort;
  `Query()` returns the same value on demand, which is how the first
  fetch runs through the same path as every later change. Filters report
  on **commit** — enter, esc, or losing focus — never per keystroke, and
  tab completion is silent because it edits a term rather than
  submitting one. `SetDistinct(col, values)` feeds completion candidates
  from a facet endpoint, since remote mode deliberately stops scraping
  them from resident rows. `SetWindow(rows, offset, total, answered)`
  makes the table sparse: it holds the logical indices `[offset, offset+len(rows))`
  of a set `total` rows long, while the cursor, the scrollbar and the
  counters all work against `total`. Pass `total < 0` when the source
  can't say (cursor-paginated APIs) — the counter then reads `20+` and
  grows as pages land. Indices outside the window render as
  `Options.Placeholder` (default `·`) and report `ok=false` from
  `Selected`, so scrolling ahead of the data shows filler instead of
  wrong rows and a screen cannot act on one it never received. The cursor
  is a logical index and does not move when a window of the same query
  arrives, so scrolling to row 800 and waiting leaves you on row 800.
  `answered` names the query the window answers; while it differs from
  the committed one the rows are stale (dimmed, with a border suffix),
  and `SetFailed` marks the committed query failed — see rule 29.
  `SortDebounce` stages remote sorts until input goes quiet.
  `Window()` reports `(offset, count, total)`; `ViewportChangedMsg`
  reports the logical range on screen, which is the signal to fetch.
  `SetRows` / `SetKeyedRows` leave windowed mode, and under a remote mode
  count as the answer to the committed query. See
  `examples/workbench` and `theme.Table()`.
- **Menu component:** `pkg/menu` is a grouped, filterable list of things to
  open. Group headers, `[`/`]` jumps and `ChosenMsg` are described in rule 36.
  Its group layout is `internal/grouping`, which the action menu shares, so
  a change to the header rules belongs there and nowhere else. Don't confuse
  it with `pkg/action`'s `Menu`, the popup over a screen's verbs. See
  `examples/navigation` and `theme.Menu()`.
- **TextView component:** `pkg/textview` is the read-static-text
  counterpart to `pkg/logview`. Feed it a document via `Options.Content`
  (or `SetContent(s)` at runtime — replaces + resets scroll to top).
  `Wrap` (default true) word-wraps against the pane's inner width via
  ANSI-aware `x/ansi.Wrap`; toggle at runtime with `w`. When wrap is
  off, the pane's built-in truncation + horizontal scroll takes over
  (rule 18). `Searchable=true` embeds the same filter pattern as
  logview: `/` focuses, typing highlights case-insensitive substring
  matches, enter blurs (query stays for `n`/`N` stepping), esc clears.
  No follow, no filter mode, no `MaxLines` — for the streaming case
  reach for `pkg/logview`. Same nav vocabulary as list/table/logview
  (`g`/`G` bounds, `ctrl+u`/`ctrl+d` half-page, `↑↓`/`j`/`k` line —
  rule 25). Content, wrap, search and scroll come back across a
  `SetTheme` rebuild with `State()`/`Restore` (rule 4). See `examples/appearance/textview` and `theme.TextView()`.
- **Inspector component:** `pkg/inspector` is a two-column label/value
  viewer for structured records — k8s manifests, REST responses, Prefect
  run details. `Field{Label, Value, Children}` composes fields by
  value; nested objects/arrays render below their parent with indent +
  ▸/▾ expand glyphs. Sibling labels at the same parent auto-align so
  key:value rows read in a clean column. `inspector.FromMap` /
  `inspector.FromAny` convert `json.Unmarshal` output
  (`map[string]any` / `[]any` / scalars) into `[]Field` so REST and
  kubectl-style payloads land directly without a hand-written
  converter. Same nav verbs as `pkg/tree` (`g`/`G`, `ctrl+u`/`ctrl+d`,
  `↑↓`/`j`/`k`, `space` to toggle the cursor row, `E`/`C` to
  expand/collapse all — arrows + hjkl are reserved for scroll per
  rule 25), same `Filterable` story (`/` searches both Label and Value;
  `\` toggles filter mode that hides non-matching subtrees while
  keeping ancestors visible; `n`/`N` step matches). `SetFields` swaps
  the record while preserving expansion state by row path and pinning
  the cursor to its previous path when it survives the swap — the
  primitive that auto-refresh will lean on. Carry it across a `SetTheme`
  rebuild with `State()`/`Restore` (rule 4). See `examples/workbench` and
  `theme.Inspector()`.
- **Inline metrics:** `pkg/metrics` is a small set of cell-fitting renderers
  for the monitoring shape — `Badge(ok, warn, down)` for status-count
  summaries ("12✓ 3⚠ 1✗"), `Ratio(done, total)` for severity-colored
  "N/M" indicators ("6/6" green, "3/4" yellow, "0/4" red), `Bar(value,
  max, width)` for fixed-width progress bars, `Spark(values, width)` for
  8-step block sparklines that resample to fit. All four return ANSI
  foreground-only strings via `pkg/ansi.CellColor`, so embedding them in
  a `pkg/table` cell keeps the selected-row background intact (rule 19).
  The package is rendering-only — callers own any history buffer (e.g.
  for `Spark`, append each tick's value and trim to a fixed window). For
  non-severity colorization (e.g. CPU usage that should always be blue
  when low and only flush red at saturation), use `BarStyled` /
  `SparkStyled` with an explicit ANSI palette index. See
  `examples/liveops` and rule 24 (auto-refresh).
- **Row activity:** `pkg/activity` is the per-row spinner and status label.
  A `Set` holds one map of observed state, replaced wholesale by each
  observation, plus the claims operations make (`Dispatch` / `Done`, with a
  `Mode`), and a read clock (`BeginRead` / `Accept`) that orders reads against
  acknowledgements. `Busy` / `Settled` build predicates; `Render` / `Badge`
  draw; `Adopt` carries state across a rebuild; `UnobservedMsg` reports work
  no read saw. A leaf package — nothing from tuilib — that emits no escapes of
  its own. `pkg/table`, `pkg/list` and `pkg/tree` wrap it with one surface
  (`BusyWhen`, `Revision`, `Dispatch`, `Done`, `BeginRead`, `ApplyRead`,
  `ReadsFailing`); a screen rarely touches a `Set` directly. See rule 33 and
  `docs/activity-v2.md`.
- **Poll component:** `pkg/poll` is a thin interval ticker for screens
  that auto-refresh remote state. Construct with `poll.New(poll.Options
  {Interval: d})`, batch `m.poll.Init()` into the screen's Init, and
  forward every `tea.Msg` to `m.poll.Update`. When the interval elapses
  the model emits `poll.RefreshMsg` (and re-arms the next tick); your
  screen matches that and runs the fetch, then calls `MarkRefreshed()`
  once the data lands so `LastRefresh()` reflects only successful
  refreshes. `Pause`/`Resume`/`SetInterval`/`Refresh` all return
  `tea.Cmd`s, and any in-flight tick from the prior cadence is dropped on
  arrival — your screen never sees a stale RefreshMsg. Every scheduled
  tick carries a serial number and the Model honours only the one it most
  recently issued, so a tick delivered twice advances the schedule once.
  That guard matters because `Update` re-arms on every tick it accepts:
  without it, one duplicate delivery would arm two successors and the
  chain would double every interval until the screen fetched
  continuously. Duplicate delivery is easy to write — `Update` called
  twice in a pass, or one screen instance in the message path twice,
  which rule 6's fan-out makes reachable — so it is guarded here rather
  than left to every caller. Pair with the keyed-row APIs on `pkg/list` /
  `pkg/table` (or path-keyed `SetFields` on `pkg/inspector`) so cursor
  + expansion state survive every swap. See `examples/liveops` and
  rule 24.
- **Output console:** `pkg/output` is the app-wide log — `Record` (one
  flat line's worth of structure: time, level, source, text, head/body,
  stderr, run id), `Buffer` (the ring, the unread accounting, the
  in-flight run registry), and `Screen` (a logview over the buffer with
  clear / kill / export). Turn it on with `app.Options.OutputKey`; there
  is no default key, because the shell claiming a letter takes it from
  every component in every downstream app.

  Two things about it are worth knowing before reading the code. Records
  are rendered at view time rather than stored pre-rendered, so a theme
  swap re-colors the whole log instead of leaving a stratigraphy of old
  palettes (rule 4). And trimming is event-aware: whole events go off the
  front, so a surviving body line always still has the head naming the
  command it came from — which is what makes logview's filter mode usable
  on it.

  Options come from `output.OptionsFrom(t)` rather than a `theme.Output()`
  method, the one place the library breaks the `th.Component()` convention
  of rule 3. `Screen` implements `screen.Screen`, `pkg/screen` imports
  `pkg/theme` for `SetTheme`, so a `Theme` method returning
  `output.Options` would close an import cycle. Inverting the dependency
  is what keeps the screen in its own package and testable without an app
  shell. See `examples/processes` and rules 14 and 15.
- **Capturing subprocesses:** `runner.Capture(cmd)` /
  `runner.CaptureWith(runner.CaptureOptions{Cmd, Label})` run a
  subprocess without suspending the TUI, posting `CaptureStarted`, a
  `CapturedLine` per line, then one `Captured`. `runner.Next(msg)` asks
  for the next message and `runner.Kill(started)` stops the process — the
  app shell does both for you, and forwards every message to the active
  screen besides. `pkg/runner` imports nothing from tuilib, so these
  messages are deliberately neutral: `pkg/app` is what turns them into log
  records, because the log format, the source attribution and the
  read-marker are shell knowledge. See rule 15.

- **Knowledge bundle:** `kb/`, generated from this repo; see "Generated files
  and checks" at the top. The authored prose is in `scripts/kb/concepts.yaml`.

When in doubt: read the nearest example and copy its structure. The
examples are maintained as the source of truth for idiomatic composition.
