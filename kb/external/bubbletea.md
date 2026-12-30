---
type: External Project
title: Bubble Tea
description: Charm's Go framework for terminal applications based on The Elm Architecture; tuilib's foundation.
resource: https://github.com/charmbracelet/bubbletea
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-29T19:33:18Z'
sources:
- id: bubbletea-repo
  resource: https://github.com/charmbracelet/bubbletea
  title: charmbracelet/bubbletea
- id: bubbletea-pkg
  resource: https://pkg.go.dev/github.com/charmbracelet/bubbletea@v1.3.10
  title: bubbletea v1.3.10 API reference
x-okfgen-ownership: external
x-okfgen-version: v1.3.10
---

# Bubble Tea

Not owned by this bundle. Upstream: [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea).[^bubbletea-repo]
tuilib pins `github.com/charmbracelet/bubbletea v1.3.10` in `go.mod`.

A Bubble Tea program is a model with `Init`, `Update(msg)` and `View`: messages
(`tea.Msg`) go in, `Update` returns the new model and an optional command (`tea.Cmd`) whose
result arrives later as another message, and `View` renders a string. See the
[API reference](https://pkg.go.dev/github.com/charmbracelet/bubbletea@v1.3.10).[^bubbletea-pkg]

**How tuilib uses it.** [pkg/app](/packages/pkg-app.md) returns the `tea.Model`
handed to `tea.NewProgram`, and routes every message to screens and components
([overview § How messages flow](/overview.md)). Components never spawn goroutines
that touch a model; long work runs in a `tea.Cmd`
([rule 12](/rules/rule-12-stream-any-other-producer-via-a-chained.md)). The shell
turns `tea.MouseMsg` into [pkg/mouse](/packages/pkg-mouse.md) messages. tuilib rules
steer apps away from some raw Bubble Tea calls: don't call `tea.ExecProcess` directly
([anti-pattern](/anti-patterns/don-t-call-tea-execprocess-directly-for.md)), and don't
schedule library timers with `tea.Tick`
([anti-pattern](/anti-patterns/don-t-schedule-a-library-timer-with.md)).

[^bubbletea-repo]: charmbracelet/bubbletea
[^bubbletea-pkg]: bubbletea v1.3.10 API reference

## Imported by

Packages that import it directly: [internal/cmdtest](/packages/internal-cmdtest.md), [internal/remoteview](/packages/internal-remoteview.md), [internal/tick](/packages/internal-tick.md), [pkg/action](/packages/pkg-action.md), [pkg/activity](/packages/pkg-activity.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/banner](/packages/pkg-banner.md), [pkg/breadcrumb](/packages/pkg-breadcrumb.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/output](/packages/pkg-output.md), [pkg/pane](/packages/pkg-pane.md), [pkg/poll](/packages/pkg-poll.md), [pkg/remote](/packages/pkg-remote.md), [pkg/runner](/packages/pkg-runner.md), [pkg/screen](/packages/pkg-screen.md), [pkg/source](/packages/pkg-source.md), [pkg/statusbar](/packages/pkg-statusbar.md), [pkg/tab](/packages/pkg-tab.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md).
