---
type: Go Package
title: pkg/form
description: 'Package form is a form drawn as one card: each field a label over its value, a note under it saying what it is for, Submit and Cancel buttons, and a line of the keys that work.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/form
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-form-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/form
  title: github.com/jsdrews/tuilib/pkg/form source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/form
---

# pkg/form

Package `github.com/jsdrews/tuilib/pkg/form`.

## Package documentation

Package form is a form drawn as one card: each field a label over its value,
a note under it saying what it is for, Submit and Cancel buttons, and a line
of the keys that work. The focused field carries a bar down its left edge,
and typed values sit in a well a tone lighter than the card.

    o := t.Form()
    o.Title = "Sign in"
    o.Fields = []form.Field{
        form.Text(form.TextOptions{Key: "user", Label: "Username", Required: true,
            Note: "The name you sign in with."}),
        form.Password(form.PasswordOptions{Key: "pass", Label: "Password", Required: true}),
        form.Select(form.SelectOptions{Key: "role", Label: "Role",
            Options: []string{"admin", "editor", "viewer"}, RequirePick: true}),
    }
    s.form = form.New(o)

The form sizes and places itself: it is at most MaxWidth columns wide,
exactly as tall as its fields, and centred in whatever rect it is given. A
screen that is only the form hands it the whole body with layout.Sized(&s.form);
a modal puts the same node in a ZStack over the screen and sets Options.Modal.
Height reports the rows it needs, for a host that wants to know.

Steps make it a wizard: each step is a page of fields with its own title, Back
and Next move between them, esc goes back a step, and a step can skip itself
based on what was answered before it. Values from every step arrive together in
one SubmittedMsg.

The form validates: Required, RequirePick, MultiSelect's Min and any Validate
run when the user moves past a step or submits. A refused step flags the
offending fields, moves focus to the first, and posts InvalidMsg; a flagged
field then re-checks on every keystroke so a fix is acknowledged at once.
A screen can never receive values the form refused.

Enter moves to the next field and, on the last, submits (or moves to the
next step). Tab and shift+tab move between fields and buttons. esc cancels,
or goes back a step. The form always captures keys: mirror IsCapturingKeys in
the screen's own, and leave on CancelledMsg.

Banner, when Options.Banner has Text, is drawn above the card on an intro screen
— big block letters with a moving gradient (pkg/banner). It is dropped when the
rect is too narrow or short for it, and never drawn on a modal.

## Dependencies

It imports [pkg/banner](/packages/pkg-banner.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/textarea`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/textinput`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/form](/examples/appearance-form.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md).

## Guidance

- Component guide: [Form](/docs/components/form.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 38: A form is one card; let it size and place itself](/rules/rule-38-a-form-is-one-card-let-it.md)
- Anti-pattern: [Don't validate a form outside the form](/anti-patterns/don-t-validate-a-form-outside-the.md)

## Exported API

```go
const DefaultMaxWidth = 60
const DefaultVisible = 5
var ErrRequired = errors.New("required")
type CancelledMsg struct{}
type ConfirmOptions struct{ ... }
type Field interface{ ... }
    func Confirm(o ConfirmOptions) Field
    func MultiSelect(o MultiSelectOptions) Field
    func Password(o PasswordOptions) Field
    func Select(o SelectOptions) Field
    func Text(o TextOptions) Field
    func TextArea(o TextAreaOptions) Field
type InvalidMsg struct{ ... }
type Model struct{ ... }
    func New(opts Options) Model
type MultiSelectOptions struct{ ... }
type Options struct{ ... }
type PasswordOptions struct{ ... }
type SelectOptions struct{ ... }
type State struct{ ... }
type Step struct{ ... }
type Styles struct{ ... }
type SubmittedMsg struct{ ... }
type TextAreaOptions struct{ ... }
type TextOptions struct{ ... }
type Values map[string]any
```

Source: [pkg/form](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/form) at v0.49.0.
