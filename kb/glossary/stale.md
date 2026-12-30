---
type: Glossary Term
title: Stale
description: Rows whose answered query differs from the committed query.
tags:
- glossary
- tuilib
- remote-queries
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-context-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md
  title: tuilib glossary (CONTEXT.md)
---

# Stale

Rows whose [answered query](/glossary/answered-query.md) differs from the [committed query](/glossary/committed-query.md). They stay on screen, drawn dimmed, until the committed query's answer arrives. A state of the rows, not of the component.

**Avoid:** loading (which replaces the body), reloading, outdated

Glossary section: Remote queries. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md).
