---
title: "Migration & Compatibility"
weight: 60
---

# Migration & Compatibility

## Preserved Compatibility

Existing consumers using `NewSimpleWrapper`, `SimpleWrapTextToImage`, `SimpleWrapTextToRect`, `TextToSpecs`, `NewContent`, and `util.OpenFont` continue to compile and behave consistently.

### Legacy `freetype` Retention Rationale

`util/font.go` retains deprecated `util.OpenFont` (`*truetype.Font`) and `util.GetFontFace` strictly because downstream public consumers (`github.com/arran4/cards` via `draw2d` and existing `golang-wordwrap` callers) still compile against `*truetype.Font`. New callers must use `util.OpenOpenTypeFont`, `util.GetOpenTypeFace`, or `util.GetFace` (`golang.org/x/image/font/opentype`).

## Migrating Font Loading to `opentype`

Before (deprecated):

```go
ttf, err := util.OpenFont("goregular")
face := util.GetFontFace(14, 96, ttf)
```

After (`opentype`):

```go
face, err := util.GetFace("goregular", 14, 96)
```

Or with parsed `*opentype.Font`:

```go
otf, err := util.OpenOpenTypeFont("goregular")
face, err := util.GetOpenTypeFace(14, 96, otf)
```

## Upgrading Custom Wrappers & Boxers

1. Implement `BoxConfigAdder` / `FoldConfigAdder` instead of relying on package-private methods.
2. Implement `PostBoxOptionAdder` on custom boxers so `wordwrap.BoxBox` applies cleanly.
3. Delegate `TextToSpecs` to `wordwrap.LayoutToSpecs(w, opts...)` via `SpecLayoutWrapper` and expose `Reset()`.

## Rich-Text Transition Boundary (`#49` Compatibility Policy)

The `v0.1.0` cycle is strictly additive with **zero breaking removals**:

- **Permanently in `golang-wordwrap`:** Plain/core wrapping (`SimpleWrapper`, `SimpleBoxer`, `SimpleFolder`), capability interfaces (`BoxConfigAdder`, `FoldConfigAdder`, `PostBoxOptionAdder`, `SpecLayoutWrapper`), generic constraint solving (`LayoutToSpecs`), backend-neutral flow layout (`TokenizeFlow`, `LayoutFlow`), `RowBox`/`MinSizeBox`/`LineBreakBox`, alignment/overflow/pagination modes, and `DrawOption` / `BoxPositionStats`.
- **Staged future migration target (`golang-rich-text`):** Styled spans, inline images, text decorations, and rich documents have dedicated replacements in `github.com/arran4/golang-rich-text/richtext` (`NewRichWrapper`, `RichBoxer`, `TextColor`, `BgColor`, `Underline`, `Strikethrough`, `Group`, `Container`, `ImageContent`, `DecorationBox`, `AlignedBox`) and `github.com/arran4/golang-rich-text/document` (`Document`, `LayoutDocument`). Legacy rich helpers in `golang-wordwrap` remain supported throughout the transition period until downstream consumers verify parity against published `golang-rich-text` releases.
