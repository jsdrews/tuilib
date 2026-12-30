---
type: Anti-pattern
title: Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance
description: Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.50.0'
---

# Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance

**Don't hand-roll the `io.Pipe` + goroutine + `bufio.Scanner` dance.**
`runner.Capture` is that pattern, moved out of an example and into the
library, with the app shell already chaining the reads. Rolling it again
per command gets you a second subprocess pipeline that the console can't
see, and a kill that signals the shell while the compiler under it keeps
writing into a pipe nobody reads.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
