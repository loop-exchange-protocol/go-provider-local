package localprovider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/loop-exchange-protocol/go-sdk/pkg/bundle"
	"github.com/loop-exchange-protocol/go-sdk/pkg/protocol"
	"github.com/loop-exchange-protocol/go-sdk/pkg/provider"
	"github.com/loop-exchange-protocol/go-sdk/pkg/spec"
)

// File implements the file@v1 Provider contract.
type File struct{}

func NewFile() File { return File{} }

func (File) Name() string     { return "file" }
func (File) Contract() string { return "v1" }

func (File) Match(_ context.Context, path string) (int, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if info.Mode().IsRegular() {
		return 10, nil
	}
	return 0, nil
}

func (File) Plan(_ context.Context, ref protocol.ResolvedRef) (provider.Plan, error) {
	if len(ref.Children) != 0 {
		return provider.Plan{}, fmt.Errorf("file@v1 cannot contain nested child Components")
	}
	return provider.Plan{Actions: []string{"restore file payload"}, Requirements: ref.Requires}, nil
}

func (File) Distributions() []string                              { return []string{"embedded"} }
func (File) Activate(context.Context, protocol.ResolvedRef) error { return nil }

func (File) ExportComponent(_ context.Context, ref protocol.ResolvedRef, mode string, store bundle.Store) (spec.Component, error) {
	if len(ref.Children) != 0 {
		return spec.Component{}, fmt.Errorf("file@v1 cannot contain nested child Components")
	}
	if mode != "embedded" {
		return spec.Component{}, fmt.Errorf("file provider does not support %s distribution", mode)
	}
	digest, size, err := store.PutFile(ref.Materialized)
	if err != nil {
		return spec.Component{}, err
	}
	mediaType := ref.Metadata["media_type"]
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	return spec.Component{ID: ref.ID, Description: ref.Description, Path: ref.Path, Provider: "file", Contract: "v1", Config: ref.Config, Distribution: mode, Embedded: &spec.Embedded{Revision: digest, Payloads: map[string]spec.Payload{"content": {MediaType: mediaType, Digest: digest, Size: size}}}, Requires: ref.Requires, Metadata: ref.Metadata}, nil
}

func (File) Restore(_ context.Context, component spec.Component, store bundle.Store, target provider.MaterializeTarget) (protocol.ResolvedRef, error) {
	if len(target.Children) != 0 {
		return protocol.ResolvedRef{}, fmt.Errorf("file@v1 cannot contain nested child Components")
	}
	if component.Embedded == nil {
		return protocol.ResolvedRef{}, fmt.Errorf("file component %q has no embedded content", component.ID)
	}
	payload := component.Embedded.Payloads["content"]
	in, err := store.Open(payload.Digest)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(target.Path), 0o755); err != nil {
		return protocol.ResolvedRef{}, err
	}
	out, err := os.OpenFile(target.Path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return protocol.ResolvedRef{}, copyErr
	}
	if closeErr != nil {
		return protocol.ResolvedRef{}, closeErr
	}
	return protocol.ResolvedRef{ID: component.ID, Description: component.Description, Path: component.Path, Provider: "file", Contract: component.Contract, Config: component.Config, Revision: component.Embedded.Revision, PoolPath: target.Path, Materialized: target.Path, Metadata: component.Metadata, Requires: component.Requires}, nil
}

func (File) Resolve(_ context.Context, ref protocol.RefSpec) (protocol.ResolvedRef, error) {
	if ref.Selector.Path == "" {
		return protocol.ResolvedRef{}, fmt.Errorf("file ref %q missing selector.path", ref.ID)
	}
	path, err := filepath.Abs(ref.Selector.Path)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	if !info.Mode().IsRegular() {
		return protocol.ResolvedRef{}, fmt.Errorf("file ref %q must select a regular file", ref.ID)
	}
	digest, err := digestFile(path)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	return protocol.ResolvedRef{ID: ref.ID, Description: ref.Description, Path: ref.Path, Provider: "file", Contract: "v1", Config: ref.Config, Source: filepath.Base(path), Revision: digest, PoolPath: path, Metadata: ref.Metadata, Requires: ref.Requires}, nil
}

func (File) Materialize(_ context.Context, ref protocol.ResolvedRef, target provider.MaterializeTarget) (protocol.ResolvedRef, error) {
	if len(target.Children) != 0 {
		return protocol.ResolvedRef{}, fmt.Errorf("file@v1 cannot contain nested child Components")
	}
	if err := os.MkdirAll(filepath.Dir(target.Path), 0o755); err != nil {
		return protocol.ResolvedRef{}, err
	}
	if err := copyRegularFile(ref.PoolPath, target.Path); err != nil {
		return protocol.ResolvedRef{}, err
	}
	ref.Materialized = target.Path
	return ref, nil
}

func copyRegularFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func digestFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
