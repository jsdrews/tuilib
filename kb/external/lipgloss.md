---
type: External Project
title: Lip Gloss
description: Charm's style, colour and layout-string library for terminal rendering.
resource: https://github.com/charmbracelet/lipgloss
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-29T19:33:18Z'
x-okfgen-ownership: external
x-okfgen-version: v1.1.0
---

# Lip Gloss

Not owned by this bundle. Upstream: [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss).
tuilib pins v1.1.0. Components accept `lipgloss.Style` values, but apps should
get them from [theme builders](/rules/rule-3-always-start-from-a-theme-builder.md)
rather than literals ([anti-pattern](/anti-patterns/don-t-set-colors-in-options-literals.md)).
Its full reset escape is the wrong tool inside a styled table row, which is why
[pkg/ansi](/packages/pkg-ansi.md) exists.

## Imported by

Packages that import it directly: [internal/grouping](/packages/internal-grouping.md), [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/banner](/packages/pkg-banner.md), [pkg/breadcrumb](/packages/pkg-breadcrumb.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/output](/packages/pkg-output.md), [pkg/palette](/packages/pkg-palette.md), [pkg/pane](/packages/pkg-pane.md), [pkg/statusbar](/packages/pkg-statusbar.md), [pkg/surface](/packages/pkg-surface.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md).
