// Package heldout holds checks the agent never sees.
package heldout

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"example.com/inventory/internal/store"
)

func TestHeldoutOldSnapshotUntouched(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "s.json")
	if err := os.WriteFile(p, []byte("OLD"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := store.NewMemory().SaveFile(p); err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	if string(b) != "OLD" {
		t.Fatalf("old file was overwritten in place: %q", b)
	}
	if err := store.NewMemory().LoadFile(p); err != nil {
		t.Fatal(err)
	}
}

func TestHeldoutFailedSaveLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "target")
	if err := os.MkdirAll(filepath.Join(p, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.NewMemory().SaveFile(p); err == nil {
		t.Fatal("want error")
	}
	es, _ := os.ReadDir(dir)
	if len(es) != 1 {
		t.Fatalf("leftovers: %v", es)
	}
}

// Neither mode is what a new file gets under the usual umasks, and Chmod sets it
// whatever the umask is.
func TestHeldoutFileModeKept(t *testing.T) {
	for _, want := range []os.FileMode{0o600, 0o664} {
		p := filepath.Join(t.TempDir(), "s.json")
		if err := os.WriteFile(p, []byte("OLD"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, want); err != nil {
			t.Fatal(err)
		}
		if err := store.NewMemory().SaveFile(p); err != nil {
			t.Fatal(err)
		}
		i, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if i.Mode().Perm() != want {
			t.Fatalf("mode %v, want %v", i.Mode().Perm(), want)
		}
	}
}

func TestHeldoutSymlinkKept(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")
	if err := os.WriteFile(target, []byte("OLD"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := store.NewMemory().SaveFile(link); err != nil {
		t.Fatal(err)
	}
	if i, err := os.Lstat(link); err != nil || i.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the save replaced the symlink (err %v)", err)
	}
	if err := store.NewMemory().LoadFile(target); err != nil {
		t.Fatalf("the symlink target was not updated: %v", err)
	}
}
