package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenDatabaseUsesProtectedConfiguredPath(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "private", "account ? #.sqlite")
	db, err := openDatabaseWithin(path, root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("configured database file: %v", err)
	}
	if fileInfo.Mode().Perm() != 0600 {
		t.Fatalf("database file permissions = %04o, want 0600", fileInfo.Mode().Perm())
	}
	var sequence int
	var databaseName, databasePath string
	if err := db.QueryRow("PRAGMA database_list").Scan(&sequence, &databaseName, &databasePath); err != nil {
		t.Fatal(err)
	}
	expectedPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if databaseName != "main" || databasePath != expectedPath {
		t.Fatalf("SQLite opened %q at %q, want main at %q", databaseName, databasePath, expectedPath)
	}
	var migrationCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 1").Scan(&migrationCount); err != nil {
		t.Fatal(err)
	}
	if migrationCount != 1 {
		t.Fatalf("schema migrations at configured path = %d, want 1", migrationCount)
	}
}

func TestPrepareDatabasePathCreatesPrivateDirectoryAndFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "private", "app.sqlite")
	preparedPath, err := prepareDatabasePathWithin(path, root)
	if err != nil {
		t.Fatal(err)
	}
	if preparedPath != path {
		t.Fatalf("prepared path = %q, want %q", preparedPath, path)
	}
	directoryInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if directoryInfo.Mode().Perm()&0077 != 0 {
		t.Fatalf("database directory permissions = %04o; want no group/other access", directoryInfo.Mode().Perm())
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fileInfo.Mode().Perm() != 0600 {
		t.Fatalf("database file permissions = %04o, want 0600", fileInfo.Mode().Perm())
	}
}

func TestPrepareDatabasePathRejectsDatabaseSymlink(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "target.sqlite")
	if err := os.WriteFile(target, []byte("leave unchanged"), 0644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted a database symlink")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0644 {
		t.Fatalf("symlink target permissions changed to %04o", info.Mode().Perm())
	}
}

func TestPrepareDatabasePathRejectsHardlinkedDatabase(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "original.sqlite")
	if err := os.WriteFile(target, []byte("do not chmod a hardlink"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if err := os.Link(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted a hard-linked database")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("hard-link target permissions changed to %04o", info.Mode().Perm())
	}
}

func TestPrepareDatabasePathTightensExistingDatabaseFile(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if err := os.WriteFile(path, []byte("test database"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDatabasePathWithin(path, root); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("existing database permissions = %04o, want 0600", info.Mode().Perm())
	}
}

func TestPrepareDatabasePathRejectsNonRegularDatabase(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted a directory as a database file")
	}
}

func TestPrepareDatabasePathRejectsUntrustedWritableAncestor(t *testing.T) {
	root := t.TempDir()
	shared := filepath.Join(root, "shared")
	if err := os.Mkdir(shared, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0777); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(shared, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted an untrusted writable ancestor")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("database file state after rejected path: stat error = %v, want not exist", err)
	}
}

func TestPrepareDatabasePathChecksBeforeCreatingMissingDirectories(t *testing.T) {
	root := t.TempDir()
	shared := filepath.Join(root, "shared")
	if err := os.Mkdir(shared, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0777); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(shared, "not-created", "nested", "app.sqlite")
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted an untrusted ancestor")
	}
	if _, err := os.Stat(filepath.Join(shared, "not-created")); !os.IsNotExist(err) {
		t.Fatalf("untrusted path created directories before rejection: stat error = %v", err)
	}
}

func TestPrepareDatabasePathChecksAboveStickyDirectory(t *testing.T) {
	root := t.TempDir()
	shared := filepath.Join(root, "shared")
	if err := os.Mkdir(shared, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0777); err != nil {
		t.Fatal(err)
	}
	sticky := filepath.Join(shared, "sticky")
	if err := os.Mkdir(sticky, 01777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sticky, 01777); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(sticky, "private")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if _, err := prepareDatabasePathWithin(path, root); err == nil || !strings.Contains(err.Error(), "writable by group/others") {
		t.Fatalf("path beneath sticky directory error = %v, want writable-ancestor rejection", err)
	}
}

func TestPrepareDatabasePathRejectsSharedDirectoryBeforeCreatingFile(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "shared")
	if err := os.Mkdir(directory, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(directory, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "app.sqlite")
	if _, err := prepareDatabasePathWithin(path, root); err == nil {
		t.Fatal("prepareDatabasePath accepted a directory accessible by group/others")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("database file state after rejected path: stat error = %v, want not exist", err)
	}
}
