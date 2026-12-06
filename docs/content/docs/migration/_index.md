---
title: "Migration & Compatibility"
weight: 60
---

# Migration & Compatibility

## Preserved Compatibility

Existing consumers using `NewSimpleWrapper`, `SimpleWrapTextToImage`, `SimpleWrapTextToRect`, `TextToSpecs`, `NewContent`, and `util.OpenFont` continue to compile and behave consistently.

## Upgrading Custom Wrappers & Boxers

If your package implements a custom `Boxer`, `Folder`, `Line`, or `Wrapper`:

1. Implement `BoxConfigAdder` / `FoldConfigAdder` instead of relying on package-private methods.
2. Implement `PostBoxOptionAdder` on custom boxers so `wordwrap.BoxBox` applies cleanly.
3. Delegate `TextToSpecs` to `wordwrap.LayoutToSpecs(w, opts...)` via `SpecLayoutWrapper`.
4. Prefer `util.OpenOpenTypeFont` / `util.GetOpenTypeFace` over deprecated `*truetype.Font` helpers.
