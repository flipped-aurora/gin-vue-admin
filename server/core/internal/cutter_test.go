package internal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemoveNDaysFolders(t *testing.T) {
	dir := t.TempDir()
	expired := time.Now().AddDate(0, 0, -10)
	for _, name := range []string{"2026-01-01", "2026-01-02", "2026-01-20"} {
		folder := filepath.Join(dir, name)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "info.log"), []byte("log"), 0o644); err != nil {
			t.Fatal(err)
		}
		if name != "2026-01-20" {
			if err := os.Chtimes(folder, expired, expired); err != nil {
				t.Fatal(err)
			}
		}
	}

	if err := removeNDaysFolders(dir, 7); err != nil {
		t.Errorf("removeNDaysFolders() error = %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "2026-01-20" {
		t.Errorf("remaining folders = %v, want only 2026-01-20", entries)
	}
}
