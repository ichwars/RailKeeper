package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	startupCancel  = 2 // IDCANCEL, including Esc and the dialog's X button.
	startupDesktop = 100
	startupBrowser = 101

	tdfEnableHyperlinks        = 0x0001
	tdfAllowDialogCancellation = 0x0008
	tdfUseCommandLinks         = 0x0010
	tdnHyperlinkClicked        = 3
	webViewDownload            = "https://developer.microsoft.com/microsoft-edge/webview2/#download-section"
)

var (
	taskDialogIndirect       = windows.NewLazySystemDLL("comctl32.dll").NewProc("TaskDialogIndirect")
	getUserDefaultUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	startupDialogCallback    = windows.NewCallback(handleStartupDialogNotification)
)

// The Windows SDK packs TASKDIALOG_BUTTON and TASKDIALOGCONFIG on one-byte
// boundaries. Byte arrays preserve that layout instead of Go's native padding.
type dialogInt = [4]byte
type dialogPointer = [unsafe.Sizeof(uintptr(0))]byte

type taskDialogButton struct {
	id   dialogInt
	text dialogPointer
}

type taskDialogConfig struct {
	size                          dialogInt
	parent, module                dialogPointer
	flags, commonButtons          dialogInt
	title, mainIcon               dialogPointer
	instruction, content          dialogPointer
	buttonCount                   dialogInt
	buttons                       dialogPointer
	defaultButton, radioCount     dialogInt
	radioButtons                  dialogPointer
	defaultRadio                  dialogInt
	verification, expanded        dialogPointer
	expandedLabel, collapsedLabel dialogPointer
	footerIcon, footer            dialogPointer
	callback, callbackData        dialogPointer
	width                         dialogInt
}

func showRuntimeUnavailableDialog() (int32, error) {
	if err := taskDialogIndirect.Find(); err != nil {
		return 0, fmt.Errorf("load the Windows startup dialog: %w", err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initializeSTA(); err != nil {
		return 0, err
	}
	defer windows.CoUninitialize()

	language, _, _ := getUserDefaultUILanguage.Call()
	german := language&0x3ff == 7
	labels := privacyDialogCopy(german)
	instructionText := "Microsoft Edge WebView2 is missing"
	bodyText := "The RailKeeper window requires the WebView2 Evergreen Runtime. You can open your collection in your default browser."
	linkLabel := "Download WebView2 from Microsoft"
	if german {
		instructionText = "Microsoft Edge WebView2 fehlt"
		bodyText = "Für das eigene RailKeeper-Fenster ist die WebView2 Evergreen Runtime erforderlich. Du kannst deine Sammlung im Standardbrowser öffnen."
		linkLabel = "WebView2 bei Microsoft herunterladen"
	}
	title, instruction, content := wide("RailKeeper"), wide(instructionText), wide(bodyText)
	footer := wide(fmt.Sprintf(`<a href="%s">%s</a>`, webViewDownload, linkLabel))
	browser, cancel := wide(labels.browser), wide(labels.cancel)
	buttons := [...]taskDialogButton{
		{packInt(startupBrowser), packPtr(uintptr(unsafe.Pointer(browser)))},
		{packInt(startupCancel), packPtr(uintptr(unsafe.Pointer(cancel)))},
	}
	config := taskDialogConfig{
		flags:         packInt(tdfEnableHyperlinks | tdfAllowDialogCancellation | tdfUseCommandLinks),
		title:         packPtr(uintptr(unsafe.Pointer(title))),
		instruction:   packPtr(uintptr(unsafe.Pointer(instruction))),
		content:       packPtr(uintptr(unsafe.Pointer(content))),
		buttonCount:   packInt(uint32(len(buttons))),
		buttons:       packPtr(uintptr(unsafe.Pointer(&buttons[0]))),
		defaultButton: packInt(startupCancel),
		footer:        packPtr(uintptr(unsafe.Pointer(footer))),
		callback:      packPtr(startupDialogCallback),
	}
	config.size = packInt(uint32(unsafe.Sizeof(config)))
	var button int32
	result, _, _ := taskDialogIndirect.Call(uintptr(unsafe.Pointer(&config)), uintptr(unsafe.Pointer(&button)), 0, 0)
	// Win32 holds these addresses while the modal message loop is running.
	runtime.KeepAlive(title)
	runtime.KeepAlive(instruction)
	runtime.KeepAlive(content)
	runtime.KeepAlive(browser)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(buttons)
	runtime.KeepAlive(footer)
	if int32(result) < 0 {
		return 0, fmt.Errorf("show the Windows startup dialog: HRESULT 0x%08x", uint32(result))
	}
	return button, nil
}

func handleStartupDialogNotification(hwnd, notification, _, _, _ uintptr) uintptr {
	if notification == tdnHyperlinkClicked {
		_ = windows.ShellExecute(windows.Handle(hwnd), wide("open"), wide(webViewDownload), nil, nil, windows.SW_SHOWNORMAL)
	}
	return 0
}

func packInt(value uint32) dialogInt {
	return *(*dialogInt)(unsafe.Pointer(&value))
}

func packPtr(value uintptr) dialogPointer {
	return *(*dialogPointer)(unsafe.Pointer(&value))
}
