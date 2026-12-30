# Anti-patterns

Things not to do in a tuilib app or in tuilib itself, each with why.

- **Don't assume a one-cell border.** A filled surface's edge is deeper
  (Elevated takes a row above and two below, for its text row and shadow),
  so `width-2`, `Y+1` and `height-2` put content in the wrong place and
  clicks on the wrong row under every surface but Outlined. Ask the pane:
  `ContentRect()` for the content, `InnerRect()` for the header row,
  `Insets()` for the edge on each side.
- **Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`.**
  The shell owns them, including theme-swap rebuilds and re-placing them
  on resize. It also owns mouse: enabling reporting, resolving double
  clicks, and routing clicks on its own chrome (crumbs, the `? help`
  affordance). The only reason to skip it is if you need something the
  shell's shape doesn't support.
- **Don't write `m.h - 2` / `m.h - 5` math inside a screen's `Layout()`.**
  Use `Fixed`/`Flex` siblings. The body gets whatever's left; it doesn't
  need to know about sibling sizes.
- **Don't set `Width`/`Height` on a component you're wrapping in
  `layout.Sized`.** The engine will overwrite it — passing literal sizes
  just misleads the reader.
- **Don't handle `q`, `t`, or esc-pop inside a screen** when running under
  `pkg/app`. The shell routes those. Return them from `Help()` so they
  appear in the hints, but don't re-implement them.
- **Don't validate a form outside the form.** `pkg/form` owns it:
  `TextOptions.Required` for emptiness, `Validate func(any) error` on any
  field for everything else, and `SelectOptions.RequirePick` for "must be
  chosen deliberately" (a select always has a cursor, so required means
  something different there). Required is checked first, so a blank field
  reports "required" rather than whatever a format rule makes of `""`.
  Validation runs **on submit**, then live for fields already flagged —
  nothing nags mid-typing, but a correction is acknowledged at once. An
  invalid submit is *refused*: no `SubmittedMsg`, focus moves to the first
  offender, and `InvalidMsg{Keys}` lets the screen react optionally. A
  screen can therefore never act on bad data by forgetting to check.
  Errors render on the field's own label row (the label tinted, the
  message right-aligned) so nothing reflows — layout must not shift while
  the user is correcting it. Required fields carry a `*` on their label,
  which is a standing property distinct from the tint, which is a
  complaint. A wizard validates each step as the user leaves it, and every
  step again on submit. Cross-field rules (password confirmation, date
  ranges) are not supported: they have no field to attach to.
- **Don't instantiate `textinput.New()` directly.** Use `input.Model` for a
  bare bordered text field, `filter.Model` for the "/-to-focus, enter-commits"
  pattern, or `list.Model` with `Filterable=true` for a filtered list.
- **Don't double-wrap a component in another `pane.Pane`.** Every
  interactive component already owns one. If you find yourself writing
  `pane.New(…).SetContent(list.View())`, set the component's `Title` instead
  and place it directly via `layout.Sized(&c)`.
- **Don't render a label line above an input/toggle/list/filter.** The
  component's `Title` field renders the label on the border itself. The old
  inline-label pattern is gone.
- **Don't use `bubbles/table` directly.** Use `pkg/table` — it owns the
  pane, has ANSI-aware cell truncation (so `Column.Width` is the visible
  width, no escape-byte padding), pins the header at line 0 while still
  scrolling horizontally with the body, and mirrors `pkg/list`'s
  ergonomics (cursor, filterable, `g`/`G`/`ctrl+u/d` nav, `SetLoading`,
  `SetTheme`-friendly setters). See `examples/workbench`.
- **Don't roll your own confirm modal.** `pkg/confirm` already handles
  selection movement, y/n/esc shortcuts, message-driven results, and
  theme-aware styling. Hand-rolling a `pane.Pane` + `toggle.Model` +
  ZStack tree skips theme swap robustness and the typed result messages
  the rest of the codebase expects.
- **Don't roll your own alert modal.** `pkg/alert` covers the
  acknowledgement case (single OK button, `DismissedMsg`); use it for
  blocking errors and notices. For passive feedback prefer
  `app.Info` / `app.Error` (rule 20) — modals break flow, statusbar
  doesn't.
- **Don't roll your own log viewer.** Use `pkg/logview` for any append-
  mostly text stream that needs search / jump / filter / auto-follow.
  Wrapping `viewport.Model` directly skips the search highlight, current-
  line indicator, and `MaxLines` cap that logview already gets right.
- **Don't use `pkg/logview` for static text.** Reach for `pkg/textview`
  when the payload is a document rather than a stream — a rendered
  README, a diff, a kubectl describe, an API response body. textview
  drops logview's streaming machinery (follow / filter mode / MaxLines)
  and keeps only what read-static-text needs: scroll + search + wrap
  toggle. `SetContent(s)` replaces the buffer and resets scroll to the
  top. Same key vocabulary (`/` search, `n`/`N` step, `g`/`G` bounds,
  `w` toggles wrap) so users don't relearn per component.
- **Don't roll your own tree viewer.** Use `pkg/tree` for any
  hierarchical data the user needs to expand/collapse and search. Provide
  a `Node` (Label + Children) over your own data shape — don't force
  tuilib's structs into your domain model. Pre-flattening into a list +
  manual indentation strings re-implements expand/collapse + filter-with-
  ancestors badly.
- **Don't call `tea.ExecProcess` directly for subprocesses.** Use
  `runner.Run(*exec.Cmd)` — it sets `Stdin/Stdout/Stderr` + `LINES`/
  `COLUMNS` and returns a typed `runner.Result` your `Update` can match
  on. Bypassing it loses those defenses and the consistent result type.
- **Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance.**
  `runner.Capture` is that pattern, moved out of an example and into the
  library, with the app shell already chaining the reads. Rolling it again
  per command gets you a second subprocess pipeline that the console can't
  see, and a kill that signals the shell while the compiler under it keeps
  writing into a pipe nobody reads.
- **Don't use the statusbar as a log.** Its center slot is one truncated
  line and it is wiped by the next `tea.KeyMsg`. If the user might want to
  read it twice, it belongs in `pkg/output` — `app.ErrorDetail` for a
  summary plus a body, `app.ErrorOf` for a `%w` chain. Cramming a stack
  trace into `app.Error` produces exactly the sliver-of-footer problem the
  console exists to fix.
- **Don't paginate by swapping `SetRows` per page.** That is a page
  control bolted onto a component that already scrolls: two navigation
  models, `n`/`p` colliding with keys rule 25 reserves, and a cursor that
  resets to the top on every page. `SetWindow` makes scrolling *be* the
  pagination — the wire protocol stays offset/limit, but the user just
  scrolls and windows arrive under them. Discrete pages are the special
  case (a window that never prefetches), not the default.
- **Don't read a placeholder row as data.** Under `SetWindow`, `Selected`
  returns `ok=false` for an index the window doesn't hold, and
  double-click emits no `ActivatedMsg` there — check the bool rather than
  indexing the row, or a drilldown will happily open `·`. `RowFocusedMsg`
  reports `Empty` for the same reason: nothing is focused until the row
  actually arrives.
- **Don't give a windowed table content-auto column widths.** Widths are
  computed from the resident window, so every swap reflows the columns
  under the user. Use fixed `Width` or `Flex` when the rows are paged in.
- **Don't scrape filter completions from a remote table's rows.** Under
  `FilterRemote` the rows on screen are one page of a larger set, so
  values scraped from them complete to answers that are *wrong*, not
  merely incomplete — the user tabs to `region:eu` and gets `europe`
  because that page happened to hold no `eu-west`. The table stops
  scraping in remote mode for exactly this reason; feed `SetDistinct`
  from whatever the source can actually enumerate, or accept no hints.
- **Don't emit a query per keystroke.** A remote filter that fires on
  every character is a request storm, and the responses race — the reply
  to `eu` can land after the reply to `euro`. `pkg/table` reports on
  commit, and a screen driving its own filter should debounce or wait
  for enter rather than reacting to every `Value()` change.
- **Don't call `SetLoading` or `SetCursor(0)` in a remote loop.** The
  table decides both from the committed and answered queries: Loading
  only before the first answer, stale rows after that, and the cursor to
  the top when the new answer lands. A screen that blanks the body on
  every commit brings back exactly the wait-in-front-of-a-spinner it
  exists to remove, and resetting the cursor at commit throws the user
  off the stale rows they were reading.
- **Don't drop `Deliver`'s command, or fetch outside `Query.Ctx`.** The
  command is the query history and the follow-up request after a first
  answer; the context is what cancels a superseded request on the wire.
  Without either the screen still works, which is why it is easy to miss:
  the console stays silent and the server keeps answering requests nobody
  is waiting for.
- **Don't let a state-restoration setter look like a user action.**
  `SetSort` / `SetValue` exist so a `SetTheme` rebuild can replay state
  onto a fresh model (rule 4); if they emitted `QueryChangedMsg` every
  theme swap would refetch. They adopt their new state silently — call
  `Query()` yourself when you set a filter or sort programmatically and
  do want it fetched.
- **Don't treat stderr as an error level.** Plenty of well-behaved tools
  write progress there (`go build`, `git`, `curl`), so mapping stderr onto
  `LevelError` leaves the console badge permanently red and the tint stops
  meaning anything. Severity comes from the run's exit status;
  `Record.Stderr` carries the stream distinction on its own.
- **Don't forget the `OutputClosed` guard in `OnEnter`.** A screen that
  fetches on activation will silently refetch every time the user glances
  at the console, because `screen.Pop` fires `OnEnter` either way and
  nothing else distinguishes the two. It is one branch (rule 14) and the
  symptom — an invisible, possibly slow, possibly billable refresh — is
  the kind you find in a bill rather than in a test.
- **Don't leave a streaming buffer uncapped.** `pkg/logview` defaults to
  `DefaultMaxLines = 10000`. Override only when you have a real reason —
  passing `-1` opts out of the cap entirely and makes the buffer grow
  with the stream.
- **Don't pre-wrap content for the pane.** Pane already truncates lines
  to its inner width (so terminal wrap can't break row counting) and
  offers horizontal scroll. Pre-wrapping with `wordwrap.WrapString` or
  manual `\n` insertion just makes content harder to read at narrow
  widths. Pre-wrap only when the content is genuinely paragraph prose.
- **Don't set colors in `Options` literals.** Start from the theme builder.
- **Don't skip state preservation in `SetTheme`.** Take `State()` before
  the rebuild and `Restore` it after (rule 4); forgetting it resets the
  user's cursor, filter, marks and loaded data on every theme swap.
- **Don't write per-component reset codes.** If bar colors drift between
  embedded segments, the fix is usually "make sure every embedded style
  sets the same `Background()`," not a manual `\x1b[0m`.
- **Don't branch on `Marks()` vs. the cursor by hand.** Writing
  `if ks := t.Marks(); len(ks) > 0 { … } else { … }` at every call site is
  easy to get right once and easy to forget the second time, and what a
  forgotten branch does is act on one row when the user marked six.
  `Selection()` is that branch, already written. Reach for `Marks()` only
  when you specifically need "marked, and not the cursor fallback".
- **Don't offer marking on anonymous rows.** `Options.Markable` with
  `SetRows` / `SetItems` renders a gutter the user can click and a `space`
  binding that does nothing, because marks need keys. Either key the data
  (`SetKeyedRows` / `SetKeyedItems`) or leave `Markable` off — a visible
  affordance that silently no-ops reads as a broken component.
- **Don't hand-roll a focus index.** `focus.Group` (rule 27) owns
  cycling, the blur-all-focus-one dance, click-to-focus grants, and
  `IsCapturingKeys` delegation. An int plus an `applyFocus` helper gets
  the first of those right and silently misses the rest — most visibly,
  a clicked component has no way to tell the screen it wants focus.
- **Don't reach for bubblezone or any marker-injection scheme.** Markers
  encode position *inside the rendered string*, and this library rewrites
  strings freely — `pane` truncates with `ansi.Cut`, `table` cuts cells,
  `ZStack` splices three fragments per row. `layout` already computes
  every rect; use it (rule 28). ZStack in particular duplicates any
  escape it carries across the splice, so a marked region on a row
  crossed by a modal registers twice and the wrong copy wins.
- **Don't compute a component's scroll window in two places.** If
  rendering derives the visible range one way and hit-testing derives it
  another, a click resolves to a different row than the one under the
  pointer — and it only shows up once the content is long enough to
  scroll. Extract the decision (`viewStart()`, `elideStart()`) and call
  it from both.
- **Don't scroll a cursor-owning component by moving its viewport.**
  `refresh` re-asserts "the cursor is visible" and `layout.Sized` calls
  `SetRect` — hence `refresh` — on every render, so a viewport moved on
  its own is undone one frame later and the view snaps back to wherever
  the cursor still was. Move the cursor as well: `list`, `table`, `tree`
  and `inspector` all expose `scrollTo(row)`, which sets the cursor *and*
  the window start so the next frame's cursor-visible pass is a no-op.
  The wheel already worked this way (rule 25); the scrollbar had to
  follow.
- **Don't let an event that ends a gesture report a position.** A mouse
  release finishes a scrollbar drag; it does not move anything.
  `pane.HandleScrollbar` returns the *current* offset on release rather
  than zero, because a caller that scrolls to the reported row would
  slam back to the top the instant the button came up.
- **Don't feed `focus.Group` only the keys it cycles on.** It needs
  *every* message (rule 27), because click-to-focus works by a
  `focus.RequestMsg` the clicked component sends back — a screen that
  calls `Group.Update` inside its tab branch alone silently drops those.
  The symptom is nasty: the clicked pane lights up, because the component
  sets its own border directly, while every keystroke keeps going to the
  pane focus never left. Typing into a filter and watching the characters
  appear in a different pane is what this looks like.
- **Don't route mouse events to the focused component only.** Keys go to
  the focused one; mouse goes to *all* of them (rule 6). This is the
  single easiest thing to get wrong when writing a screen, because the
  keyboard version is right there and looks symmetric — it was wrong in
  three shipped examples after the rule was already written down. The
  symptom is misleading: the component under the pointer never receives
  the press, so it can't take focus or release its filter, and it reads
  as a broken component rather than a routing mistake. Documentation did
  not prevent this; `internal/componenttest/screenrouting_test.go` does,
  by driving real screens and asserting a press somewhere lands.
- **Don't test shared behaviour in one component's package.** If
  something must hold for every filterable component, assert it once in
  `internal/componenttest` and run it across all of them. Testing the
  component you just edited proves only that you edited it: the
  click-to-blur behaviour was hand-written for `pkg/list`, rolled out to
  the other five by a script that omitted it, and covered by a test that
  lived in `pkg/list` — so five components shipped broken and the suite
  stayed green.
- **Don't schedule a library timer with `tea.Tick`.** It starts its timer
  when the command is *created*, so running the same command twice blocks
  forever — which is exactly what a test helper that re-runs a batch does.
  Library code schedules through `internal/tick.After`, which starts the
  wait when the command runs. Tests call `tick.Instant(t)` so debounces,
  settles, polls and spinner frames cost nothing, and run commands with
  `internal/cmdtest.Run`, which drops timers from other libraries (bubbles'
  cursor blink) instead of waiting them out. The eventlog suite went from
  21s to 1s on exactly this.
- **Force a colour profile in any test that asserts on styling.**
  Without a TTY lipgloss falls back to the Ascii profile and strips every
  style, so a render comparison silently passes no matter what the code
  does. `lipgloss.SetColorProfile(termenv.TrueColor)` in TestMain.
- **Don't pick the wrong mode for a verb.** A blocking request dispatched as
  `activity.Observed` stops spinning at the first poll, which still reads the
  pre-request status; a fire-and-forget POST dispatched as `activity.Held`
  stops the instant the 202 lands. Ask who knows when the work ends (rule 33).
- **Don't animate a row by re-pushing the rows.** A screen that owns a
  `spinner.Model` and calls `SetKeyedRows` on every tick is fighting whatever
  else writes those rows — usually a `pkg/poll` refresh two seconds away — and
  whichever ran last wins. `pkg/activity` is an overlay on render: the rows are
  pushed when the data changes, and the component animates on top of them.
- **Don't hold a row indicator open past what the data says.** A row spins
  because the last observation reported it busy, and stops because the next one
  didn't. Anything that keeps it moving longer — a grace period so a poll
  "might catch" work the user just dispatched, a hold so an outcome stays
  readable, a damper against a status that keeps changing its mind — is the
  client asserting something the server has not said. Too short does nothing,
  too long lies, and the right number is a poll interval the component does not
  know. If the row genuinely needs to say more than the data says, that is a
  design question for `docs/activity.md`, not a timer.

  `Options.Settle` is the one exception and is not a counterexample: it counts
  *observations that repeated the pre-dispatch value*, so it holds nothing open
  past what the data said — it declines to treat a read that said nothing as
  having said something. It has no duration in it to be too short or too long,
  and it is a ceiling, so the wait always ends.
- **Don't give a row indicator an outcome glyph.** When `running` becomes
  `failed` the cell goes back to rendering the row's own value, which already
  says `failed` in the app's own colours. A `✗` over the top of it is the
  library restating the data less precisely than the data states itself, in a
  vocabulary the app didn't choose.
- **Don't build the indicator into the row cells.** Substituting it in place
  means the next observation runs the predicate against the spinner instead of
  the status — the one way this feature can feed back into its own input.
  `withActivity` copies before writing for exactly this reason; anything that
  decorates rows on the way into `SetKeyedRows` reintroduces it.
- **Don't add a comment explaining what well-named code does.** Component
  doc comments belong at the package and exported-symbol level; inline
  code should be self-describing.
