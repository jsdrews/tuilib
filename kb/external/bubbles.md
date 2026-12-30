---
type: External Project
title: Bubbles
description: Charm's library of ready-made Bubble Tea components (text input, viewport, spinner, key bindings, table, …).
resource: https://github.com/charmbracelet/bubbles
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-29T19:33:18Z'
x-okfgen-ownership: external
x-okfgen-version: v1.0.0
---

# Bubbles

Not owned by this bundle. Upstream: [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles).
tuilib pins v1.0.0. It uses `bubbles/key` for every component's bindings
([rule 10](/rules/rule-10-components-expose-help-key-binding.md)) and wraps
`textinput`, `spinner`, `viewport` and `textarea` inside its own components. It tells apps
not to use some Bubbles components directly:
[don't use bubbles/table](/anti-patterns/don-t-use-bubbles-table-directly.md),
[don't instantiate textinput.New](/anti-patterns/don-t-instantiate-textinput-new-directly.md).

## Imported by

Packages that import it directly: [pkg/action](/packages/pkg-action.md), [pkg/activity](/packages/pkg-activity.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/output](/packages/pkg-output.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md).
