---
type: Library Rule
title: 'Rule 15: Capture a subprocess with `runner.Capture`, hand it the terminal with `runner.Run`'
description: Capture a subprocess with `runner.Capture`, hand it the terminal with `runner.Run`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-15-capture-a-subprocess-with-runner-capture-hand-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/15-capture-a-subprocess-with-runner-capture-hand.md
  title: 'tuilib: .agents/rules/15-capture-a-subprocess-with-runner-capture-hand.md @ v0.50.0'
---

# Rule 15: Capture a subprocess with `runner.Capture`, hand it the terminal with `runner.Run`

They are counterparts, not modes of each other.
`Run` suspends the TUI and gives away the real TTY — right for `$EDITOR`,
`less`, `htop`, and the reason its output is unrecoverable (the shell
logs the exit status and nothing more). `Capture` pipes stdout/stderr
while the TUI stays live, so the user keeps working while a build runs.
Teeing a full-screen program would be meaningless, which is why one call
cannot serve both.

The sequence is `CaptureStarted`, a `CapturedLine` per line, then one
`Captured`. Under the app shell you don't drive it — the shell chains
the reads and forwards every message on to your screen, so a view that
wants the output on screen *as well as* in the console just matches
`CapturedLine`. Outside the shell, chain it yourself with
`runner.Next(msg)`; a capture nobody drains eventually stalls the
subprocess rather than growing without bound.

Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance any
more — `runner.Capture` is that pattern, moved into the library and
given real OS pipes, process-group kills and a bounded channel.
`examples/processes` matches the three message cases and nothing else:
no plumbing.

From [.agents/rules/15-capture-a-subprocess-with-runner-capture-hand.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/15-capture-a-subprocess-with-runner-capture-hand.md).
