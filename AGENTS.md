# AGENTS.md — `arran4/golang-wordwrap`

Guidance for contributors and coding agents working in this repository.

## Core Boundaries & Compatibility
- `golang-wordwrap` is the **plain-text wrapping, generic layout, pagination, and positional layout** library. Keep it lightweight and free of rich-document models, PDF/SVG encoders, or UI framework dependencies.
- Never make `golang-wordwrap` depend on `github.com/arran4/golang-rich-text` (including in root `go.mod` tests). Place joint integration examples in separate nested example sub-modules if needed.
- Preserve existing public APIs (`SimpleWrapper`, `SimpleBoxer`, `SimpleFolder`, `SimpleLine`, `TextToSpecs`, `Content`, `DecorationBox`, `ImageBox`) and compatibility shims until rich-text deprecation gates are explicitly executed.

## Layout & Coordinate Invariants
- Coordinate origins may be non-zero (`r.Min`, `LayoutConfig.OriginX/Y`, `TiledImage` bounds). Always preserve origin offsets and test non-zero origins explicitly.
- `DrawOption` (`SourceImageMapper`, `BoxRecorder`, `BoxDrawMap`) registrations must compose in order rather than overwrite earlier options.
- Option capability hooks (`BoxConfigAdder`, `FoldConfigAdder`, `PostBoxOptionAdder`, `LineOptionAdder`, `YOverflowSetter`, `PageBreakBoxSetter`) are narrow interfaces; keep new contracts optional so existing `Box`/`Boxer`/`Folder`/`Line` implementations do not break.
- `LayoutFlow` and `TextMeasurer` must remain allocation-free with respect to raster `image.Image` surfaces so print and vector consumers can measure and position deterministically.

## Generated Files & Verification
- `cmd/wordwrap` is generated via `arran4/go-subcommand` (`go generate ./...`). Never hand-edit generated CLI scaffolding without updating the generator definitions.
- Keep `AGENTS.md`, `readme.md`, and `docs/` focused on user/contributor guidance — do not commit devlogs, transcripts, or scratch plan files.
- Always run `GOWORK=off go test -race ./...` and `GOWORK=off go vet ./...` before opening or updating PRs.
