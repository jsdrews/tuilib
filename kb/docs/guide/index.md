# guide

- [Auto-refresh and row activity](./refresh.md) - `poll.Model` is an interval ticker that never touches data.
- [Feedback and the console](./feedback.md) - tuilib has three weights of feedback.
- [Help and key hints](./help.md) - The shell shows key hints in two places:
- [Keys, focus and mouse](./input.md) - The same keys mean the same thing in every component.
- [Layout](./layout.md) - `pkg/layout` describes what goes where; the engine divides the cells.
- [Remote data](./remote.md) - When the data lives behind an API and may be too large for one request, tuilib lets scrolling be the pagination.
- [Running subprocesses](./subprocesses.md) - `pkg/runner` runs work from inside a Bubble Tea program in three shapes.
- [Screens and navigation](./screens.md) - Implement screens as pointer types so `Update`, `OnEnter` and `SetTheme` can mutate fields.
- [The app shell](./app-shell.md) - `pkg/app` is the standard frame for a tuilib program: a breadcrumb on top, the active screen's layout in the middle, a statusbar at the bottom, and every app-wide behavior around them.
- [Theming and state](./theming.md) - An app is drawn in a palette (the colours) with a surface (how each component's edge and body are drawn: a line border, a filled card, a header band, a drop shadow).
- [Verbs and multi-select](./actions.md) - A screen's verbs (restart, delete, sync, view logs) are declared as data and shown in a menu, not bound to letters.
