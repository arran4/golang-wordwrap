---
title: "Integration & Extension Interfaces"
weight: 50
---

# Integration & Extension Interfaces

External libraries extend `golang-wordwrap` without modifying its source or creating reciprocal dependencies:

- **Wrapper option capabilities:** `BoxConfigAdder`, `FoldConfigAdder`, `HorizontalBlockPositionSetter`, `VerticalBlockPositionSetter`
- **Boxer & Folder capabilities:** `PostBoxOptionAdder` (used by `BoxBox`), `LineOptionAdder` (used by `BoxLine` and `HorizontalLinePosition`), `YOverflowSetter`, `PageBreakBoxSetter`
- **Box & Line capabilities:** `BoxBorderEnabler`, `HorizontalLinePositionSetter`, `HorizontalLinePositioner`
- **Constraint layout delegation:** `SpecLayoutWrapper` + `LayoutToSpecs`
- **Backend-neutral measurement:** `TextMeasurer`, `TextMeasurerFunc`, `FaceMeasurer`, `BoxesToFlowItems`

## Relationship to Sibling Libraries

- **`golang-rich-text`** builds styled runs, inline images, and container decorators on top of these extension interfaces.
- **`golang-rpg-textbox`** composes `wordwrap` wrapping and pagination with `golang-frame` borders and animated reveal.
- **Custom renderers (SVG, PDF, Ebiten)** consume `LayoutPlan[T]` or `Line.Boxes()` directly without importing raster helpers.
