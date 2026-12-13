package windowsinstall

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"railkeeper/backend/internal/releaseversion"
)

const (
	stateKey   = "Software\x5cRailKeeper\x5cInstaller"
	appMutex   = "RailKeeper.Windows.Application"
	setupMutex = "RailKeeper.Windows.Setup"
)

var slotName = regexp.MustCompile("^[0-9A-Za-z.-]+$")

type State struct {
	LocalAppData string
	Slot         string
	Mode         string
	Notice       string
	Version      string
}

func ValidSlot(slot string) bool {
	return slotName.MatchString(slot) && slot != "." && slot != ".."
}

func LocalAppData() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
}

func ProgramRoot(local string) string {
	return filepath.Join(local, "Programs", "RailKeeper")
}

func ProfileRoot(local string) string {
	return filepath.Join(local, "RailKeeper", "Installed")
}

// Registration identifies the installer-owned program directory. A ZIP outside that
// directory has no registration, even when it uses the same data.
func Registration(directory string) (*State, error) {
	local, err := LocalAppData()
	if err != nil {
		return nil, err
	}
	slots := filepath.Join(ProgramRoot(local), "versions")
	if !strings.EqualFold(filepath.Clean(filepath.Dir(directory)), slots) {
		return nil, nil
	}
	state, err := readState(local)
	if err != nil {
		return nil, fmt.Errorf("read installed RailKeeper registration: %w", err)
	}
	return state, nil
}

func (state *State) ActiveDirectory() string {
	return filepath.Join(ProgramRoot(state.LocalAppData), "versions", state.Slot)
}

func readState(local string) (*State, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, stateKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return nil, err
	}
	defer func() { _ = key.Close() }()
	active, _, err := key.GetStringValue("Active")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(active, "|")
	if len(fields) != 4 || !ValidSlot(fields[0]) || !releaseversion.Valid(fields[1]) ||
		(fields[2] != "browser" && fields[2] != "webview2") {
		return nil, errors.New("invalid RailKeeper installation registration")
	}
	return &State{LocalAppData: local, Slot: fields[0], Version: fields[1], Mode: fields[2], Notice: fields[3]}, nil
}

// TrackApplication retains the presence marker that Inno checks before changing program files.
func TrackApplication() (func(), error) {
	handle, err := createPresenceMutex(appMutex)
	if err != nil {
		return nil, err
	}
	busy, err := mutexPresent(setupMutex)
	if err != nil || busy {
		_ = windows.CloseHandle(handle)
		return nil, errors.Join(err, errors.New("close RailKeeper Setup before starting RailKeeper"))
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}

func createPresenceMutex(name string) (windows.Handle, error) {
	value, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	handle, err := windows.CreateMutex(nil, false, value)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return 0, err
	}
	return handle, nil
}

func mutexPresent(name string) (bool, error) {
	value, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false, err
	}
	handle, err := windows.OpenMutex(windows.SYNCHRONIZE, false, value)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_ = windows.CloseHandle(handle)
	return true, nil
}

func Digest(value string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}

func ConfiguredData() string {
	return strings.TrimSpace(os.Getenv("RAILKEEPER_DATA_DIR"))
}
