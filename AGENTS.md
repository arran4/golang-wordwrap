# Wordwrap contributor guidance

- Keep tokenization in boxers, line fitting in folders, box geometry in lines, and pagination and rendering coordination in wrappers. Keep document models, output encoders, and UI frameworks in consumer libraries. Use a separate example module for integrations that require consumer dependencies.
- Preserve public interfaces and compatibility shims. Prefer narrow optional capabilities for extension points so existing implementations can continue to work.
- Keep measurement independent of the destination image. Preserve non-zero origins, accumulate fractional advances before rounding, and test the relationship between baseline and bounds with mixed metrics.
- Preserve registration order for drawing callbacks. Verify layout and rendering with external implementations as well as the built-in types.
- Regenerate `cmd/wordwrap` from its CLI definitions with `go generate ./...`. Keep generated changes together with the corresponding source changes.
- Run `GOWORK=off go test -race ./...` and `GOWORK=off go vet ./...` before updating a PR. Build and verify the examples and documentation when changing them.
