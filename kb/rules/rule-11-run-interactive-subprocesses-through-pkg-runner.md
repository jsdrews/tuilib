---
type: Library Rule
title: 'Rule 11: Run interactive subprocesses through `pkg/runner`'
description: Run interactive subprocesses through `pkg/runner`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-11-run-interactive-subprocesses-through-pkg-runner-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/11-run-interactive-subprocesses-through-pkg-runner.md
  title: 'tuilib: .agents/rules/11-run-interactive-subprocesses-through-pkg-runner.md @ v0.50.0'
---

# Rule 11: Run interactive subprocesses through `pkg/runner`

For editors,
pagers, full-screen TUIs, or any command that needs the terminal
(`$EDITOR`, `less`, `htop`, `ssh`), call `runner.Run(*exec.Cmd)` from
your screen's `Update`. It suspends the alt-screen, hands the TTY to
the subprocess (with `Stdin/Stdout/Stderr` and `LINES`/`COLUMNS` env
pre-populated), and posts a `runner.Result` back when the subprocess
exits. Don't call `tea.ExecProcess` directly — the wrapper handles
fallback plumbing for terminals that miss the post-resume SIGWINCH.

Handing the terminal over also drops mouse reporting, and bubbletea's
`RestoreTerminal` does not restore it — it knows about the alt screen,
bracketed paste and focus reporting, but has no notion of mouse state.
The app shell re-enables it on `runner.Result` *and* on
`tea.ResumeMsg`, so neither a subprocess nor a ctrl+z suspend leaves
the TUI mouse-dead. An app driving `tea.ExecProcess` or `tea.Suspend`
outside the shell has to do that for itself.

Suspend is a shell-owned global key like `q` and `t`
(`app.Options.SuspendKey`, default ctrl+z, off via
`DisableSuspend`). Bubbletea does not bind it: it delivers ctrl+z as
an ordinary key and waits for the app to ask, so without the shell
the key does nothing. It is suppressed while a screen is capturing
keys — suspending mid-filter would strand the query — and ignored on
Windows, where bubbletea has no suspend support.

From [.agents/rules/11-run-interactive-subprocesses-through-pkg-runner.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/11-run-interactive-subprocesses-through-pkg-runner.md).
