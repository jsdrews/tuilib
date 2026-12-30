---
type: Go Package
title: pkg/action
description: 'Package action is a screen''s verbs: the named things a user can do to whatever is currently selected, declared as data rather than wired up as keypresses.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/action
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-action-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/action
  title: github.com/jsdrews/tuilib/pkg/action source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/action
---

# pkg/action

Package `github.com/jsdrews/tuilib/pkg/action`.

## Package documentation

Package action is a screen's verbs: the named things a user can do to whatever
is currently selected, declared as data rather than wired up as keypresses.

A screen that has verbs implements Provider, returning a Set of the actions
that apply right now. The Menu component renders that Set as a bordered picker
anchored where the user asked for it, and resolves to a ChosenMsg — the same
shape pkg/confirm and pkg/alert use, so hosting one is the familiar pattern:

    func (s *Screen) Update(msg tea.Msg) (screen.Screen, tea.Cmd) {
        if s.menuUp {
            switch m := msg.(type) {
            case action.ChosenMsg:
                s.menuUp = false
                return s, s.run(m.Action)
            case action.CancelledMsg:
                s.menuUp = false
                return s, nil
            }
            var cmd tea.Cmd
            s.menu, cmd = s.menu.Update(msg)
            return s, cmd
        }
        …
    }

### Why the verbs are data

Because a footer holds one row and a screen can easily have nine verbs.
The alternative — a letter binding per verb — runs out of letters,
collides with the vocabulary rule 25 reserves, and puts discovery in a strip
that was already truncating. Declaring them lets one surface list them all,
and lets the menu answer questions the author would otherwise answer by hand:
whether a verb applies to a multi-selection (Multi), whether one is already
running (Exclusive), and why a row the user can see is not available (Disabled).

### Run and Do

Run is background work: a context, an io.Writer for progress, an error.
Do is the escape hatch for verbs that are not background work — pushing a child
screen, handing the terminal to $EDITOR. Exactly one may be set; Validate
enforces it. This package does not execute either. The Menu reports what was
chosen and the host decides, which is what keeps the component testable without
a shell, a goroutine, or a subprocess.

## Dependencies

It imports [internal/grouping](/packages/internal-grouping.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/processes](/examples/processes.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Action menu](/docs/components/action-menu.md)
- Library Rule: [Rule 32: For multi-select, set `Options.Markable` and read `Selection()`](/rules/rule-32-for-multi-select-set-options-markable-and.md)

## Exported API

```go
const DefaultMultiReason = "one item at a time" ...
func RunKey(a Action, target string) string
func Validate(s Set) []error
type Action struct{ ... }
type CancelledMsg struct{}
type ChosenMsg struct{ ... }
type Func func(ctx context.Context, out io.Writer) error
type Keys struct{ ... }
    func DefaultKeys() Keys
type Menu struct{ ... }
    func New(opts Options) Menu
type Options struct{ ... }
type Provider interface{ ... }
type RetargetMsg struct{ ... }
type Set struct{ ... }
```

Source: [pkg/action](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/action) at v0.50.0.
