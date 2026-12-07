package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gokins/gokins/comm"
)

func TestInitCache_CreatesFile(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	defer func() {
		comm.WorkPath = origWorkPath
		comm.BCache = origBCache
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	err := initCache()
	if err != nil {
		t.Fatalf("initCache failed: %v", err)
	}
	if comm.BCache == nil {
		t.Fatal("expected BCache to be initialized, got nil")
	}

	// Verify the cache file was created
	cachePath := filepath.Join(tmpDir, "cache.dat")
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Errorf("expected cache.dat to be created at %s", cachePath)
	}

	// Clean up
	if comm.BCache != nil {
		comm.BCache.Close()
	}
}

func TestInitCache_RemovesExistingFile(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	defer func() {
		comm.WorkPath = origWorkPath
		comm.BCache = origBCache
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	// Create a pre-existing cache file
	cachePath := filepath.Join(tmpDir, "cache.dat")
	if err := os.WriteFile(cachePath, []byte("old data"), 0640); err != nil {
		t.Fatalf("create pre-existing cache: %v", err)
	}

	err := initCache()
	if err != nil {
		t.Fatalf("initCache with existing file failed: %v", err)
	}
	if comm.BCache == nil {
		t.Fatal("expected BCache to be initialized, got nil")
	}

	// Verify old data was removed (file should be a fresh bolt DB, not the old content)
	info, err := os.Stat(cachePath)
	if err != nil {
		t.Fatalf("stat cache file: %v", err)
	}
	// Bolt creates a fresh DB with page-size allocation; the old "old data" string is gone.
	// We verify by checking the file isn't just the 8 bytes we wrote before.
	if info.Size() == 8 {
		t.Error("expected fresh bolt DB, file still contains old data")
	}

	if comm.BCache != nil {
		comm.BCache.Close()
	}
}

func TestInitCache_InvalidDirectory(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	defer func() {
		comm.WorkPath = origWorkPath
		comm.BCache = origBCache
	}()

	// Use a path where we can't create files (a file as directory)
	tmpDir := t.TempDir()
	blocker := filepath.Join(tmpDir, "blocked")
	if err := os.WriteFile(blocker, []byte("block"), 0600); err != nil {
		t.Fatalf("create blocker: %v", err)
	}
	comm.WorkPath = filepath.Join(blocker, "nonexistent")

	err := initCache()
	if err == nil {
		if comm.BCache != nil {
			comm.BCache.Close()
		}
		t.Fatal("expected error for invalid directory, got nil")
	}
}
