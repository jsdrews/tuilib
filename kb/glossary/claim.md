---
type: Glossary Term
title: Claim
description: The screen's statement that it has asked the server to work on a key which no observation has yet reported busy.
tags:
- glossary
- tuilib
- row-activity
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-context-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/CONTEXT.md
  title: tuilib glossary (CONTEXT.md)
---

# Claim

The screen's statement that it has asked the server to work on a [key](/glossary/key.md) which no [observation](/glossary/observation.md) has yet reported [busy](/glossary/busy.md). It exists only to cover the gap between a keypress and the next observation, and it is never a second opinion about the same question — the data always outranks it.

**Avoid:** expected entry, local activity, handoff, pending

Glossary section: Row activity. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/CONTEXT.md).
