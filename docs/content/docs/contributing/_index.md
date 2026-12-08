---
title: "Contributing & Troubleshooting"
weight: 70
---

# Contributing & Troubleshooting

## Local Verification

```sh
go test -race ./...
go vet ./...
go build ./examples/...
```

For CLI scaffolding changes, run `go generate ./...` (backed by `github.com/arran4/go-subcommand/cmd/gosubc`).

## Building the Documentation Site

```sh
git submodule update --init --recursive
hugo --source docs --minify
python3 docs/scripts/verify-site.py
```

## Common Pitfalls

- **Non-zero `SubImage` bounds:** Remember `SubImage(r).Bounds().Min` equals `r.Min`, not `(0, 0)`.
- **Stale `Boxer` state across passes:** Call `Reset()` before re-wrapping the same wrapper or boxer instance.
- **Oversized single tokens:** A single token wider than `MaxWidth` is placed on its own line rather than looping infinitely; check line widths if strict clipping is required.
