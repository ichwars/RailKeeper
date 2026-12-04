package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	railKeeperIcon      = 1 // Icon group embedded by tools/windows-resources.
	wmSetIcon           = 0x0080
	tdnCreated          = 0
	tdnHyperlinkClicked = 3
)

var (
	getUserDefaultUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	sendWindowMessage        = user32.NewProc("SendMessageW")
	taskDialogIndirect       = windows.NewLazySystemDLL("comctl32.dll").NewProc("TaskDialogIndirect")
	taskDialogCallback       = windows.NewCallback(handleTaskDialogNotification)
)

func isGermanUILanguage(language uintptr) bool {
	return language&0x3ff == 0x07 // PRIMARYLANGID, including regional German variants.
}

func windowsUsesGerman() bool {
	language, _, _ := getUserDefaultUILanguage.Call()
	return isGermanUILanguage(language)
}

func localizedWindowsText(german, english string) string {
	if windowsUsesGerman() {
		return german
	}
	return english
}

func setRailKeeperDialogIcon(hwnd uintptr) uintptr {
	var module windows.Handle
	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module) != nil {
		return 0
	}
	icon, _, _ := loadIcon.Call(uintptr(module), railKeeperIcon)
	if icon != 0 {
		sendWindowMessage.Call(hwnd, wmSetIcon, 0, icon) // ICON_SMALL
		sendWindowMessage.Call(hwnd, wmSetIcon, 1, icon) // ICON_BIG
	}
	return icon
}

type dialogAction struct {
	id   uint32
	text string
}

type launcherTaskDialog struct {
	parent                       windows.Handle
	flags, defaultButton         uint32
	instruction, content, footer string
	actions                      []dialogAction
}

func (dialog launcherTaskDialog) show() (int32, error) {
	if err := taskDialogIndirect.Find(); err != nil {
		return 0, fmt.Errorf("load the Windows task dialog: %w", err)
	}
	var pins runtime.Pinner
	defer pins.Unpin()
	// The SDK structures store unaligned addresses. Keep their targets pinned
	// while TaskDialogIndirect runs its nested modal message loop.
	packText := func(text string) dialogPointer {
		if text == "" {
			return dialogPointer{}
		}
		value := wide(text)
		pins.Pin(value)
		return packPtr(uintptr(unsafe.Pointer(value)))
	}
	buttons := make([]taskDialogButton, len(dialog.actions))
	for i, action := range dialog.actions {
		buttons[i] = taskDialogButton{packInt(action.id), packText(action.text)}
	}
	config := taskDialogConfig{
		parent:        packPtr(uintptr(dialog.parent)),
		flags:         packInt(dialog.flags | tdfAllowDialogCancellation),
		title:         packText(windowTitle),
		instruction:   packText(dialog.instruction),
		content:       packText(dialog.content),
		defaultButton: packInt(dialog.defaultButton),
		footer:        packText(dialog.footer),
		callback:      packPtr(taskDialogCallback),
	}
	var module windows.Handle
	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module) == nil {
		config.module = packPtr(uintptr(module))
		config.mainIcon = packPtr(railKeeperIcon)
	}
	if len(buttons) > 0 {
		pins.Pin(&buttons[0])
		config.buttons = packPtr(uintptr(unsafe.Pointer(&buttons[0])))
		config.buttonCount = packInt(uint32(len(buttons)))
	}
	config.size = packInt(uint32(unsafe.Sizeof(config)))
	var button int32
	result, _, _ := taskDialogIndirect.Call(uintptr(unsafe.Pointer(&config)), uintptr(unsafe.Pointer(&button)), 0, 0)
	if int32(result) < 0 {
		return 0, fmt.Errorf("show the Windows task dialog: HRESULT 0x%08x", uint32(result))
	}
	return button, nil
}

func handleTaskDialogNotification(hwnd, notification, _, _, _ uintptr) uintptr {
	switch notification {
	case tdnCreated:
		setRailKeeperDialogIcon(hwnd)
	case tdnHyperlinkClicked:
		_ = windows.ShellExecute(windows.Handle(hwnd), wide("open"), wide(webViewDownload), nil, nil, windows.SW_SHOWNORMAL)
	}
	return 0
}

const closeRailKeeper = 100

func closeDialogCopy(german bool) (instruction, content, close, cancel string) {
	if german {
		return "RailKeeper beenden?", "Ungespeicherte Eingaben können verloren gehen.", "RailKeeper beenden", "Weiterarbeiten"
	}
	return "Close RailKeeper?", "Unsaved changes may be lost.", "Close RailKeeper", "Keep working"
}

func confirmDesktopClose(parent windows.Handle) bool {
	heading, message, close, cancel := closeDialogCopy(windowsUsesGerman())
	dialog := launcherTaskDialog{
		parent: parent, instruction: heading, content: message,
		actions:       []dialogAction{{closeRailKeeper, close}, {startupCancel, cancel}},
		defaultButton: startupCancel,
	}
	choice, err := dialog.show()
	if err != nil {
		// The unbundled development executable may lack the Common Controls manifest.
		const idYes = 6
		fallback, _ := windows.MessageBox(windows.HWND(parent), wide(heading+"\n\n"+message), wide(windowTitle),
			windows.MB_YESNO|windows.MB_ICONWARNING|windows.MB_DEFBUTTON2)
		return fallback == idYes
	}
	return choice == closeRailKeeper
}
