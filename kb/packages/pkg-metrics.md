---
type: Go Package
title: pkg/metrics
description: Package metrics renders small inline summaries — status badges, ratios, progress bars, sparklines — sized to fit inside list rows, table cells, or inspector values without breaking outer SGR state.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/metrics
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-metrics-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/metrics
  title: github.com/jsdrews/tuilib/pkg/metrics source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/metrics
---

# pkg/metrics

Package `github.com/jsdrews/tuilib/pkg/metrics`.

## Package documentation

Package metrics renders small inline summaries — status badges, ratios,
progress bars, sparklines — sized to fit inside list rows, table cells,
or inspector values without breaking outer SGR state. Every helper returns
a fixed-width string of ANSI-colored text using foreground-only escapes (via
pkg/ansi.CellColor) so embedding inside a table row keeps the selected-row
background intact.

The package is rendering-only: callers own data, history, and any aggregation.
For sparklines that need a moving window across refreshes, the caller maintains
a fixed-size ring buffer and passes it in fresh each frame; metrics.Spark
resamples to fit the requested width.

Defaults use a small, opinionated severity palette (green/yellow/red/blue) tuned
for the common monitoring case. Callers that need different colors should use
the *Styled variants which take an explicit ANSI color index, or assemble their
own from pkg/ansi.CellColor.

## Dependencies

It imports [pkg/ansi](/packages/pkg-ansi.md). Used by the examples [examples/liveops](/examples/liveops.md).

## Guidance

- Component guide: [Metrics](/docs/components/metrics.md)

## Exported API

```go
func Badge(ok, warn, down int) string
func Bar(value, max float64, width int) string
func BarStyled(value, max float64, width int, color int) string
func Ratio(done, total int) string
func Spark(values []float64, width int) string
func SparkStyled(values []float64, width int, color int) string
```

Source: [pkg/metrics](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/metrics) at v0.49.0.
