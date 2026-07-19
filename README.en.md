# LXP Go Local Provider

[中文主版本](README.md) | **English**

[![CI](https://github.com/loop-exchange-protocol/go-provider-local/actions/workflows/ci.yml/badge.svg)](https://github.com/loop-exchange-protocol/go-provider-local/actions/workflows/ci.yml)

Experimental Go local-content Providers for the Loop Exchange Protocol (LXP). This repository implements two independent v1 contracts:

- `file@v1` imports, materializes, and embeds one regular file.
- `filesystem@v1` exports a directory tree as a portable embedded tar payload and safely restores files, directories, and relative symlinks.

This repository contains Provider implementations only, not the LXP Engine or CLI. Interfaces, Artifact types, and the CAS Store come from [`go-sdk`](https://github.com/loop-exchange-protocol/go-sdk).

The published module depends on an explicit `go-sdk v0.x` alpha version and contains no local `replace`; the parent `go.work` composes adjacent repositories for development.

The official CLI does not inject these Providers, and they are outside the Git-only Production MVP. The current production example and conformance claim cover `git@v1` only.

## Usage

```go
import (
    localprovider "github.com/loop-exchange-protocol/go-provider-local"
    "github.com/loop-exchange-protocol/go-sdk/pkg/provider"
)

providers := []provider.Provider{
    localprovider.NewFile(),
    localprovider.NewFilesystem(),
}
```

Both Providers currently support the `embedded` distribution only and are leaf Providers: Plan, Materialize, Export, and Restore fail explicitly on nested-child context so child subtrees cannot be owned or packed twice. `filesystem@v1` also rejects absolute symlinks, symlinks escaping the Component root, and path-traversing archive entries.

The public alpha accepts Artifacts from trusted publishers only. These path checks are not a complete security sandbox for malicious Artifacts.

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
```

The public-alpha `v1` contract carries no backward-compatibility promise. Protocol changes must be synchronized with the specification repository and `go-sdk`.

## Provenance

This repository was split from the LXP public-alpha monorepo along implementation boundaries. See [PROVENANCE.en.md](PROVENANCE.en.md) for the source and split point.

See [LICENSE](LICENSE) for licensing terms.
