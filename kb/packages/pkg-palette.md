---
type: Go Package
title: pkg/palette
description: 'Package palette holds the colours an app is drawn in, and the built-in palettes: Dark, Nord, Catppuccin, the base16 schemes and the rest.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/palette
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-palette-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/palette
  title: github.com/jsdrews/tuilib/pkg/palette source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/palette
---

# pkg/palette

Package `github.com/jsdrews/tuilib/pkg/palette`.

## Package documentation

Package palette holds the colours an app is drawn in, and the built-in palettes:
Dark, Nord, Catppuccin, the base16 schemes and the rest.

A palette is one of two axes a user picks; the other is the surface (see
pkg/surface). The two are independent, so any palette can be drawn with any
surface: a palette supplies two seeds, Background and Foreground, and every
surface tone — card, band, shadow, selection — is derived from them.

The package is data. It imports pkg/surface for the role names and nothing else
from tuilib, so a CLI or a test can use a palette without pulling in a single
component. See docs/surfaces.md.

## Dependencies

It imports [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), `github.com/mattn/go-isatty`, [`github.com/muesli/termenv`](/external/termenv.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/look](/examples/appearance-look.md), [examples/quickstart](/examples/quickstart.md).

## Exported API

```go
type Base16 struct{ ... }
type Palette struct{ ... }
    func Accent() Palette
    func All() []Palette
    func Base16Eighties() Palette
    func Base16Ocean() Palette
    func Base16Railscasts() Palette
    func Base16TomorrowNight() Palette
    func ByName(palettes []Palette, name string) (Palette, bool)
    func CatppuccinLatte() Palette
    func CatppuccinMocha() Palette
    func Dark() Palette
    func Dracula() Palette
    func EverforestDark() Palette
    func FromBase16(name string, p Base16) Palette
    func Gruvbox() Palette
    func Light() Palette
    func Monokai() Palette
    func Nord() Palette
    func OneDark() Palette
    func RosePine() Palette
    func RosePineDawn() Palette
    func Solarized() Palette
    func Terminal() Palette
    func TokyoNight() Palette
```

Source: [pkg/palette](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/palette) at v0.50.0.
