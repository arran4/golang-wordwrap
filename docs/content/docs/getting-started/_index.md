---
title: "Getting Started"
weight: 10
---

# Getting Started

## What `golang-wordwrap` Does

- Splits text and inline measurable objects into indivisible boxes.
- Folds boxes into lines and pages with overflow policies (`StrictBorders`, `DescentOverflow`, `FullOverflowDuplicate`) and alignment (`Left`, `Center`, `Right`, `Top`, `Middle`, `Bottom`).
- Calculates multi-pass constrained layouts (`TextToSpecs` / `LayoutToSpecs`).
- Computes backend-neutral positions, baselines, and incremental pages via `LayoutPage` without allocating raster images.

## What It Deliberately Does Not Do

- It does **not** define a Markdown, HTML, or rich-text AST.
- It does **not** depend on Ebiten, PDF writers, SVG writers, or UI toolkits.
- It does **not** lock callers into raster `image.Image` rendering when only measurement or vector positioning is needed.

## Installation

Requires **Go 1.26+**:

```sh
go get github.com/arran4/golang-wordwrap@latest
```

## Minimal Example

See [`examples/basic/main.go`](https://github.com/arran4/golang-wordwrap/blob/main/examples/basic/main.go) for a complete runnable program covering both `SimpleWrapTextToImage` and backend-neutral positioned pages.
