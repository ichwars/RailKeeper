package startup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"railkeeper/backend/internal/releaseversion"
	"railkeeper/backend/internal/windowsinstall"
)

type WindowsCleanupOptions struct {
	DefaultData   bool
	LegacyWebView bool
	Recovery      bool
}

var recoveryCopyName = regexp.MustCompile("^before-(.+)-[0-9]+$")

func LegacyWindowsWebView(local string) ([]string, error) {
	root := filepath.Join(local, "RailKeeper")
	profile := filepath.Join(root, "WebView2")
	if err := windowsinstall.RejectReparse(profile); err != nil {
		return nil, err
	}
	var paths []string
	if info, err := os.Stat(profile); err == nil && info.IsDir() {
		paths = append(paths, profile)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	marker := filepath.Join(root, "webview2-privacy-notice")
	if exists, err := regularFileExists(marker); err != nil {
		return nil, err
	} else if exists {
		paths = append(paths, marker)
	}
	return paths, nil
}

func WindowsRecoveryCopies(local string) ([]string, error) {
	root := filepath.Join(local, "RailKeeper", "recovery")
	if err := windowsinstall.RejectReparse(root); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var copies []string
	for _, entry := range entries {
		match := recoveryCopyName.FindStringSubmatch(entry.Name())
		if !entry.IsDir() || len(match) != 2 || !releaseversion.Valid(match[1]) {
			continue
		}
		path := filepath.Join(root, entry.Name())
		data := filepath.Join(path, "data")
		if windowsinstall.RejectReparse(data) != nil {
			continue
		}
		db, _ := regularFileExists(filepath.Join(data, "railkeeper.db"))
		version, _ := regularFileExists(filepath.Join(path, "version.txt"))
		receipt, _ := regularFileExists(filepath.Join(data, legacyMigrationReceiptName))
		if !db || !version || !receipt {
			continue
		}
		if saved, err := readMigrationReceipt(data); err == nil && saved != nil {
			copies = append(copies, path)
		}
	}
	return copies, nil
}

func CleanupWindowsInstallation(local string, options WindowsCleanupOptions) (string, error) {
	if err := ValidateWindowsTree(windowsinstall.ProgramRoot(local)); err != nil {
		return "", err
	}
	if options.LegacyWebView || options.Recovery {
		if err := windowsinstall.CheckOldProcesses(); err != nil {
			return "", err
		}
	}
	var profiles, copies []string
	var err error
	if options.LegacyWebView {
		if profiles, err = LegacyWindowsWebView(local); err != nil {
			return "", err
		}
	}
	if options.Recovery {
		if copies, err = WindowsRecoveryCopies(local); err != nil {
			return "", err
		}
	}
	if err := validateCleanupPaths(slices.Concat(profiles, copies)); err != nil {
		return "", err
	}
	if options.DefaultData {
		if err := RemoveManagedWindowsData(local); err != nil {
			return "", err
		}
	}
	if err := RemoveInstalledProfile(local); err != nil {
		return "", err
	}
	for _, path := range profiles {
		if filepath.Base(path) == "WebView2" {
			err = removeWindowsTree(path)
		} else {
			err = os.Remove(path)
		}
		if err != nil {
			return "", err
		}
	}
	for _, path := range copies {
		release, err := windowsinstall.LockData(filepath.Join(path, "data"))
		if err != nil {
			return "", err
		}
		err = removeWindowsTree(path)
		release()
		if err != nil {
			return "", err
		}
	}
	root := filepath.Join(local, "RailKeeper")
	if options.Recovery {
		removeEmptyWindowsFolder(filepath.Join(root, "recovery"))
	}
	removeEmptyWindowsFolder(root)
	return existingWindowsDataPaths(root), nil
}

func validateCleanupPaths(paths []string) error {
	configured := windowsinstall.ConfiguredData()
	if len(paths) > 0 && configured != "" {
		canonical, err := windowsinstall.CanonicalPath(configured)
		if err != nil {
			return err
		}
		for _, path := range paths {
			target, err := windowsinstall.CanonicalPath(path)
			if err != nil {
				return err
			}
			if windowsinstall.Overlap(canonical, target) {
				return fmt.Errorf("cleanup overlaps a configured RailKeeper data folder: %s", path)
			}
		}
	}
	for _, path := range paths {
		if err := ValidateWindowsTree(path); err != nil {
			return err
		}
	}
	return nil
}

func removeEmptyWindowsFolder(path string) {
	if windowsinstall.RejectReparse(path) != nil {
		return
	}
	if contents, err := os.ReadDir(path); err == nil && len(contents) == 0 {
		_ = os.Remove(path)
	}
}

func existingWindowsDataPaths(root string) string {
	existing := []string{}
	for _, path := range []string{
		filepath.Join(root, "data"), filepath.Join(root, "recovery"), filepath.Join(root, "WebView2"),
		filepath.Join(root, "webview2-privacy-notice"), windowsinstall.ConfiguredData(),
	} {
		if filepath.IsAbs(path) {
			if _, err := os.Lstat(path); err == nil && !slices.ContainsFunc(existing, func(other string) bool { return samePath(other, path) }) {
				existing = append(existing, path)
			}
		}
	}
	if len(existing) == 0 {
		if _, err := os.Lstat(root); err == nil {
			existing = append(existing, root)
		}
	}
	return strings.Join(existing, "\r\n")
}
