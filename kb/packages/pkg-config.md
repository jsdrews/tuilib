---
type: Go Package
title: pkg/config
description: 'Package config carries the user-supplied YAML config that any tuilib component can consult: the starting palette and surface, block-glyph support, the double-click window.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/config
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-config-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/config
  title: github.com/jsdrews/tuilib/pkg/config source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/config
---

# pkg/config

Package `github.com/jsdrews/tuilib/pkg/config`.

## Package documentation

Package config carries the user-supplied YAML config that any tuilib
component can consult: the starting palette and surface, block-glyph support,
the double-click window. As other packages grow user-tunable knobs (logview
defaults, runner clear-screen, custom keymaps, custom palettes), their fields
land on Config too.

The library never writes the file and never creates the directory — config is
opt-in. A missing file is the steady state for users who haven't set anything;
Load returns (Config{}, nil) in that case. Parse errors on a malformed file are
surfaced so silent corruption doesn't mask itself.

Cross-package usage:

    cfg, _ := config.Load()
    start := cfg.Palette                // pkg/app reads this at app.New
    // later, hypothetically:
    lvOpts := logview.FromConfig(cfg)   // reads cfg.Logview

Each consumer pulls just the fields it cares about; this package owns only the
file shape and I/O.

## Dependencies

Third-party imports: `gopkg.in/yaml.v3`. Imported by [pkg/app](/packages/pkg-app.md).

## Guidance

- Library Rule: [Rule 26: Override component keybindings via `Options.Keys`](/rules/rule-26-override-component-keybindings-via-options-keys.md)

## Exported API

```go
func Path() string
type Config struct{ ... }
    func Load() (Config, error)
    func LoadFrom(path string) (Config, error)
```

Source: [pkg/config](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/config) at v0.49.0.
