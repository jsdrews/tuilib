---
type: Library Rule
title: 'Rule 10: Components expose `Help() []key.Binding`'
description: Components expose `Help() []key.Binding`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-10-components-expose-help-key-binding-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/10-components-expose-help-key-binding.md
  title: 'tuilib: .agents/rules/10-components-expose-help-key-binding.md @ v0.50.0'
---

# Rule 10: Components expose `Help() []key.Binding`

Interactive components
(`list`, `table`, `filter`, `input`, `toggle`, `logview`, `textview`, `tree`,
`inspector`, `menu`, `form`) return the bindings they currently respond to. Screens compose these into their
own `Help()` so the hint strip updates as state changes — e.g. the
focused field of a form, or whether a logview's filter is engaged.
When state changes the relevant bindings (filter focused vs. blurred,
a query is active in logview), `Help()` reflects it.

Mouse affordances are advertised the same way, as bindings with
sentinel keys — `key.WithKeys("mouse:click")`, `WithHelp("click",
"focus + select")`. The sentinel matters twice: `help.Compile`
dedupes on the joined key string, so two *keyless* bindings would
collapse into one, and a sentinel can never match a real
`tea.KeyMsg`. Surface these in the `?` overlay rather than the
inline strip, which is already short on room.

**Components also expose `HelpSections() []help.Section`, and derive
`Help()` from it** (`help.Flatten`), so the flat list and the grouped
one can never disagree. Groups are named by what the keys *do*, from
one shared vocabulary — `help.SectionNavigate` / `Scroll` / `Filter`
/ `Search` / `Select` / `Sort` / `Expand` / `View` / `Edit` /
`Submit` / `Tabs` — so "Navigate" means the same thing in a list, a
table and a tree. The groups are the `Keys` struct's own shape (rule 26); all
`Help()` ever did was flatten them away.

Never name a group after its owner. A heading named for the screen
or the component ends up over every binding that owner has, which is
how "Multi-select" came to sit above a table's scroll keys. The
owner is a *qualifier*, applied by `help.Qualify` only when more
than one of them is on screen ("files · Navigate"); `focus.Group`
does this for the panes it holds.

A screen composes with `help.SectionsOf`, which takes components,
sections and binding lists in one call:

```go
func (s *Screen) HelpSections() []help.Section {
    return help.SectionsOf(&s.table, help.Group("Deployments", s.verbs()...))
}
```

A screen with more than one interactive component forwards
`focus.Group.HelpSections()` instead — one line, like
`IsCapturingKeys`. A `pkg/tab` host forwards `tabs.HelpSections()`,
which carries the strip's keys plus the *active* body's groups.

**A screen that hosts a component and doesn't forward its groups
falls back to one group named after the screen** — which is the bug
this rule exists to prevent, with the screen's name standing over
bindings it doesn't describe. Every example that hosts a component
forwards; the ones that don't (a bare `pane`, say) have only their
own verbs to list, which is what the fallback is for.

The library's own screens are held to this too: `pkg/output`'s console
forwards its logview's groups and adds `Log` for clear/export/kill,
because a screen that ships *with* the library would otherwise put a
heading named "Output" over the logview's scroll keys in every app
that sets `OutputKey`.

**`pkg/filter` is the one component with no `HelpSections`, and it
stays that way**: `pkg/help` imports it for the overlay's own `/`
search field, so `filter` implementing `help.Sectioned` is an import
cycle. It is a leaf below `help`, not an oversight — its two bindings
reach the overlay through whichever component embeds it, each of
which groups them under `Filter` or `Search` itself.

From [.agents/rules/10-components-expose-help-key-binding.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/10-components-expose-help-key-binding.md).
