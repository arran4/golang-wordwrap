---
title: "golang-wordwrap"
type: docs
bookToc: false
---

# golang-wordwrap

`golang-wordwrap` is a lightweight Go library for text wrapping, pagination, positional layout, and backend-neutral measurement.

- **Plain-text wrapping & pagination** without forcing rich text, Ebiten, or PDF/SVG encoders.
- **Backend-neutral measured layout (`LayoutFlow`)** in pixels, millimetres, points, or custom caller units without allocating an `image.Image`.
- **Extensible capability interfaces** (`Box`, `Boxer`, `Folder`, `Line`, `TextMeasurer`, `SpecLayoutWrapper`) for higher-level libraries such as [`golang-rich-text`](https://github.com/arran4/golang-rich-text) and [`golang-rpg-textbox`](https://github.com/arran4/golang-rpg-textbox).

## Start Here

- [Getting Started]({{< relref "/docs/getting-started" >}}) — install, requirements, and first working wrap.
- [Tutorials]({{< relref "/docs/tutorials" >}}) — step-by-step plain wrapping, `TextToSpecs`, and `LayoutFlow` in millimetres.
- [Architecture & Concepts]({{< relref "/docs/concepts" >}}) — `Box -> Boxer -> Line -> Folder -> Wrapper` and backend-neutral layout.
- [API Reference on pkg.go.dev](https://pkg.go.dev/github.com/arran4/golang-wordwrap) — authoritative symbol-level GoDoc.
