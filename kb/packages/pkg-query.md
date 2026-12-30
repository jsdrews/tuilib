---
type: Go Package
title: pkg/query
description: Package query parses the filter grammar shared by tuilib's filterable components — the "bare substring / key:value column scope / ~regex" syntax pkg/table exposes in its filter bar.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/query
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-query-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/query
  title: github.com/jsdrews/tuilib/pkg/query source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/query
---

# pkg/query

Package `github.com/jsdrews/tuilib/pkg/query`.

## Package documentation

Package query parses the filter grammar shared by tuilib's filterable components
— the "bare substring / key:value column scope / ~regex" syntax pkg/table
exposes in its filter bar.

It is a leaf: it imports nothing from tuilib, for the same reason pkg/geom
doesn't. The component that applies a filter to rows it holds and a coordinator
that translates the same filter into a remote request (query params, a WHERE
clause) need the identical parse, and neither should have to import the other to
get it.

The grammar: input is split on whitespace into AND-ed Terms. A bare term matches
any cell as a case-insensitive substring. A term shaped "key:value" scopes
the match to the single column whose title case-insensitively starts with key
("region:europe"); an ambiguous or unresolvable key falls through as a literal
bare term, which is also how to search for a literal colon. A value prefixed
with "~" compiles as a case-insensitive regex ("~^new", "region:~^euro");
a compile error falls back to a literal substring including the tilde, so Parse
never refuses input and never returns an error.

A scoped term can compare instead of contain, by putting an operator where
the colon goes: "name=tolkien", "status!=done", "year>1950", "year>=1950",
"year<2000", "year<=2000". The key resolves the same way, and an unresolvable
key or a missing value is a literal bare term, as with ":". Bare terms take no
operator: ">=5" is the text ">=5". Term.Op says which comparison a term makes;
its zero value is OpContains, so code written before operators existed reads
every term as it always did.

Matching is ANSI-aware: cells are stripped of escape sequences before
comparison, so colored content matches on its visible text.

Distinct / ActiveTerm / Candidates / Complete are the completion half of the
grammar — what the filter bar needs to hint at a column's values while a "key:"
term is being typed. They are pure functions over a candidate set, so a caller
backed by a remote source can feed them facet values instead of values scraped
from resident rows.

## Dependencies

Third-party imports: [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [demoapi](/packages/demoapi.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/remote](/packages/pkg-remote.md), [pkg/source](/packages/pkg-source.md), [pkg/table](/packages/pkg-table.md).

## Exported API

```go
func Candidates(distinct [][]string, col int, prefix string) []string
func ColumnByPrefix(key string, columns []string) int
func Complete(input string, columns []string, distinct [][]string) (string, bool)
func Distinct(rows [][]string, ncols int) [][]string
func LongestCommonPrefix(strs []string) string
func MatchAll(cells []string, terms []Term) bool
func NormalizeValues(values []string) []string
type Active struct{ ... }
    func ActiveTerm(input string, columns []string) (Active, bool)
type Op int
    const OpContains Op = iota ...
type Term struct{ ... }
    func Parse(input string, columns []string) []Term
```

Source: [pkg/query](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/query) at v0.50.0.
