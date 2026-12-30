---
type: Glossary Term
title: Refusal
description: A source declining a request it understood but won't serve, such as an API answering a sort it can't do with a 400, marked by the fetch with `remote.Refused`.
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

# Refusal

A source declining a request it understood but won't serve, such as an API answering a sort it can't do with a 400, marked by the fetch with `remote.Refused`. A sort refusal sends the table back to the sort its rows answer and takes the column out of the sort cycle. Any other refusal is a [failed query](/glossary/failed-query.md).

**Avoid:** rejection, 4xx (the fetch decides which statuses count)

Glossary section: Remote queries. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md).
