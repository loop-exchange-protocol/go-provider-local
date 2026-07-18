package localprovider

import (
	"archive/tar"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/loop-exchange-protocol/go-sdk/pkg/bundle"
	"github.com/loop-exchange-protocol/go-sdk/pkg/protocol"
	"github.com/loop-exchange-protocol/go-sdk/pkg/provider"
	"github.com/loop-exchange-protocol/go-sdk/pkg/spec"
)

var (
	_ provider.Provider = File{}
	_ provider.Provider = Filesystem{}
)

func TestFileRoundTrip(t *testing.T) {
	ctx := context.Background()
	source := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(source, []byte("portable context\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := NewFile()
	resolved, err := p.Resolve(ctx, protocol.RefSpec{ID: "notes", Path: "notes.txt", Provider: "file", Contract: "v1", Selector: protocol.RefSelector{Path: source}})
	if err != nil {
		t.Fatal(err)
	}
	materialized := filepath.Join(t.TempDir(), "work", "notes.txt")
	resolved, err = p.Materialize(ctx, resolved, provider.MaterializeTarget{Path: materialized})
	if err != nil {
		t.Fatal(err)
	}
	store := bundle.Store{Root: t.TempDir()}
	component, err := p.ExportComponent(ctx, resolved, "embedded", store)
	if err != nil {
		t.Fatal(err)
	}
	restored := filepath.Join(t.TempDir(), "clone", "notes.txt")
	if _, err := p.Restore(ctx, component, store, provider.MaterializeTarget{Path: restored}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(restored)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "portable context\n" {
		t.Fatalf("restored content = %q", got)
	}
	if component.Provider != "file" || component.Contract != "v1" {
		t.Fatalf("identity = %s@%s", component.Provider, component.Contract)
	}
}

func TestFilesystemRoundTrip(t *testing.T) {
	ctx := context.Background()
	source := filepath.Join(t.TempDir(), "workspace")
	if err := os.MkdirAll(filepath.Join(source, "nested", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "nested", "data.txt"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nested/data.txt", filepath.Join(source, "current")); err != nil {
		t.Fatal(err)
	}
	store := bundle.Store{Root: t.TempDir()}
	p := NewFilesystem()
	component, err := p.ExportComponent(ctx, protocol.ResolvedRef{ID: "workspace", Path: "workspace", Provider: "filesystem", Contract: "v1", Materialized: source}, "embedded", store)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "workspace")
	if _, err := p.Restore(ctx, component, store, provider.MaterializeTarget{Path: target}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(target, "nested", "data.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "data" {
		t.Fatalf("restored content = %q", got)
	}
	link, err := os.Readlink(filepath.Join(target, "current"))
	if err != nil {
		t.Fatal(err)
	}
	if link != "nested/data.txt" {
		t.Fatalf("restored link = %q", link)
	}
	if info, err := os.Stat(filepath.Join(target, "nested", "empty")); err != nil || !info.IsDir() {
		t.Fatalf("empty directory was not restored: %v", err)
	}
}

func TestFilesystemRejectsEscapingSymlinkOnExport(t *testing.T) {
	root := filepath.Join(t.TempDir(), "workspace")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../secret", filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	_, err := NewFilesystem().ExportComponent(context.Background(), protocol.ResolvedRef{ID: "workspace", Path: "workspace", Materialized: root}, "embedded", bundle.Store{Root: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "escapes workdir") {
		t.Fatalf("expected escaping-link error, got %v", err)
	}
}

func TestFilesystemRejectsEscapingArchive(t *testing.T) {
	var data bytes.Buffer
	tw := tar.NewWriter(&data)
	body := []byte("secret")
	if err := tw.WriteHeader(&tar.Header{Name: "../outside", Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	store := bundle.Store{Root: t.TempDir()}
	digest, size, err := store.PutBytes(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	component := spec.Component{ID: "workspace", Path: "workspace", Provider: "filesystem", Contract: "v1", Embedded: &spec.Embedded{Revision: digest, Payloads: map[string]spec.Payload{"content": {MediaType: "application/vnd.lxp.filesystem.v1+tar", Digest: digest, Size: size}}}}
	_, err = NewFilesystem().Restore(context.Background(), component, store, provider.MaterializeTarget{Path: filepath.Join(t.TempDir(), "workspace")})
	if err == nil {
		t.Fatal("expected archive traversal to be rejected")
	}
}

func TestLocalProvidersFailClosedForNestedChildren(t *testing.T) {
	child := protocol.ChildComponent{ID: "child", Path: "nested", Provider: "git", Contract: "v1", Revision: strings.Repeat("a", 40)}
	for name, p := range map[string]provider.Provider{"file": NewFile(), "filesystem": NewFilesystem()} {
		t.Run(name, func(t *testing.T) {
			ref := protocol.ResolvedRef{ID: name, Path: name, Provider: name, Contract: "v1", Children: []protocol.ChildComponent{child}}
			if _, err := p.Plan(context.Background(), ref); err == nil {
				t.Fatal("nested Plan unexpectedly succeeded")
			}
			if _, err := p.ExportComponent(context.Background(), ref, "embedded", bundle.Store{Root: t.TempDir()}); err == nil {
				t.Fatal("nested Export unexpectedly succeeded")
			}
			if _, err := p.Materialize(context.Background(), ref, provider.MaterializeTarget{Path: filepath.Join(t.TempDir(), name), Children: []protocol.ChildComponent{child}}); err == nil {
				t.Fatal("nested Materialize unexpectedly succeeded")
			}
			component := spec.Component{ID: name, Path: name, Provider: name, Contract: "v1", Distribution: "embedded"}
			if _, err := p.Restore(context.Background(), component, bundle.Store{Root: t.TempDir()}, provider.MaterializeTarget{Path: filepath.Join(t.TempDir(), name), Children: []protocol.ChildComponent{child}}); err == nil {
				t.Fatal("nested Restore unexpectedly succeeded")
			}
		})
	}
}
