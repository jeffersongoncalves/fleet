package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundleOf(t *testing.T) {
	app, err := bundleOf(filepath.Join("/Applications", "fleet.app", "Contents", "MacOS", "fleet"))
	if err != nil || app != filepath.Join("/Applications", "fleet.app") {
		t.Fatalf("got %q, %v", app, err)
	}
	if _, err := bundleOf(filepath.Join("/usr", "local", "bin", "fleet")); err == nil {
		t.Fatal("a bare binary is not a bundle")
	}
}

func TestSwap(t *testing.T) {
	dir := t.TempDir()
	app, fresh := filepath.Join(dir, "fleet.app"), filepath.Join(dir, "tmp", "fleet.app")
	for path, version := range map[string]string{app: "old", fresh: "new"} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "version"), []byte(version), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := swap(app, fresh); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(app, "version")); string(got) != "new" {
		t.Fatalf("bundle holds %q", got)
	}
	if _, err := os.Stat(app + ".old"); !os.IsNotExist(err) {
		t.Fatal("old bundle left behind")
	}

	// A missing new bundle puts the old one back.
	if err := swap(app, filepath.Join(dir, "missing.app")); err == nil {
		t.Fatal("expected an error")
	}
	if got, _ := os.ReadFile(filepath.Join(app, "version")); string(got) != "new" {
		t.Fatalf("bundle not restored, holds %q", got)
	}
}
