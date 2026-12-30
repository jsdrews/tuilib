---
type: Go Package
title: internal/changelog
description: Package changelog reads and rotates CHANGELOG.md, the record a consumer upgrades from.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-changelog-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog
  title: github.com/jsdrews/tuilib/internal/changelog source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/changelog
---

# internal/changelog

Package `github.com/jsdrews/tuilib/internal/changelog`.

## Package documentation

Package changelog reads and rotates CHANGELOG.md, the record a consumer upgrades
from. The release job asks it three things: the next version the Unreleased
entries call for, the notes to publish for it, and the file with those entries
moved under that version's heading. Check holds Unreleased to the shape the
rest depends on, so a malformed entry fails the PR that wrote it rather than the
release that tries to publish it.

## Dependencies

Imported by [internal/changelog/cmd/changelog](/packages/internal-changelog-cmd-changelog.md).

## Exported API

```go
const Breaking = "Breaking" ...
const MigrationMarker = "**Migration:**"
type Log struct{ ... }
    func Parse(text string) (Log, error)
```

Source: [internal/changelog](https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog) at v0.50.0.
