---
type: Glossary Term
title: Painted cell
description: A cell that draws a glyph or carries a background.
tags:
- glossary
- tuilib
- surfaces
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-context-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/CONTEXT.md
  title: tuilib glossary (CONTEXT.md)
---

# Painted cell

A cell that draws a glyph or carries a background. When an overlay is composited over the screen, painted cells cover what is beneath and every other cell lets it show through — which is how a [filled](/glossary/filled.md) modal is solid while the padding around it stays transparent.

**Avoid:** opaque cell, non-space cell

Glossary section: Surfaces. From [CONTEXT.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/CONTEXT.md).
