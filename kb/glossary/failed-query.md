---
type: Glossary Term
title: Failed query
description: A committed query whose fetch failed.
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

# Failed query

A [committed query](/glossary/committed-query.md) whose fetch failed. The rows stay [stale](/glossary/stale.md), still answering the previous query, and the user's input is kept so the same query can be retried or edited.

**Avoid:** error state, reverted query

Glossary section: Remote queries. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md).
