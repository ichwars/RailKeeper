package startup

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"railkeeper/backend/internal/infrastructure"
	"railkeeper/backend/internal/windowsinstall"
)

func TestWindowsSetupMigratesAndBacksUpData(t *testing.T) {
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	ctx := context.Background()
	local, source := t.TempDir(), t.TempDir()
	writeWindowsSetupFixture(t, source, "original account")
	data := filepath.Join(local, "RailKeeper", "data")
	backup, err := PrepareInstalledData(ctx, local, "0.3.1-beta.2", "zip", source)
	if err != nil || backup != "" {
		t.Fatalf("migrate the existing ZIP without altering it: backup=%q error=%v", backup, err)
	}
	for _, path := range []string{source, data} {
		assertWindowsSetupFixture(t, path, "original account")
	}

	backup, err = PrepareInstalledData(ctx, local, "0.3.1", "0.3.1-beta.2", "")
	if err != nil || backup == "" {
		t.Fatalf("make a recovery copy before an update: backup=%q error=%v", backup, err)
	}
	assertWindowsSetupFixture(t, filepath.Join(backup, "data"), "original account")
	version, err := os.ReadFile(filepath.Join(backup, "version.txt"))
	if err != nil || string(version) != "0.3.1-beta.2\n" {
		t.Fatalf("recovery copy doesn't identify the previous version: %q, %v", version, err)
	}

	conflict := t.TempDir()
	writeWindowsSetupFixture(t, conflict, "different account")
	if _, err := PrepareInstalledData(ctx, local, "0.3.1", "zip", conflict); err == nil {
		t.Fatal("two differing data sets must not be merged or overwritten")
	}
	assertWindowsSetupFixture(t, data, "original account")
	assertWindowsSetupFixture(t, conflict, "different account")
}

func TestWindowsSetupRemovesOnlyManagedDataWhenRequested(t *testing.T) {
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	local := t.TempDir()
	data := filepath.Join(local, "RailKeeper", "data")
	writeWindowsSetupFixture(t, data, "local account")
	profile := windowsinstall.ProfileRoot(local)
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	if err := RemoveInstalledProfile(local); err != nil {
		t.Fatal(err)
	}
	if _, err := ManagedWindowsData(local); err == nil {
		t.Fatal("the uninstaller must not offer to delete a folder the installed app has never used")
	}
	assertWindowsSetupFixture(t, data, "local account")
	if err := MarkInstalledDefaultData(RuntimeConfig{DataDir: data, StorageMode: StorageModeWindowsStandalone}, local); err != nil {
		t.Fatal(err)
	}

	t.Setenv("RAILKEEPER_DATA_DIR", t.TempDir())
	if err := RemoveManagedWindowsData(local); err == nil {
		t.Fatal("explicitly configured data must never be offered for deletion")
	}
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	release, err := windowsinstall.LockData(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveManagedWindowsData(local); err == nil {
		release()
		t.Fatal("a concurrently used data directory must not be deleted")
	}
	release()
	assertWindowsSetupFixture(t, data, "local account")
	if err := RemoveManagedWindowsData(local); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatalf("managed data should have been removed: %v", err)
	}
	if _, err := os.Stat(profile); !os.IsNotExist(err) {
		t.Fatalf("installed profile should have been removed: %v", err)
	}
}

func writeWindowsSetupFixture(t *testing.T, path, name string) {
	t.Helper()
	db, err := infrastructure.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE sample_local_account(name TEXT); INSERT INTO sample_local_account VALUES (?)", name); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "example-media.txt"), []byte(name), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertWindowsSetupFixture(t *testing.T, path, name string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(path, "example-media.txt"))
	if err != nil || string(content) != name {
		t.Fatalf("unexpected media in %s: %q, %v", path, content, err)
	}
	db, err := infrastructure.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var found string
	if err := db.QueryRow("SELECT name FROM sample_local_account").Scan(&found); err != nil || found != name {
		t.Fatalf("unexpected database content in %s: %q, %v", path, found, err)
	}
}
