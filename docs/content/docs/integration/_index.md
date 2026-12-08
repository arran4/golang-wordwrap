---
title: "Integration & Extension Interfaces"
weight: 50
---

# Integration & Extension Interfaces

External libraries extend `golang-wordwrap` through small exported interfaces without modifying its source or creating circular dependencies:

- **Wrapper option capabilities:** `BoxConfigAdder`, `FoldConfigAdder`, `HorizontalBlockPositionSetter`, `VerticalBlockPositionSetter`
- **Boxer & Folder capabilities:** `PostBoxOptionAdder` (`wordwrap.BoxBox`), `LineOptionAdder` (`BoxLine`, `HorizontalLinePosition`), `YOverflowSetter`, `PageBreakBoxSetter`
- **Box & Line capabilities:** `BoxBorderEnabler`, `HorizontalLinePositionSetter`, `HorizontalLinePositioner`
- **Constraint layout delegation:** `SpecLayoutWrapper` + `LayoutToSpecs`
- **Backend-neutral measurement:** `TextMeasurer`, `TextMeasurerFunc`, `FaceMeasurer`, `BoxesToFlowItems`, `LayoutFlow`

## Implementing `SpecLayoutWrapper`

Any external rich-text wrapper with `Reset()` and `TextToRect` automatically reuses `LayoutToSpecs`:

```go
var _ wordwrap.SpecLayoutWrapper = (*MyWrapper)(nil)

func (w *MyWrapper) TextToSpecs(opts ...wordwrap.SpecOption) (*wordwrap.LayoutResult, error) {
	return wordwrap.LayoutToSpecs(w, opts...)
}
```

## Forwarding Debug Borders via `PostBoxOptionAdder`

```go
type MyBoxer struct {
	postBoxOptions []func(wordwrap.Box)
}

func (b *MyBoxer) AddPostBoxOption(fn func(wordwrap.Box)) {
	if fn != nil {
		b.postBoxOptions = append(b.postBoxOptions, fn)
	}
}
```

## Relationship to Sibling Libraries

- **`golang-rich-text`** builds styled runs, inline images, and container decorators on top of `wordwrap`'s interfaces and maps its `document` IR onto `LayoutFlow`.
- **`golang-rpg-textbox`** composes `wordwrap` wrapping and pagination with `golang-frame` borders and grapheme reveal.
- **Print/vector renderers (PDF, SVG, Ebiten)** consume `LayoutPlan[T]` (`examples/measured_mm/main.go`) directly without importing raster helpers.
