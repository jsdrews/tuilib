---
type: Anti-pattern
title: Don't scrape filter completions from a remote table's rows
description: Don't scrape filter completions from a remote table's rows.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.50.0'
---

# Don't scrape filter completions from a remote table's rows

**Don't scrape filter completions from a remote table's rows.** Under
`FilterRemote` the rows on screen are one page of a larger set, so
values scraped from them complete to answers that are *wrong*, not
merely incomplete — the user tabs to `region:eu` and gets `europe`
because that page happened to hold no `eu-west`. The table stops
scraping in remote mode for exactly this reason; feed `SetDistinct`
from whatever the source can actually enumerate, or accept no hints.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
