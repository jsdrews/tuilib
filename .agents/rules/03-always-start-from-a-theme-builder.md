# Rule 3: Always start from a `theme` builder

Every component has a
`th.Component()` method on `Theme` that returns a pre-styled `Options`.
Set the task-specific fields (`Title`, data, `Filterable`, …) and pass
it to `component.New()`. Don't set colors inline unless you're
deliberately overriding one. Don't set `Width`/`Height` on components
you're going to hand to `layout.Sized` — the layout engine sizes them.
