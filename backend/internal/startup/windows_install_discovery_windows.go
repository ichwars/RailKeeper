package startup

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"railkeeper/backend/internal/windowsinstall"
)

type WindowsDataDiscovery struct {
	Destination string
	HasDatabase bool
	Legacy      []string
}

func DiscoverInstalledData(local, setupDirectory string) (WindowsDataDiscovery, error) {
	roots := []string{setupDirectory}
	for _, folder := range []*windows.KNOWNFOLDERID{
		windows.FOLDERID_Downloads, windows.FOLDERID_Documents, windows.FOLDERID_Desktop,
	} {
		if path, err := windows.KnownFolderPath(folder, 0); err == nil {
			roots = append(roots, path)
		}
	}
	return discoverWindowsData(local, roots)
}

func discoverWindowsData(local string, roots []string) (WindowsDataDiscovery, error) {
	program := windowsinstall.ProgramRoot(local)
	destination, err := ResolveInstalledData(local, program)
	if err != nil {
		return WindowsDataDiscovery{}, err
	}
	hasDB, err := regularFileExists(filepath.Join(destination, "railkeeper.db"))
	if err != nil {
		return WindowsDataDiscovery{}, err
	}
	result := WindowsDataDiscovery{Destination: destination, HasDatabase: hasDB}
	if windowsinstall.ConfiguredData() != "" {
		return result, nil
	}

	seen := map[string]bool{}
	add := func(candidate string) {
		if len(result.Legacy) >= 12 || windowsinstall.Overlap(candidate, destination) ||
			windowsinstall.Overlap(candidate, program) || windowsinstall.RejectReparse(candidate) != nil {
			return
		}
		key := strings.ToLower(filepath.Clean(candidate))
		if seen[key] {
			return
		}
		seen[key] = true
		if found, err := regularFileExists(filepath.Join(candidate, "railkeeper.db")); err == nil && found {
			result.Legacy = append(result.Legacy, candidate)
		}
	}

	scanned := map[string]bool{}
	for _, root := range roots {
		if !isFixedWindowsPath(root) || windowsinstall.RejectReparse(root) != nil {
			continue
		}
		root = filepath.Clean(root)
		key := strings.ToLower(root)
		if scanned[key] {
			continue
		}
		scanned[key] = true
		add(root)
		add(filepath.Join(root, "data"))
		for _, path := range windowsZIPFolders(root) {
			add(filepath.Join(path, "data"))
			add(filepath.Join(path, "RailKeeper-Windows-Standalone", "data"))
		}
	}
	return result, nil
}

func windowsZIPFolders(root string) []string {
	file, err := os.Open(root)
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()
	items, _ := file.ReadDir(256)
	var folders []string
	for _, item := range items {
		if !item.IsDir() {
			continue
		}
		path := filepath.Join(root, item.Name())
		if windowsinstall.RejectReparse(path) != nil {
			continue
		}
		containsExe, _ := regularFileExists(filepath.Join(path, "RailKeeper.exe"))
		if containsExe || strings.Contains(strings.ToLower(item.Name()), "railkeeper") {
			folders = append(folders, path)
		}
	}
	return folders
}

func isFixedWindowsPath(path string) bool {
	volume := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(volume) != 2 || volume[1] != ':' {
		return false
	}
	root, err := windows.UTF16PtrFromString(volume + string(filepath.Separator))
	return err == nil && windows.GetDriveType(root) == windows.DRIVE_FIXED
}
