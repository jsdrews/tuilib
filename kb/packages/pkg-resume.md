---
type: Go Package
title: pkg/resume
description: Package resume keeps a line stream resumable when its source can only be asked for "lines since time T", and T is coarser than the lines.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/resume
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-resume-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/resume
  title: github.com/jsdrews/tuilib/pkg/resume source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/resume
---

# pkg/resume

Package `github.com/jsdrews/tuilib/pkg/resume`.

## Package documentation

Package resume keeps a line stream resumable when its source can only be asked
for "lines since time T", and T is coarser than the lines.

Kubernetes pod logs are the case it exists for: the API server truncates
sinceTime to the second, so a reconnect that asks for the last line's second
repeats every line already seen in it, and one that asks for the next second
loses whatever else arrived in it. The fix — stern's — is to always request
timestamps, remember the last second and how many lines it held, resume at that
second and skip that many. Tracker is that algorithm, with no I/O and nothing
from Kubernetes: the screen builds its own request from Since, and feeds each
line's timestamp through Drop and Observe.

It tracks the oldest end too, for "load older": a source that cannot page
backwards is asked for a longer tail, which comes back as older lines followed
by the ones already held. OlderCut says where the older lines stop.

It cannot detect loss. A resume that lands after the source rotated its file
returns nothing for what went into the rotated one, and a quiet stream looks
identical. Reconnected reports the gap so the screen can mark it rather than
claim there was or wasn't loss.

## Dependencies

Used by the examples [examples/remotedata/podlogs](/examples/remotedata-podlogs.md).

## Guidance

- Library Rule: [Rule 34: Choose the component by the data's shape](/rules/rule-34-choose-the-component-by-the-data-s.md)

## Exported API

```go
const DefaultGranularity = time.Second
type Options struct{ ... }
type Tracker struct{ ... }
    func New(opts Options) Tracker
```

Source: [pkg/resume](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/resume) at v0.49.0.
