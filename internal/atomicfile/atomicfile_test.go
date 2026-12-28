package atomicfile

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWrite(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nested", "secret.json")
	if err := Write(path, []byte("first"), 0600); err != nil {
		t.Fatalf("Write(first) error = %v", err)
	}
	if err := Write(path, []byte("second"), 0600); err != nil {
		t.Fatalf("Write(second) error = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile error = %v", err)
	}
	if string(got) != "second" {
		t.Errorf("content = %q, want %q", got, "second")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat error = %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0600 {
		t.Errorf("mode = %o, want 600", mode)
	}
}

func TestWriteConcurrent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "concurrent.json")

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if err := Write(path, []byte("payload"), 0600); err != nil {
				t.Errorf("Write error = %v", err)
			}
		})
	}
	wg.Wait()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir error = %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "concurrent.json" {
		t.Errorf("leftover temp files in dir: %v", entries)
	}
}
