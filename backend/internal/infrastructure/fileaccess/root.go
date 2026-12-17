package fileaccess

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// OpenDirectory opens the directory itself and rejects a link at the configured path.
func OpenDirectory(path string) (*os.Root, error) {
	if path == "" {
		return nil, &os.PathError{Op: "open directory", Path: path, Err: os.ErrNotExist}
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	parentPath := filepath.Dir(path)
	if parentPath == path {
		return os.OpenRoot(path)
	}
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = parent.Close() }()

	name := filepath.Base(path)
	before, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if before.Mode().Type() != os.ModeDir {
		return nil, fmt.Errorf("%q must be a directory without links", path)
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := root.Stat(".")
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	if !os.SameFile(before, opened) {
		_ = root.Close()
		return nil, fmt.Errorf("directory %q changed while opening", path)
	}
	return root, nil
}

// OpenRegular checks the entry and reads only through a handle confined to root.
func OpenRegular(root *os.Root, name string) (*os.File, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("%q must be a regular file without links", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		_ = file.Close()
		return nil, fmt.Errorf("file %q changed while opening", name)
	}
	return file, nil
}

func ReadRegular(root *os.Root, name string) ([]byte, error) {
	file, err := OpenRegular(root, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(file)
}
