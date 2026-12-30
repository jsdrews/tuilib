---
okf_version: '0.3'
title: tuilib knowledge bundle
description: Vocabulary, rules, anti-patterns, packages, examples and docs for tuilib, a Go library for terminal UIs built on Bubble Tea. Use it to answer how-do-I and why questions while building an app with tuilib or working on tuilib itself.
x-tuilib-version: v0.50.0
---

# tuilib knowledge bundle

This bundle describes [tuilib](./overview.md), the Go component library for
terminal UIs, built on [Bubble Tea](./external/bubbletea.md). It is generated
from the tuilib repo (`.agents/`, CONTEXT.md, `docs/`, Go doc comments and
`examples/`) and ships in the Go module, so each tuilib version carries its own
edition.

## Using this bundle

**Read the edition that matches the code.** In a project that requires tuilib,
that is `$(go list -m -f '{{.Dir}}' github.com/jsdrews/tuilib)/kb`. If you
reached this copy some other way (a knowledge aggregate, a clone of `main`),
compare `x-tuilib-version` above with the tuilib version in the project's
`go.mod`, and switch to the module's copy if they differ.

**Before writing code**, read, in this order and nothing more:

1. The [rules](./rules/index.md) and [anti-patterns](./anti-patterns/index.md)
   indexes (about 1,600 words together). Open a rule when its line touches
   the task.
2. The page for each package you will use, under [packages](./packages/index.md).
   Its **Guidance** section links the component guide and every rule and
   anti-pattern that names the package; its **Exported API** is the real
   signature list.
3. The closest [example program](./examples/index.md), then its source.

**Find things by grep, not by reading indexes.** Frontmatter is one line per
field:

```sh
grep -rl '^type: Anti-pattern' .
grep -rli '^description:.*settheme' .
grep -rl 'pkg/table' rules anti-patterns
```

**Read large pages by section.** A few docs pages run to thousands of words
(`docs/activity.md`, `docs/actions.md`); list their headings with
`grep -n '^#'` and read the section you need.

**Trust.** No concept is human-`verified`. When a concept and the code
disagree, the code is right; say which concept was wrong. Pages with
`status: draft` are design proposals, not current behaviour.

**Corrections** go to the tuilib sources named above, never to `kb/`, which is
regenerated from them.

Source links point at the tag in `x-tuilib-version`. On that tag the bundle
matches the code exactly; on `main` it can be ahead of the tag it links to.
**Extracted** concepts (`generated.by: okfgen/0.2`) are lifted verbatim from
the repo; **authored** ones (`generated.by: pi/claude-opus-5-5`) are short
framing prose with cited excerpts. Projects tuilib depends on are under
`external/` as reference stubs.

## Sections

- [Anti-patterns](./anti-patterns/index.md) - The "don't" list (.agents/rules/anti-patterns.md).
- [Documentation](./docs/index.md) - Guides, component pages, reference, design documents and the changelog, verbatim.
- [Example programs](./examples/index.md) - The runnable programs under examples/.
- [External projects](./external/index.md) - Reference stubs for third-party projects tuilib depends on.
- [Glossary](./glossary/index.md) - The library's vocabulary (CONTEXT.md), one term per concept.
- [Agent notes](./notes/index.md) - Where each part of the library is documented, and the layout cheat sheet (.agents/).
- [Go packages](./packages/index.md) - Every package, with its doc comment, imports, importers, the rules that name it, and its API.
- [Library rules](./rules/index.md) - The numbered rules (.agents/rules/), verbatim.

## Concepts

- [tuilib](./overview.md) - A Go library for building terminal UIs over remote systems — themed components, a screen stack, and an app shell that owns the chrome around them — built on Bubble Tea.
