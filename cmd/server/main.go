package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"accounts-app/internal/accounts"
	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || (os.Args[1] != "setup" && os.Args[1] != "healthcheck") {
			return fmt.Errorf("usage: todo [setup|healthcheck]")
		}
		if os.Args[1] == "healthcheck" {
			return healthcheck()
		}
	}
	path := os.Getenv("APP_DB_PATH")
	if path == "" {
		path = "./data/app.sqlite"
	}
	db, err := openDatabase(path)
	if err != nil {
		return err
	}
	defer db.Close()
	if len(os.Args) == 2 {
		return setup(db)
	}
	secureCookie := os.Getenv("APP_COOKIE_SECURE") == "true"
	setupToken := os.Getenv("APP_SETUP_TOKEN")
	handler := accounts.NewHandler(db, secureCookie, setupToken)
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()
	log.Printf("account service listening on %s", addr)
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		// Leave time for SQLite to close before Docker's default stop timeout.
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func openDatabase(path string) (*sql.DB, error) {
	return openDatabaseWithin(path, string(filepath.Separator))
}

// openDatabaseWithin shares startup logic; production validates ancestors to /,
// while isolated tests can set their private temporary directory as the boundary.
func openDatabaseWithin(path, trustedRoot string) (*sql.DB, error) {
	preparedPath, err := prepareDatabasePathWithin(path, trustedRoot)
	if err != nil {
		return nil, err
	}
	dsn, err := accounts.SQLiteDSN(preparedPath)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := accounts.Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func prepareDatabasePath(path string) (string, error) {
	return prepareDatabasePathWithin(path, string(filepath.Separator))
}

func prepareDatabasePathWithin(path, trustedRoot string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	absoluteRoot, err := filepath.Abs(trustedRoot)
	if err != nil {
		return "", err
	}
	directory := filepath.Dir(absolutePath)
	if !pathWithinRoot(directory, absoluteRoot) {
		return "", fmt.Errorf("database directory %q is outside trusted root %q", directory, absoluteRoot)
	}
	if err := ensurePrivateDirectory(directory, absoluteRoot); err != nil {
		return "", err
	}

	info, err := os.Lstat(absolutePath)
	if err == nil {
		if err := validateDatabaseFile(info, absolutePath); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}

	file, err := os.OpenFile(absolutePath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return "", err
	}
	info, err = file.Stat()
	if err != nil {
		_ = file.Close()
		return "", err
	}
	if err := validateDatabaseFile(info, absolutePath); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	return absolutePath, nil
}

func ensurePrivateDirectory(directory, trustedRoot string) error {
	var missing []string
	current := directory
	for {
		info, err := os.Lstat(current)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("database directory path %q must not contain symlinks", current)
			}
			if !info.IsDir() {
				return fmt.Errorf("database path ancestor %q is not a directory", current)
			}
			break
		}
		if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return fmt.Errorf("database directory %q has no existing trusted ancestor", directory)
		}
		missing = append(missing, current)
		current = parent
	}
	if !pathWithinRoot(current, trustedRoot) {
		return fmt.Errorf("database directory ancestor %q is outside trusted root %q", current, trustedRoot)
	}
	if err := validateTrustedDirectory(current, trustedRoot, false); err != nil {
		return err
	}
	for i := len(missing) - 1; i >= 0; i-- {
		if err := os.Mkdir(missing[i], 0700); err != nil {
			return err
		}
		if err := validateTrustedDirectory(missing[i], trustedRoot, true); err != nil {
			return err
		}
	}
	return validateTrustedDirectory(directory, trustedRoot, true)
}

func validateTrustedDirectory(directory, trustedRoot string, privateLeaf bool) error {
	current := filepath.Clean(directory)
	trustedRoot = filepath.Clean(trustedRoot)
	effectiveUID := uint32(os.Geteuid())
	for {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("database path ancestor %q must be a directory, not a symlink", current)
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("cannot verify owner of database path ancestor %q", current)
		}
		if current == directory && privateLeaf {
			if stat.Uid != effectiveUID || info.Mode().Perm()&0077 != 0 {
				return fmt.Errorf("database directory %q must be owned by the service user and have no group/other permissions", current)
			}
		} else {
			if stat.Uid != effectiveUID && stat.Uid != 0 {
				return fmt.Errorf("database path ancestor %q has untrusted owner uid %d (service uid %d)", current, stat.Uid, effectiveUID)
			}
			if info.Mode().Perm()&0022 != 0 && !(info.Mode()&os.ModeSticky != 0 && (stat.Uid == 0 || stat.Uid == effectiveUID)) {
				return fmt.Errorf("database path ancestor %q is writable by group/others", current)
			}
		}
		if current == trustedRoot {
			return nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return fmt.Errorf("database path %q does not reach trusted root %q", directory, trustedRoot)
		}
		current = parent
	}
}

func pathWithinRoot(path, root string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func validateDatabaseFile(info os.FileInfo, path string) error {
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("database path %q must be a regular non-symlink file", path)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("database file %q must be owned by the service user", path)
	}
	if stat.Nlink != 1 {
		return fmt.Errorf("database file %q must not have hard links", path)
	}
	return nil
}
