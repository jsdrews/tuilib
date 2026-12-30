---
type: Glossary Term
title: Role
description: A named colour slot a surface refers to (`Screen`, `Card`, `Band`, `Shadow`, …), resolved against the palette when the theme builds a component.
tags:
- glossary
- tuilib
- surfaces
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-context-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md
  title: tuilib glossary (CONTEXT.md)
---

# Role

A named colour slot a [surface](/glossary/surface.md) refers to (`Screen`, `Card`, `Band`, `Shadow`, …), resolved against the [palette](/glossary/palette.md) when the [theme](/glossary/theme.md) builds a component. A surface never holds a literal colour. Two roles stand in for whatever is current: `Fill` is the body's own tone in its focus state, and `Parent` is no colour at all, left for whatever contains the surface to paint.

**Avoid:** token, when the surface's view is meant

Glossary section: Surfaces. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/CONTEXT.md).
