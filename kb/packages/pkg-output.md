---
type: Go Package
title: pkg/output
description: 'Package output is the app-wide console: one ring buffer of everything the app has said, and a screen for reading it.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/output
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-pkg-output-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/output
  title: github.com/jsdrews/tuilib/pkg/output source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/output
---

# pkg/output

Package `github.com/jsdrews/tuilib/pkg/output`.

## Package documentation

Package output is the app-wide console: one ring buffer of everything the app
has said, and a screen for reading it.

The statusbar's center slot holds one line and wipes it on the next keypress,
which makes it useless for anything you might want to read twice — a failing
command's stderr, a wrapped error chain, an API response body. This package is
where that output goes instead. The app shell (pkg/app) owns a Buffer, feeds
it from every app.Info / app.Error, from the InfoDetail / ErrorDetail channel,
and from runner.Capture, and pushes a Screen over the stack when the user asks
for it.

The whole feature is opt-in: it exists only when app.Options.OutputKey is set.
See pkg/app.

### Records, not strings

The buffer holds Records — one per rendered line, flat, with a body line being a
Record with Head=false rather than a field on its parent. Lines are formatted at
render time rather than on the way in, because pre-rendered ANSI would be baked
with whatever palette was active when it was written: swap themes and the log
becomes a stratigraphy of old ones.

### Options and pkg/theme

Options is built with OptionsFrom(t) rather than a theme.Output() method,
which is a deliberate break from the th.Component() convention every other
component follows (rule 3). Screen implements screen.Screen, pkg/screen imports
pkg/theme for SetTheme, so a Theme method returning output.Options would close
an import cycle. Inverting it — output imports theme, theme knows nothing
about output — is the only arrangement that keeps the screen in this package,
and keeping it here is what makes it testable without standing up an app shell.

## Dependencies

It imports [pkg/confirm](/packages/pkg-confirm.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/app](/packages/pkg-app.md).

## Guidance

- Library Rule: [Rule 10: Components expose `Help() []key.Binding`](/rules/rule-10-components-expose-help-key-binding.md)
- Library Rule: [Rule 14: Verbose output belongs in the console, not the statusbar](/rules/rule-14-verbose-output-belongs-in-the-console-not.md)
- Anti-pattern: [Don't use the statusbar as a log](/anti-patterns/don-t-use-the-statusbar-as-a.md)

## Exported API

```go
const DefaultMaxRecords = 10000
const DefaultSourceWidth = 10
type Badge struct{ ... }
type Buffer struct{ ... }
    func NewBuffer(max int) *Buffer
type Closed struct{}
type Keys struct{ ... }
    func DefaultKeys() Keys
type Level int
    const LevelInfo Level = iota ...
type Notice struct{ ... }
type Options struct{ ... }
    func OptionsFrom(t theme.Theme) Options
type Record struct{ ... }
type Run struct{ ... }
type Screen struct{ ... }
    func NewScreen(buf *Buffer, opts Options) *Screen
```

Source: [pkg/output](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/output) at v0.50.0.
