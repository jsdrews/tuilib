---
type: Go Package
title: pkg/help
description: 'Package help renders key-binding hints in two shapes: - Model — the one-line footer the app shell paints into the statusbar''s left slot.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/help
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-help-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/help
  title: github.com/jsdrews/tuilib/pkg/help source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/help
---

# pkg/help

Package `github.com/jsdrews/tuilib/pkg/help`.

## Package documentation

Package help renders key-binding hints in two shapes:

  - Model — the one-line footer the app shell paints into the statusbar's left
    slot. In minimal mode (the default) it is just the "? help" affordance;
    in verbose mode bindings are tight-packed inline until they overflow,
    and the affordance is appended when they do. The affordance is the source
    of truth for whether the help key does anything: when it isn't drawn,
    the key is inert.
  - Overlay — the modal reference the affordance opens: a bordered, scrollable,
    searchable list of every binding the active screen exposes, grouped into
    Sections. See overlay.go.

The split is deliberate. A footer answers "what can I press right now" in the
space of one line, and stops being able to answer it somewhere around a dozen
bindings; the overlay answers "what can I press at all", which needs grouping
and room to scroll. Trying to make one shape do both is what the expanded footer
panel was, and it inherited the footer's flat binding list — the part that
doesn't scale.

Components that want to contribute their own bindings can implement the Provider
interface; the parent collects bindings from the focused child and passes them
in via SetBindings before rendering.

## Dependencies

It imports [pkg/filter](/packages/pkg-filter.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/focus](/packages/pkg-focus.md), [pkg/form](/packages/pkg-form.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/output](/packages/pkg-output.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/textview](/examples/appearance-textview.md), [examples/launcher](/examples/launcher.md), [examples/liveops](/examples/liveops.md), [examples/navigation](/examples/navigation.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/processes](/examples/processes.md), [examples/quickstart](/examples/quickstart.md), [examples/remotedata](/examples/remotedata.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md), [examples/remotedata/records](/examples/remotedata-records.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Library Rule: [Rule 10: Components expose `Help() []key.Binding`](/rules/rule-10-components-expose-help-key-binding.md)

## Exported API

```go
const SectionNavigate = "Navigate" ...
const OwnerWidth = 20
func Compile(groups ...[]key.Binding) []key.Binding
func Flatten(secs []Section) []key.Binding
type ClosedMsg struct{}
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type Overlay struct{ ... }
    func NewOverlay(opts OverlayOptions) Overlay
type OverlayKeys struct{ ... }
    func DefaultOverlayKeys() OverlayKeys
type OverlayOptions struct{ ... }
type Provider interface{ ... }
type Section struct{ ... }
    func CompileSections(secs []Section) []Section
    func Group(title string, bindings ...key.Binding) Section
    func Qualify(owner string, secs []Section) []Section
    func Sections(secs ...Section) []Section
    func SectionsOf(parts ...any) []Section
    func Suppress(claimed []key.Binding, secs []Section) []Section
type Sectioned interface{ ... }
```

Source: [pkg/help](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/help) at v0.49.0.
