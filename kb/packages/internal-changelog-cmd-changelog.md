---
type: Go Command
title: internal/changelog/cmd/changelog
description: Command changelog is the release job's interface to CHANGELOG.md.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog/cmd/changelog
tags:
- go-command
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-changelog-cmd-changelog-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog/cmd/changelog
  title: github.com/jsdrews/tuilib/internal/changelog/cmd/changelog source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/changelog/cmd/changelog
---

# internal/changelog/cmd/changelog

Command `github.com/jsdrews/tuilib/internal/changelog/cmd/changelog`.

## Package documentation

Command changelog is the release job's interface to CHANGELOG.md.

    changelog check               validate Unreleased; exit 1 on any problem
    changelog notes               print the Unreleased entries
    changelog next vX.Y.Z         print the version Unreleased calls for after
                                  vX.Y.Z, or nothing when Unreleased is empty
    changelog release vX.Y.Z DATE move Unreleased under "## vX.Y.Z - DATE"

-file names the changelog (default CHANGELOG.md).

## Dependencies

It imports [internal/changelog](/packages/internal-changelog.md).

Source: [internal/changelog/cmd/changelog](https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/changelog/cmd/changelog) at v0.50.0.
