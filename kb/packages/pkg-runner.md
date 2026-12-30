---
type: Go Package
title: pkg/runner
description: Package runner runs work from inside a Bubble Tea program, in three shapes that differ in what happens to the terminal and to the output.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/runner
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-runner-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/runner
  title: github.com/jsdrews/tuilib/pkg/runner source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/runner
---

# pkg/runner

Package `github.com/jsdrews/tuilib/pkg/runner`.

## Package documentation

Package runner runs work from inside a Bubble Tea program, in three shapes that
differ in what happens to the terminal and to the output.

  - Run hands the real TTY to a subprocess, suspending the TUI for the duration.
    Right for $EDITOR, less, htop — and the reason its output is unrecoverable,
    since the subprocess owns the screen.
  - Capture runs a subprocess without suspending anything, streaming its stdout
    and stderr back as messages while the TUI stays live.
  - Go does the same for work that is not a subprocess at all — an HTTP call,
    an API request, a file write — streaming whatever the function writes to an
    io.Writer.

Capture and Go emit the identical message sequence, so everything downstream
handles them the same way: the app shell logs both into the output console,
counts each as one event, and offers both in the kill picker. See capture.go and
gofunc.go.

This package imports nothing from tuilib, which is what makes it safe for
anything to depend on. Its messages are deliberately neutral; pkg/app is what
turns them into log records, because the log format and the source attribution
are shell knowledge.

### Run

Run suspends the TUI (releasing the terminal so the subprocess can take over
stdin/stdout/stderr), executes the command, then re-enters the alt-screen once
the subprocess exits.

Use it for editors ($EDITOR), pagers (less, man), full-screen TUIs (htop, k9s),
or one-shot interactive commands (ssh, kubectl exec). For the duration of the
run the TUI is fully suspended — the subprocess owns the terminal.

Usage:

    // dispatch from a screen's Update on some key:
    cmd := exec.Command(os.Getenv("EDITOR"), "/tmp/scratch")
    return s, runner.Run(cmd)

    // receive the result on a later Update tick:
    case runner.Result:
        s.last = msg // msg.Cmd.ProcessState is populated; msg.Err is the run error

## Dependencies

Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), `golang.org/x/term`. Imported by [pkg/app](/packages/pkg-app.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/processes](/examples/processes.md).

## Guidance

- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 11: Run interactive subprocesses through `pkg/runner`](/rules/rule-11-run-interactive-subprocesses-through-pkg-runner.md)
- Library Rule: [Rule 12: Stream any other producer via a chained `tea.Cmd`](/rules/rule-12-stream-any-other-producer-via-a-chained.md)

## Exported API

```go
func Capture(cmd *exec.Cmd) tea.Cmd
func CaptureWith(opts CaptureOptions) tea.Cmd
func Go(label string, fn func(ctx context.Context, out io.Writer) error) tea.Cmd
func GoWith(opts GoOptions) tea.Cmd
func Kill(m CaptureStarted) error
func Next(msg tea.Msg) tea.Cmd
func Run(cmd *exec.Cmd) tea.Cmd
func RunWith(opts Options) tea.Cmd
func RunWithNotice(cmd *exec.Cmd, notice string) tea.Cmd
type CaptureOptions struct{ ... }
type CaptureStarted struct{ ... }
type CaptureStatus struct{ ... }
type Captured struct{ ... }
type CapturedLine struct{ ... }
type GoOptions struct{ ... }
type Options struct{ ... }
type Result struct{ ... }
```

Source: [pkg/runner](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/runner) at v0.50.0.
