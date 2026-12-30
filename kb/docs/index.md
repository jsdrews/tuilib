# Documentation

## Sections

- [components](./components/index.md)
- [guide](./guide/index.md)
- [reference](./reference/index.md)

## Concepts

- [Actions and reserved keys — design](./actions.md) - Three complaints, one shape underneath.
- [Architecture](./architecture.md) - tuilib is a set of layers.
- [Changelog](./changelog.md) - Every change to tuilib's public API (`pkg/`) is recorded here, newest first.
- [Demo API — design](./demoapi.md) - The race tests were checked against deliberately broken code before being believed: removing `source.Deliver`'s generation check fails `TestStalePageIsDroppedWhenItLandsLast`, and letting a `Derive` retire a local entry fails `TestStalePollDoesNotWipeALocalIndicator`.
- [Examples](./examples.md) - The repository ships a launcher hosting every demo as a child screen:
- [Output log — design](./output-log.md) - `app.Info` / `app.Error` are the only feedback channel a screen has, and they land in the statusbar's center slot — one line, width `w - left - right`, wiped by `statusbar.Update` on the next `tea.KeyMsg`.
- [Quick start](./quickstart.md) - This page builds a small app: a filterable list of cities that opens a detail screen for the one you pick.
- [Remote data too large for one request](./remote-data.md) - Which component shows it, how it is paged, and why.
- [Row activity v2 — proposal](./activity-v2.md) - > The server is the source of truth.
- [Row activity — design](./activity.md) - > Superseded by activity-v2.md.
- [Row activity: developer guide](./activity-guide.md) - Show a spinner on the rows of a `pkg/table`, `pkg/list` or `pkg/tree` that are being worked on, whether the work was started by the user or by something else.
- [Surfaces — spec](./surfaces.md) - > A surface is how a component's edge and body are drawn.
- [tuilib](./home.md) - A component library for building Bubble Tea terminal UIs quickly and reliably, aimed at TUIs over remote systems: Kubernetes, CI runs, job schedulers, REST APIs.
- [tuilib](./repo-readme.md) - A component library for building Bubble Tea TUIs quickly and reliably.
