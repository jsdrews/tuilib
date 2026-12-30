---
type: Go Command
title: demoapi/cmd/demoapi
description: Command demoapi runs the demo API on loopback.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi/cmd/demoapi
tags:
- go-command
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-demoapi-cmd-demoapi-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi/cmd/demoapi
  title: github.com/jsdrews/tuilib/demoapi/cmd/demoapi source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/demoapi/cmd/demoapi
---

# demoapi/cmd/demoapi

Command `github.com/jsdrews/tuilib/demoapi/cmd/demoapi`.

## Package documentation

Command demoapi runs the demo API on loopback.

It is a fixture with no authentication and deliberate failure-injection knobs,
which is fine on 127.0.0.1 and an obvious foot-gun anywhere else — so binding a
non-loopback address takes --unsafe-bind, and says why.

    task server
    curl 'localhost:8099/apps?limit=3&q=region:eu'
    curl 'localhost:8099/apps?limit=3&latency=2s'   # watch a screen wait
    curl -X POST localhost:8099/apps/app-00007/sync

## Dependencies

It imports [demoapi](/packages/demoapi.md).

Source: [demoapi/cmd/demoapi](https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi/cmd/demoapi) at v0.49.0.
