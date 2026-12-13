package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"railkeeper/backend/internal/windowsinstall"
)

func main() {
	if err := launchRailKeeper(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		heading := localizedWindowsText("RailKeeper konnte nicht gestartet werden.", "Could not start RailKeeper.")
		message, _ := windows.UTF16PtrFromString(heading + "\n\n" + err.Error())
		title, _ := windows.UTF16PtrFromString("RailKeeper")
		_, _ = windows.MessageBox(0, message, title, windows.MB_OK|windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func launchRailKeeper() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	closeApp, err := windowsinstall.TrackApplication()
	if err != nil {
		return err
	}
	defer closeApp()
	state, err := windowsinstall.Registration(directory)
	if err != nil {
		return err
	}
	if state != nil {
		active := state.ActiveDirectory()
		if !strings.EqualFold(directory, active) {
			target := filepath.Join(active, "Start RailKeeper.exe")
			if err := windowsinstall.RejectReparse(target); err != nil {
				return err
			}
			command := exec.Command(target)
			command.Dir = active
			if err := command.Start(); err != nil {
				return fmt.Errorf("start registered RailKeeper: %w", err)
			}
			return command.Process.Release()
		}
		if state.Mode == "browser" {
			return startInBrowser(directory)
		}
	}

	cache, _ := os.UserCacheDir()
	noticePath := privacyNoticePath(cache)
	profileRoot := ""
	runtimeAvailable := webViewRuntimeAvailable
	setupAcknowledged := false
	if state != nil {
		profileRoot = windowsinstall.ProfileRoot(state.LocalAppData)
		if err := windowsinstall.RejectReparse(profileRoot); err != nil {
			return err
		}
		noticePath = filepath.Join(profileRoot, "webview2-privacy-notice")
		setupAcknowledged = strings.EqualFold(state.Notice, windowsinstall.NoticeDigest(privacyNoticeDE, privacyNoticeEN))
		runtimeAvailable = windowsinstall.EvergreenAvailable
	}
	needsNotice := !setupAcknowledged && !hasCurrentPrivacyNotice(noticePath)
	if needsNotice {
		choice, err := showPrivacyDialog()
		if err != nil {
			return err
		}
		switch choice {
		case startupBrowser:
			return startInBrowser(directory)
		case startupDesktop:
			// Only the desktop choice can record that the notice was shown.
		default:
			return nil
		}
	}
	if !runtimeAvailable() {
		choice, err := showRuntimeUnavailableDialog()
		if err != nil {
			return err
		}
		if choice == startupBrowser {
			return startInBrowser(directory)
		}
		return nil
	}
	if needsNotice && noticePath != "" {
		// A write failure leaves the notice due again at the next startup.
		_ = recordPrivacyNotice(noticePath)
	}
	return startRailKeeper(directory, profileRoot)
}

func startInBrowser(directory string) error {
	// Same invocation as start-railkeeper.bat, with the same working directory and inherited data settings.
	process, err := createRailKeeperProcess(directory, nil)
	if err != nil {
		return err
	}
	return windows.CloseHandle(process)
}

type instance struct {
	process windows.Handle
	stop    *os.File
	ready   *os.File
}

func launchInstance(directory string) (_ *instance, err error) {
	childStop, stop, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("create shutdown pipe: %w", err)
	}
	defer func() { _ = childStop.Close() }()

	ready, childReady, err := os.Pipe()
	if err != nil {
		_ = stop.Close()
		return nil, fmt.Errorf("create readiness pipe: %w", err)
	}
	defer func() { _ = childReady.Close() }()
	defer func() {
		if err != nil {
			_ = stop.Close()
			_ = ready.Close()
		}
	}()

	handles := [2]windows.Handle{windows.Handle(childStop.Fd()), windows.Handle(childReady.Fd())}
	for _, handle := range handles {
		if err := windows.SetHandleInformation(handle, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
			return nil, fmt.Errorf("prepare inherited pipes: %w", err)
		}
	}
	process, err := createRailKeeperProcess(directory, &handles)
	if err != nil {
		return nil, err
	}
	return &instance{process: process, stop: stop, ready: ready}, nil
}

func createRailKeeperProcess(directory string, handles *[2]windows.Handle) (windows.Handle, error) {
	target := filepath.Join(directory, "RailKeeper.exe")
	executable, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return 0, err
	}
	args := []string{target, "--standalone"}
	var startup windows.StartupInfoEx
	startup.Cb = uint32(unsafe.Sizeof(startup.StartupInfo))
	flags := uint32(windows.CREATE_NEW_CONSOLE)
	if handles != nil {
		attributes, err := windows.NewProcThreadAttributeList(1)
		if err != nil {
			return 0, fmt.Errorf("prepare process startup: %w", err)
		}
		defer attributes.Delete()
		// In desktop mode, inherit only the readiness and shutdown handles.
		if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(handles), unsafe.Sizeof(*handles)); err != nil {
			return 0, fmt.Errorf("select inherited pipes: %w", err)
		}
		args = append(args, fmt.Sprintf("--desktop-control=%d,%d", handles[0], handles[1]))
		startup.Cb = uint32(unsafe.Sizeof(startup))
		startup.Flags = windows.STARTF_USESHOWWINDOW
		startup.ShowWindow = windows.SW_SHOWMINNOACTIVE
		startup.ProcThreadAttributeList = attributes.List()
		flags |= windows.EXTENDED_STARTUPINFO_PRESENT
	}
	commandLine, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	if err != nil {
		return 0, err
	}
	workingDirectory, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return 0, err
	}
	var process windows.ProcessInformation
	err = windows.CreateProcess(executable, commandLine, nil, nil, handles != nil,
		flags, nil, workingDirectory, &startup.StartupInfo, &process)
	if err != nil {
		return 0, fmt.Errorf("start %s: %w", target, err)
	}
	_ = windows.CloseHandle(process.Thread)
	return process.Process, nil
}

func (i *instance) readiness() (string, error) {
	defer func() { _ = i.ready.Close() }()
	line, err := bufio.NewReader(io.LimitReader(i.ready, 256)).ReadString('\n')
	if err != nil {
		if len(line) > 0 {
			return "", errors.New("incomplete RailKeeper readiness address")
		}
		return "", err
	}
	address := strings.TrimSuffix(line, "\n")
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil || parsed.Path != "" ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", errors.New("invalid RailKeeper readiness address")
	}
	host, hostErr := netip.ParseAddr(parsed.Hostname())
	port, portErr := strconv.ParseUint(parsed.Port(), 10, 16)
	if hostErr != nil || !host.IsLoopback() || portErr != nil || port == 0 {
		return "", errors.New("RailKeeper readiness address is not a loopback endpoint")
	}
	return address, nil
}

func (i *instance) wait() error {
	if _, err := windows.WaitForSingleObject(i.process, windows.INFINITE); err != nil {
		return fmt.Errorf("wait for RailKeeper: %w", err)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(i.process, &code); err != nil {
		return fmt.Errorf("read RailKeeper exit status: %w", err)
	}
	if code != 0 {
		return fmt.Errorf("RailKeeper exited with code 0x%x", code)
	}
	return nil
}
