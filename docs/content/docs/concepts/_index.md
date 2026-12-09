---
title: "Concepts & Architecture"
weight: 40
---

# Concepts & Architecture

`golang-wordwrap` separates tokenization, measurement, folding/pagination, and optional raster drawing into small contracts:

```mermaid
flowchart LR
    Input["Text / inline boxes"] --> Boxer["Boxer"]
    Boxer --> Folder["SimpleFolder"]
    Folder --> Wrapper["SimpleWrapper"]
    Wrapper --> Raster["RenderLines"]
    Wrapper --> Vector["LayoutPage -> positioned lines and boxes"]
```

## Core Abstractions

- **`Box` & `Boxer`**: Atomic indivisible unit (`AdvanceRect`, `MetricsRect`, `Whitespace`) and iterator (`Next`, `Push`, `Unshift`, `Reset`).
- **`Line` & `Folder`**: Greedy line folding, overflow enforcement (`StrictBorders`, `DescentOverflow`, `FullOverflowDuplicate`), and page-break insertion (`PopSpaceFor`).
- **`Wrapper` & `LayoutToSpecs`**: Multi-page orchestration and multi-pass width/height constraint solving.
- **`LayoutPage` and `SimpleLine.Position`** expose fitted advances, baseline metrics, and bounds of the existing lines. `UnitScale` converts the coordinates at the caller boundary.
