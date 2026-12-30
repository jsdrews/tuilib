---
type: Library Rule
title: 'Rule 14: Verbose output belongs in the console, not the statusbar'
description: Verbose output belongs in the console, not the statusbar
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-14-verbose-output-belongs-in-the-console-not-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/14-verbose-output-belongs-in-the-console-not.md
  title: 'tuilib: .agents/rules/14-verbose-output-belongs-in-the-console-not.md @ v0.50.0'
---

# Rule 14: Verbose output belongs in the console, not the statusbar

The
statusbar's center slot holds one truncated line and `statusbar.Update`
wipes it on the next `tea.KeyMsg`. Anything a user might want to read
twice — a command's stderr, a `%w` chain, an API response body — needs
`pkg/output`, the app-wide console. Set `app.Options.OutputKey` to turn
it on (the whole feature hangs off that one field; there is no default,
because the shell claiming a letter takes it from every component in
every downstream app, which is exactly why `ThemeKey` is opt-in too).

Four things feed it, and the first is free: every `app.Info` /
`app.Error` is captured automatically, so existing call sites become
recoverable with no change. Then `app.InfoDetail(summary, body)` /
`app.ErrorDetail` put the summary on the bar and the body only in the
log; `app.ErrorOf(err)` does that with the unwrapped `%w` chain, one
wrap per line; and `runner.Capture` streams a subprocess into it.

Reading it is a pushed screen (`o`, esc, or the statusbar badge), which
means **the pop carries a sentinel**. `screen.Pop` fires `OnEnter` on
whatever it uncovers, and rule 7 makes `OnEnter` the place to start a
fetch — so a screen that fetches must say it doesn't want this one:

```go
func (s *Screen) OnEnter(result any) tea.Cmd {
    if _, closed := result.(app.OutputClosed); closed {
        return nil   // a glance at the log is not a fresh activation
    }
    return s.fetch()
}
```

The badge counts **events, not lines** — one `Info`, or one whole
capture however many lines it emitted. It tints red from a run's exit
status, never from stderr: plenty of well-behaved tools log progress
there, and folding that into severity leaves the badge permanently red.

There are three ways in: the key, the statusbar badge, and **clicking
the status message itself** — the sliver is a truncated echo of what
the log holds in full, so "show me the rest" is the obvious thing to
want from it, and the colored band it renders as spans the whole
center slot. The message opens but never toggles: the console raises
messages of its own, and clicking one to close the view that produced
it would be backwards.

Opening the console **clears the statusbar message**. The message is a
truncated echo of something the log is about to show in full, so
leaving it up puts a stale sliver under the view that supersedes it.
Closing does not clear, so a notice the console itself raised (the
path `w` reports after an export) survives the trip out.

**Don't list the output key in your screen's `Help()`.** This is the
one global the shell advertises for you, and it would otherwise show
up twice. It is the exception because it is *opt-in* — `q` and `t`
exist in every app, so an author writing a screen already knows to
list them, while the output key exists only where someone set
`OutputKey`. Left to the screens it would be advertised on the one
screen whose author happened to remember. The hint flips to "close
output" while the console is open, since the same key does both.
See `examples/processes` and rule 15.

From [.agents/rules/14-verbose-output-belongs-in-the-console-not.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/14-verbose-output-belongs-in-the-console-not.md).
