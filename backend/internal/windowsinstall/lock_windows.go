package windowsinstall

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func LockData(directory string) (func(), error) {
	canonical, err := CanonicalPath(directory)
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString("Global\x5cRailKeeper.Data." + Digest(strings.ToLower(canonical)))
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(handle)
		return nil, fmt.Errorf("a RailKeeper process is using %s", directory)
	}
	if err != nil {
		return nil, fmt.Errorf("lock RailKeeper data: %w", err)
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}

func CanonicalPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if !errors.Is(err, os.ErrNotExist) {
		return resolved, err
	}
	parent := filepath.Dir(absolute)
	if parent == absolute {
		return "", err
	}
	canonicalParent, err := CanonicalPath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(canonicalParent, filepath.Base(absolute)), nil
}

func Overlap(left, right string) bool {
	left, right = strings.ToLower(filepath.Clean(left)), strings.ToLower(filepath.Clean(right))
	return left == right || strings.HasPrefix(left, right+string(filepath.Separator)) ||
		strings.HasPrefix(right, left+string(filepath.Separator))
}

// RejectReparse validates each path component before using a path for installed files or cleanup.
func RejectReparse(path string) error {
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		pointer, err := windows.UTF16PtrFromString(current)
		if err != nil {
			return err
		}
		attributes, err := windows.GetFileAttributes(pointer)
		if err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) && !errors.Is(err, syscall.ERROR_PATH_NOT_FOUND) {
			return fmt.Errorf("check path %s: %w", current, err)
		}
		if err == nil && attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return fmt.Errorf("reparse point is outside the safe installer scope: %s", current)
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

// CheckOldProcesses covers published ZIPs predating the shared data lock. Setup asks the user
// to close them normally, since those executables do not expose an installer control channel.
func CheckOldProcesses() error {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	err = windows.Process32First(snapshot, &entry)
	for err == nil {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if entry.ProcessID != uint32(os.Getpid()) &&
			(strings.EqualFold(name, "RailKeeper.exe") || strings.EqualFold(name, "Start RailKeeper.exe")) {
			return errors.New("close all running RailKeeper instances before continuing")
		}
		err = windows.Process32Next(snapshot, &entry)
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return err
	}
	return nil
}
