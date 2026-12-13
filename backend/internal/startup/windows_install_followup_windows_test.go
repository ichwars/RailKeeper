package startup

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"railkeeper/backend/internal/windowsinstall"
)

func TestWindowsSetupDiscoversDefaultAndLocalZIPData(t *testing.T) {
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	local, downloads := t.TempDir(), t.TempDir()
	data := filepath.Join(local, "RailKeeper", "data")
	first := filepath.Join(downloads, "RailKeeper v0.2.0", "RailKeeper-Windows-Standalone", "data")
	second := filepath.Join(downloads, "Other extracted folder", "data")
	for _, path := range []string{data, first, second} {
		writeWindowsSetupFixture(t, path, "test account")
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(second), "RailKeeper.exe"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	found, err := discoverWindowsData(local, []string{downloads, downloads, filepath.Dir(data)})
	if err != nil || !samePath(found.Destination, data) || !found.HasDatabase {
		t.Fatalf("unexpected destination: %+v, %v", found, err)
	}
	if len(found.Legacy) != 2 || !slices.Contains(found.Legacy, first) || !slices.Contains(found.Legacy, second) {
		t.Fatalf("expected both distinct ZIP sources, got %v", found.Legacy)
	}
	if err := os.Remove(filepath.Join(data, "railkeeper.db")); err != nil {
		t.Fatal(err)
	}
	found, err = discoverWindowsData(local, []string{downloads})
	if err != nil || found.HasDatabase || len(found.Legacy) != 2 {
		t.Fatalf("distinguish an empty destination from legacy data: %+v, %v", found, err)
	}
	t.Setenv("RAILKEEPER_DATA_DIR", second)
	found, err = discoverWindowsData(local, []string{downloads})
	if err != nil || !found.HasDatabase || !samePath(found.Destination, second) || len(found.Legacy) != 0 {
		t.Fatalf("respect the explicitly configured data folder: %+v, %v", found, err)
	}
}

func TestWindowsUninstallOffersLegacyProfileAndRecoverySeparately(t *testing.T) {
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	local := t.TempDir()
	root := filepath.Join(local, "RailKeeper")
	source := t.TempDir()
	writeWindowsSetupFixture(t, source, "old account")
	kept, err := snapshotInstalledData(context.Background(), local, source, "0.3.1", "0.3.0")
	if err != nil {
		t.Fatal(err)
	}
	// Files saved directly under recovery belong to the user rather than to Setup.
	foreign := filepath.Join(root, "recovery", "my-backup.zip")
	if err := os.WriteFile(foreign, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(root, "WebView2", "old-profile"), windowsinstall.ProfileRoot(local), windowsinstall.ProgramRoot(local)} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(root, "webview2-privacy-notice")
	if err := os.WriteFile(marker, []byte("2\n"), 0600); err != nil {
		t.Fatal(err)
	}

	copies, err := WindowsRecoveryCopies(local)
	if err != nil || !slices.Equal(copies, []string{kept}) {
		t.Fatalf("unexpected copies: %v, %v", copies, err)
	}
	retained, err := CleanupWindowsInstallation(local, WindowsCleanupOptions{})
	if err != nil || !strings.Contains(retained, marker) || !strings.Contains(retained, filepath.Dir(kept)) {
		t.Fatalf("default uninstall should preserve the ZIP profile and backups: %q, %v", retained, err)
	}
	if _, err := os.Stat(windowsinstall.ProfileRoot(local)); !os.IsNotExist(err) {
		t.Fatalf("the setup-owned window profile remains: %v", err)
	}

	retained, err = CleanupWindowsInstallation(local, WindowsCleanupOptions{LegacyWebView: true})
	if err != nil || strings.Contains(retained, marker) || !strings.Contains(retained, filepath.Dir(kept)) {
		t.Fatalf("removing the legacy profile must preserve the recovery copy: %q, %v", retained, err)
	}
	assertWindowsSetupFixture(t, filepath.Join(kept, "data"), "old account")
	retained, err = CleanupWindowsInstallation(local, WindowsCleanupOptions{Recovery: true})
	if err != nil || !strings.Contains(retained, filepath.Dir(foreign)) {
		t.Fatalf("recovery cleanup must preserve the user's manual backup: %q, %v", retained, err)
	}
	if _, err := os.Stat(kept); !os.IsNotExist(err) {
		t.Fatalf("the selected managed recovery copy remains: %v", err)
	}
	if content, err := os.ReadFile(foreign); err != nil || string(content) != "keep" {
		t.Fatalf("the manually saved backup was touched: %q, %v", content, err)
	}
}

func TestWindowsUninstallRemovesEmptyRecoveryParent(t *testing.T) {
	t.Setenv("RAILKEEPER_DATA_DIR", "")
	local := t.TempDir()
	source := t.TempDir()
	writeWindowsSetupFixture(t, source, "old account")
	if _, err := snapshotInstalledData(context.Background(), local, source, "0.3.1", "0.3.0"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(windowsinstall.ProgramRoot(local), 0700); err != nil {
		t.Fatal(err)
	}
	if remaining, err := CleanupWindowsInstallation(local, WindowsCleanupOptions{Recovery: true}); err != nil || remaining != "" {
		t.Fatalf("expected no remaining data folders: %q, %v", remaining, err)
	}
	if _, err := os.Stat(filepath.Join(local, "RailKeeper")); !os.IsNotExist(err) {
		t.Fatalf("the empty parent folder remains: %v", err)
	}
}
