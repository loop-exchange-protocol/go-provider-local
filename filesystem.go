package localprovider

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/loop-exchange-protocol/go-sdk/pkg/bundle"
	"github.com/loop-exchange-protocol/go-sdk/pkg/protocol"
	"github.com/loop-exchange-protocol/go-sdk/pkg/provider"
	"github.com/loop-exchange-protocol/go-sdk/pkg/spec"
)

// Filesystem implements the filesystem@v1 Provider contract.
type Filesystem struct{}

func NewFilesystem() Filesystem { return Filesystem{} }

func (Filesystem) Name() string     { return "filesystem" }
func (Filesystem) Contract() string { return "v1" }

func (Filesystem) Match(_ context.Context, path string) (int, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if info.IsDir() {
		return 10, nil
	}
	return 0, nil
}

func (Filesystem) Plan(_ context.Context, ref protocol.ResolvedRef) (provider.Plan, error) {
	if len(ref.Children) != 0 {
		return provider.Plan{}, fmt.Errorf("filesystem@v1 does not support nested child Components")
	}
	return provider.Plan{Actions: []string{"restore filesystem payload"}, Requirements: ref.Requires}, nil
}

func (Filesystem) Distributions() []string { return []string{"embedded"} }
func (Filesystem) Resolve(context.Context, protocol.RefSpec) (protocol.ResolvedRef, error) {
	return protocol.ResolvedRef{}, fmt.Errorf("filesystem Components are registered from a Session path")
}
func (Filesystem) Materialize(context.Context, protocol.ResolvedRef, provider.MaterializeTarget) (protocol.ResolvedRef, error) {
	return protocol.ResolvedRef{}, fmt.Errorf("filesystem Components materialize only from an Artifact")
}
func (Filesystem) Activate(context.Context, protocol.ResolvedRef) error { return nil }

func (Filesystem) ExportComponent(_ context.Context, ref protocol.ResolvedRef, mode string, store bundle.Store) (spec.Component, error) {
	if len(ref.Children) != 0 {
		return spec.Component{}, fmt.Errorf("filesystem@v1 does not support nested child Components")
	}
	if mode != "embedded" {
		return spec.Component{}, fmt.Errorf("filesystem provider does not support %s distribution", mode)
	}
	payload, err := exportFilesystemComponent(ref, store)
	if err != nil {
		return spec.Component{}, err
	}
	return spec.Component{ID: ref.ID, Description: ref.Description, Path: ref.Path, Provider: "filesystem", Contract: "v1", Config: ref.Config, Distribution: "embedded", Embedded: &spec.Embedded{Revision: payload.Digest, Payloads: map[string]spec.Payload{"content": payload}}, Requires: ref.Requires, Metadata: ref.Metadata}, nil
}

func (Filesystem) Restore(ctx context.Context, component spec.Component, store bundle.Store, target provider.MaterializeTarget) (protocol.ResolvedRef, error) {
	if len(target.Children) != 0 {
		return protocol.ResolvedRef{}, fmt.Errorf("filesystem@v1 does not support nested child Components")
	}
	if component.Embedded == nil {
		return protocol.ResolvedRef{}, fmt.Errorf("filesystem component %q has no embedded content", component.ID)
	}
	return importFilesystemComponent(ctx, component, store, target.Path)
}

func exportFilesystemComponent(ref protocol.ResolvedRef, store bundle.Store) (spec.Payload, error) {
	tmp, err := os.CreateTemp("", "lxp-filesystem-*.tar")
	if err != nil {
		return spec.Payload{}, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	tw := tar.NewWriter(tmp)
	root := ref.Materialized
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(filepath.Dir(root), path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		var link string
		if info.Mode()&os.ModeSymlink != 0 {
			link, err = os.Readlink(path)
			if err != nil {
				return err
			}
			if err := validateWorkspaceLink(rel, link); err != nil {
				return err
			}
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		header.Name = rel
		if info.IsDir() {
			header.Mode = 0o755
		} else {
			header.Mode = 0o644
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(tw, f)
			closeErr := f.Close()
			if copyErr != nil {
				return copyErr
			}
			return closeErr
		}
		if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("filesystem component %q has unsupported entry %q", ref.ID, rel)
		}
		return nil
	})
	if err == nil {
		err = tw.Close()
	} else {
		_ = tw.Close()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return spec.Payload{}, err
	}
	digest, size, err := store.PutFile(name)
	if err != nil {
		return spec.Payload{}, err
	}
	return spec.Payload{MediaType: "application/vnd.lxp.filesystem.v1+tar", Digest: digest, Size: size}, nil
}

func importFilesystemComponent(_ context.Context, component spec.Component, store bundle.Store, target string) (protocol.ResolvedRef, error) {
	payload, ok := component.Embedded.Payloads["content"]
	if !ok {
		return protocol.ResolvedRef{}, fmt.Errorf("filesystem component %q has no content payload", component.ID)
	}
	f, err := store.Open(payload.Digest)
	if err != nil {
		return protocol.ResolvedRef{}, err
	}
	defer f.Close()
	tr := tar.NewReader(f)
	parent := filepath.Dir(target)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return protocol.ResolvedRef{}, err
		}
		dst, err := bundle.SafeJoin(parent, h.Name)
		if err != nil {
			return protocol.ResolvedRef{}, err
		}
		if dst != target && !strings.HasPrefix(dst, target+string(filepath.Separator)) {
			return protocol.ResolvedRef{}, fmt.Errorf("filesystem entry %q escapes component", h.Name)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return protocol.ResolvedRef{}, err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return protocol.ResolvedRef{}, err
			}
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
			if err != nil {
				return protocol.ResolvedRef{}, err
			}
			_, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return protocol.ResolvedRef{}, copyErr
			}
			if closeErr != nil {
				return protocol.ResolvedRef{}, closeErr
			}
		case tar.TypeSymlink:
			if err := validateWorkspaceLink(h.Name, h.Linkname); err != nil {
				return protocol.ResolvedRef{}, err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return protocol.ResolvedRef{}, err
			}
			if err := os.Symlink(filepath.FromSlash(h.Linkname), dst); err != nil {
				return protocol.ResolvedRef{}, err
			}
		default:
			return protocol.ResolvedRef{}, fmt.Errorf("unsupported filesystem archive entry %q", h.Name)
		}
	}
	return protocol.ResolvedRef{ID: component.ID, Description: component.Description, Path: component.Path, Provider: "filesystem", Contract: component.Contract, Config: component.Config, Revision: component.Embedded.Revision, PoolPath: target, Materialized: target, Requires: component.Requires, Metadata: component.Metadata}, nil
}

func validateWorkspaceLink(path, target string) error {
	if target == "" || filepath.IsAbs(filepath.FromSlash(target)) {
		return fmt.Errorf("workspace symlink %q has unsafe target %q", path, target)
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(filepath.FromSlash(path)), filepath.FromSlash(target)))
	if resolved == ".." || strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
		return fmt.Errorf("workspace symlink %q escapes workdir", path)
	}
	return nil
}
