---
title: "Concepts & Architecture"
weight: 40
---

# Concepts & Architecture

`golang-wordwrap` separates tokenization, measurement, folding/pagination, and optional raster drawing into small contracts:

```mermaid
flowchart LR
    Input["Text / FlowItem[T]"] --> Measurer["Boxer or TextMeasurer"]
    Measurer --> Folder["SimpleFolder / LayoutFlow"]
    Folder --> Plan["Lines (raster) or LayoutPlan[T] (backend-neutral)"]
    Plan --> Raster["Line.DrawLine -> wordwrap.Image"]
    Plan --> Vector["External SVG / PDF / Print / UI Renderer"]
```

## Core Abstractions

- **`Box` & `Boxer`**: Atomic indivisible unit (`AdvanceRect`, `MetricsRect`, `Whitespace`) and iterator (`Next`, `Push`, `Unshift`, `Reset`).
- **`Line` & `Folder`**: Greedy line folding, overflow enforcement (`StrictBorders`, `DescentOverflow`, `FullOverflowDuplicate`), and page-break insertion (`PopSpaceFor`).
- **`Wrapper` & `LayoutToSpecs`**: Multi-page orchestration and multi-pass width/height constraint solving.
- **`FlowItem[T]` & `LayoutFlow[T]`**: Generic, raster-free wrapping and pagination over arbitrary payloads in caller-defined floating-point units.
