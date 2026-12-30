---
type: Glossary Term
title: Observation
description: One read of the data, taken as the whole truth about which keys are busy at that moment.
tags:
- glossary
- tuilib
- row-activity
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-context-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md
  title: tuilib glossary (CONTEXT.md)
---

# Observation

One read of the data, taken as the whole truth about which [keys](/glossary/key.md) are [busy](/glossary/busy.md) at that moment. Each observation replaces the previous one outright; nothing accumulates across them.

**Avoid:** poll, refresh, snapshot

Glossary section: Row activity. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md).
