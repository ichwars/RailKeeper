package transferfiles

import "golang.org/x/sys/windows"

func availableExportDiskBytes(directory string) (uint64, error) {
	path, err := windows.UTF16PtrFromString(directory + "\\")
	if err != nil {
		return 0, err
	}
	var free uint64
	if err := windows.GetDiskFreeSpaceEx(path, &free, nil, nil); err != nil {
		return 0, err
	}
	return free, nil
}
