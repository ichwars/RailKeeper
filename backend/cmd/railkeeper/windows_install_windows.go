package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"railkeeper/backend/internal/releaseversion"
	"railkeeper/backend/internal/startup"
	"railkeeper/backend/internal/windowsinstall"
)

func prepareWindowsRuntime(config *startup.RuntimeConfig, executable string) (func(), func() error, error) {
	state, err := windowsinstall.Registration(executable)
	if err != nil {
		return nil, nil, err
	}
	if !config.WindowsStandalone {
		if state != nil {
			return nil, nil, errors.New("installed RailKeeper payload is incomplete")
		}
		return nil, nil, nil
	}
	closeApp, err := windowsinstall.TrackApplication()
	if err != nil {
		return nil, nil, err
	}
	var record func() error
	if state != nil {
		if !strings.EqualFold(executable, state.ActiveDirectory()) {
			closeApp()
			return nil, nil, errors.New("this RailKeeper version is no longer active; start RailKeeper from the Start menu")
		}
		if state.Version != version {
			closeApp()
			return nil, nil, errors.New("RailKeeper installation version does not match the program files")
		}
		if err := startup.ConfigureInstalledPaths(config, state.LocalAppData, executable); err != nil {
			closeApp()
			return nil, nil, err
		}
		record = func() error { return startup.MarkInstalledDefaultData(*config, state.LocalAppData) }
	}
	unlock, err := windowsinstall.LockData(config.DataDir)
	if err != nil {
		closeApp()
		return nil, nil, err
	}
	return func() {
		unlock()
		closeApp()
	}, record, nil
}

func runWindowsMaintenance(args []string) error {
	if len(args) < 2 {
		return errors.New("RailKeeper Windows maintenance requires a report file and an operation")
	}
	reportPath, operation, operands := args[0], args[1], args[2:]
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	detail, err := windowsMaintenance(ctx, operation, operands)
	if err != nil {
		detail = err.Error()
	}
	return errors.Join(err, os.WriteFile(reportPath, []byte(detail), 0600))
}

func windowsMaintenance(ctx context.Context, operation string, args []string) (string, error) {
	local, err := windowsinstall.LocalAppData()
	if err != nil {
		return "", err
	}
	switch operation {
	case "validate-program":
		if len(args) != 1 || !windowsinstall.ValidSlot(args[0]) {
			return "", errors.New("invalid RailKeeper Setup slot")
		}
		slot := filepath.Join(windowsinstall.ProgramRoot(local), "versions", args[0])
		if err := windowsinstall.RejectReparse(slot); err != nil {
			return "", err
		}
		if _, err := os.Lstat(slot); !errors.Is(err, os.ErrNotExist) {
			return "", errors.Join(err, errors.New("the new RailKeeper program folder is not empty"))
		}
		return "", nil
	case "can-update":
		if len(args) != 1 || !releaseversion.Valid(args[0]) {
			return "", errors.New("invalid installed RailKeeper version")
		}
		if releaseversion.Compare(version, args[0]) < 0 {
			return "", fmt.Errorf("installed %s is newer than this Setup (%s)", args[0], version)
		}
		return "", nil
	case "prepare":
		if len(args) != 2 || (args[0] != "zip" && !releaseversion.Valid(args[0])) {
			return "", errors.New("invalid Windows Setup migration arguments")
		}
		return startup.PrepareInstalledData(ctx, local, version, args[0], args[1])
	case "runtime-present":
		if !windowsinstall.EvergreenAvailable() {
			return "", errors.New("Microsoft WebView2 Evergreen Runtime is unavailable")
		}
		return "", nil
	case "runtime-install":
		if len(args) != 1 || !filepath.IsAbs(args[0]) {
			return "", errors.New("invalid Microsoft WebView2 Bootstrapper path")
		}
		return "", windowsinstall.InstallEvergreen(ctx, args[0])
	case "discover-data":
		if len(args) != 1 {
			return "", errors.New("missing Windows Setup download folder")
		}
		data, err := startup.DiscoverInstalledData(local, args[0])
		if err != nil {
			return "", err
		}
		state := "empty"
		if data.HasDatabase {
			state = "existing"
		}
		return strings.Join(append([]string{data.Destination, state}, data.Legacy...), "\n"), nil
	case "data-managed":
		return startup.ManagedWindowsData(local)
	case "legacy-webview":
		paths, err := startup.LegacyWindowsWebView(local)
		return strings.Join(paths, "\r\n"), err
	case "recovery-managed":
		copies, err := startup.WindowsRecoveryCopies(local)
		return strings.Join(copies, "\r\n"), err
	case "uninstall":
		if len(args) != 3 || (args[0] != "keep" && args[0] != "delete") ||
			(args[1] != "keep" && args[1] != "delete") || (args[2] != "keep" && args[2] != "delete") {
			return "", errors.New("invalid Windows uninstall data options")
		}
		return startup.CleanupWindowsInstallation(local, startup.WindowsCleanupOptions{
			DefaultData: args[0] == "delete", LegacyWebView: args[1] == "delete", Recovery: args[2] == "delete",
		})
	default:
		return "", fmt.Errorf("unknown RailKeeper Windows maintenance operation %q", operation)
	}
}
