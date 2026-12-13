package startup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"railkeeper/backend/internal/windowsinstall"
)

const installedDataMarker = ".railkeeper-installed-data"

func ResolveInstalledData(local, programRoot string) (string, error) {
	data := windowsinstall.ConfiguredData()
	if data == "" {
		data = filepath.Join(local, "RailKeeper", "data")
	} else if !filepath.IsAbs(data) {
		return "", errors.New("use an absolute RAILKEEPER_DATA_DIR for the installed RailKeeper")
	}
	canonicalData, err := windowsinstall.CanonicalPath(data)
	if err != nil {
		return "", err
	}
	for _, reserved := range []string{
		programRoot, windowsinstall.ProfileRoot(local), filepath.Join(local, "RailKeeper", "recovery"),
	} {
		canonicalReserved, err := windowsinstall.CanonicalPath(reserved)
		if err != nil {
			return "", err
		}
		if windowsinstall.Overlap(canonicalData, canonicalReserved) {
			return "", fmt.Errorf("data directory overlaps a reserved RailKeeper folder: %s", data)
		}
	}
	return filepath.Clean(data), nil
}

func PrepareInstalledData(ctx context.Context, local, version, previous, legacy string) (string, error) {
	program := windowsinstall.ProgramRoot(local)
	if err := windowsinstall.RejectReparse(program); err != nil {
		return "", err
	}
	data, err := ResolveInstalledData(local, program)
	if err != nil {
		return "", err
	}
	if err := windowsinstall.RejectReparse(data); err != nil {
		return "", err
	}
	if err := windowsinstall.RejectReparse(windowsinstall.ProfileRoot(local)); err != nil {
		return "", err
	}
	release, err := windowsinstall.LockData(data)
	if err != nil {
		return "", err
	}
	defer release()
	if err := windowsinstall.CheckOldProcesses(); err != nil {
		return "", err
	}
	if legacy != "" {
		if windowsinstall.ConfiguredData() != "" {
			return "", errors.New("clear the import folder to use the explicitly configured RAILKEEPER_DATA_DIR")
		}
		if !filepath.IsAbs(legacy) {
			return "", errors.New("select an absolute path for the older ZIP data folder")
		}
		if windowsinstall.Overlap(legacy, program) || windowsinstall.Overlap(legacy, data) {
			return "", errors.New("select a separate ZIP data folder outside the installation and its data folder")
		}
		if err := windowsinstall.RejectReparse(legacy); err != nil {
			return "", err
		}
		found, err := regularFileExists(filepath.Join(legacy, "railkeeper.db"))
		if err != nil || !found {
			return "", errors.Join(err, fmt.Errorf("no RailKeeper database found in %s", legacy))
		}
		releaseLegacy, err := windowsinstall.LockData(legacy)
		if err != nil {
			return "", err
		}
		defer releaseLegacy()
		result, err := ResolveLegacyData(ctx, data, legacy, LegacyMigrationOptions{Version: version})
		if err != nil {
			return "", err
		}
		if result.Conflict != nil {
			return "", fmt.Errorf("two data folders need a decision: %s and %s (%s)",
				result.Conflict.SafePath, result.Conflict.LegacyPath, result.Conflict.Reason)
		}
		if result.Status == LegacyMigrated {
			return "", nil // The verified ZIP source remains a complete recovery point.
		}
	}

	exists, err := regularFileExists(filepath.Join(data, "railkeeper.db"))
	if err != nil || !exists || version == previous {
		return "", err
	}
	return snapshotInstalledData(ctx, local, data, version, previous)
}

func snapshotInstalledData(ctx context.Context, local, source, version, previous string) (string, error) {
	root := filepath.Join(local, "RailKeeper", "recovery")
	if err := windowsinstall.RejectReparse(root); err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "before-"+version+"-")
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(dir)
		}
	}()
	result, err := ResolveLegacyData(ctx, filepath.Join(dir, "data"), source, LegacyMigrationOptions{Version: previous})
	if err != nil || result.Status != LegacyMigrated {
		return "", errors.Join(err, errors.New("could not validate the pre-upgrade data copy"))
	}
	if err := os.WriteFile(filepath.Join(dir, "version.txt"), []byte(previous+"\n"), 0600); err != nil {
		return "", err
	}
	complete = true
	return dir, nil
}

func MarkInstalledDefaultData(config RuntimeConfig, local string) error {
	expected := filepath.Join(local, "RailKeeper", "data")
	if config.StorageMode != StorageModeWindowsStandalone || !samePath(config.DataDir, expected) {
		return nil
	}
	if err := windowsinstall.RejectReparse(expected); err != nil {
		return err
	}
	path := filepath.Join(expected, installedDataMarker)
	if err := windowsinstall.RejectReparse(path); err != nil {
		return err
	}
	file, err := os.CreateTemp(expected, ".railkeeper-install-marker-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.WriteString("RailKeeper Windows Setup\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return replaceFileAtomically(file.Name(), path)
}

func ManagedWindowsData(local string) (string, error) {
	if windowsinstall.ConfiguredData() != "" {
		return "", errors.New("a configured RailKeeper data folder must be retained")
	}
	path := filepath.Join(local, "RailKeeper", "data")
	if err := windowsinstall.RejectReparse(path); err != nil {
		return "", err
	}
	marker := filepath.Join(path, installedDataMarker)
	owned, err := regularFileExists(marker)
	if err != nil || !owned {
		return "", errors.Join(err, errors.New("no installed RailKeeper ownership marker in the default data folder"))
	}
	content, err := os.ReadFile(marker)
	if err != nil || string(content) != "RailKeeper Windows Setup\n" {
		return "", errors.Join(err, errors.New("invalid installed RailKeeper data marker"))
	}
	exists, err := regularFileExists(filepath.Join(path, "railkeeper.db"))
	if err != nil || !exists {
		return "", errors.Join(err, errors.New("no database in the managed RailKeeper data folder"))
	}
	return path, nil
}

func RemoveInstalledProfile(local string) error {
	return removeWindowsTree(windowsinstall.ProfileRoot(local))
}

func RemoveManagedWindowsData(local string) error {
	path, err := ManagedWindowsData(local)
	if err != nil {
		return err
	}
	release, err := windowsinstall.LockData(path)
	if err != nil {
		return err
	}
	defer release()
	if err := windowsinstall.CheckOldProcesses(); err != nil {
		return err
	}
	return removeWindowsTree(path)
}

// Retire the verified directory before recursive removal. A new process that uses the
// original path cannot have any of its new files removed by the cleanup.
func removeWindowsTree(path string) error {
	if err := windowsinstall.RejectReparse(path); err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if err := ValidateWindowsTree(path); err != nil {
		return err
	}
	container, err := os.MkdirTemp(filepath.Dir(path), ".railkeeper-removal-")
	if err != nil {
		return err
	}
	retired := filepath.Join(container, filepath.Base(path))
	if err := os.Rename(path, retired); err != nil {
		_ = os.Remove(container)
		return fmt.Errorf("could not move %s for removal: %w", path, err)
	}
	if err := os.RemoveAll(container); err != nil {
		return fmt.Errorf("unable to remove all files; remaining files are in %s: %w", container, err)
	}
	return nil
}

func ValidateWindowsTree(path string) error {
	if err := windowsinstall.RejectReparse(path); err != nil {
		return err
	}
	return filepath.WalkDir(path, func(item string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if isReparsePoint(info) || entry.Type()&os.ModeSymlink != 0 ||
			(!entry.IsDir() && !info.Mode().IsRegular()) {
			return fmt.Errorf("unexpected file type in %s", item)
		}
		return nil
	})
}

func ConfigureInstalledPaths(config *RuntimeConfig, local, executable string) error {
	data, err := ResolveInstalledData(local, windowsinstall.ProgramRoot(local))
	if err != nil {
		return err
	}
	config.DataDir = data
	config.LegacyDataDir = ""
	config.WindowsInstalled = true
	config.MigrationsDir = filepath.Join(executable, "migrations")
	config.SeedsDir = filepath.Join(executable, "seeds")
	config.StaticDir = filepath.Join(executable, "web")
	return nil
}
