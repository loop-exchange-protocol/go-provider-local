# Repository guide

[中文主版本](AGENTS.md) | **English**

This repository experimentally implements the Go `file@v1` and `filesystem@v1` Providers. The official CLI does not inject them, and they are outside the Git-only Production MVP.

- Keep Provider interfaces and protocol data types in `go-sdk`; do not duplicate them here.
- Do not add Engine or CLI behavior to this repository.
- Preserve the opaque Component-root boundary. File and Filesystem are leaf Providers and must fail on nested-child context rather than owning or packing a child subtree twice.
- Artifacts are trusted input only during public alpha, but every archive path and symlink must still be validated before writing.
- Never serialize machine-local absolute paths as portable Artifact state.
- Add Provider-level round-trip and hostile-input tests for behavior changes.
- Keep Chinese documentation primary and maintain the matching `.en.md` document.
- Run `go test ./...`, `go test -race ./...`, and `go vet ./...` before committing.
- Use Conventional Commits and preserve contributor attribution.
