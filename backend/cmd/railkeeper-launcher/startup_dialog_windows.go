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
	microsoftPrivacyEN         = "https://www.microsoft.com/en-us/privacy/privacystatement"
	microsoftPrivacyDE         = "https://www.microsoft.com/de-de/privacy/privacystatement"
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

type startupDialogText struct {
	title, body, desktop, browser, cancel, link, linkLabel string
}

type startupDialogMode uint8

const (
	privacyDisclosure startupDialogMode = iota
	runtimeUnavailable
)

func startupDialogCopy(german bool, mode startupDialogMode) startupDialogText {
	if german {
		text := startupDialogText{
			title:   "Datenschutz im RailKeeper-Fenster",
			body:    "Das eigene RailKeeper-Fenster verwendet Microsoft Edge WebView2. Microsoft erhält erforderliche Diagnosedaten auch bei ausgeschalteten optionalen Diagnosedaten. Bei Abstürzen können Absturzdaten an Microsoft gehen. Microsoft Defender SmartScreen prüft Webinhalte und sendet dabei Informationen an Microsoft.\n\nOptionale Diagnosedaten steuerst du in Windows unter Einstellungen > Datenschutz und Sicherheit > Diagnose und Feedback. Du kannst RailKeeper stattdessen im Standardbrowser öffnen.",
			desktop: "Im RailKeeper-Fenster starten",
			browser: "Im Standardbrowser starten",
			cancel:  "Abbrechen",
			link:    microsoftPrivacyDE, linkLabel: "Datenschutzerklärung von Microsoft",
		}
		if mode == runtimeUnavailable {
			text.title = "Microsoft Edge WebView2 fehlt"
			text.body = "Für das eigene RailKeeper-Fenster ist die WebView2 Evergreen Runtime erforderlich. Du kannst deine Sammlung im Standardbrowser öffnen."
			text.desktop = ""
			text.link, text.linkLabel = webViewDownload, "WebView2 bei Microsoft herunterladen"
		}
		return text
	}
	text := startupDialogText{
		title:   "Privacy in the RailKeeper window",
		body:    "The RailKeeper window uses Microsoft Edge WebView2. Microsoft receives required diagnostic data even when optional diagnostics are off. Crashes may send crash data to Microsoft. Microsoft Defender SmartScreen checks web content and sends information to Microsoft.\n\nControl optional diagnostics in Windows under Settings > Privacy & security > Diagnostics & feedback. You can open RailKeeper in your default browser instead.",
		desktop: "Start in the RailKeeper window",
		browser: "Start in the default browser",
		cancel:  "Cancel",
		link:    microsoftPrivacyEN, linkLabel: "Microsoft Privacy Statement",
	}
	if mode == runtimeUnavailable {
		text.title = "Microsoft Edge WebView2 is missing"
		text.body = "The RailKeeper window requires the WebView2 Evergreen Runtime. You can open your collection in your default browser."
		text.desktop = ""
		text.link, text.linkLabel = webViewDownload, "Download WebView2 from Microsoft"
	}
	return text
}

func showStartupDialog(mode startupDialogMode) (int32, error) {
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
	text := startupDialogCopy(german, mode)
	title, instruction, content := wide("RailKeeper"), wide(text.title), wide(text.body)
	link := uintptr(0)
	if mode == runtimeUnavailable {
		link = 2
	} else if german {
		link = 1
	}
	footer := wide(fmt.Sprintf(`<a href="%s">%s</a>`, text.link, text.linkLabel))
	var labels []*uint16
	var buttons []taskDialogButton
	for _, action := range []struct {
		id   uint32
		text string
	}{{startupDesktop, text.desktop}, {startupBrowser, text.browser}, {startupCancel, text.cancel}} {
		if action.text == "" {
			continue
		}
		label := wide(action.text)
		labels = append(labels, label)
		buttons = append(buttons, taskDialogButton{packInt(action.id), packPtr(uintptr(unsafe.Pointer(label)))})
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
		callbackData:  packPtr(link),
	}
	config.size = packInt(uint32(unsafe.Sizeof(config)))
	var button int32
	result, _, _ := taskDialogIndirect.Call(uintptr(unsafe.Pointer(&config)), uintptr(unsafe.Pointer(&button)), 0, 0)
	// Win32 holds these addresses while the modal message loop is running.
	runtime.KeepAlive(title)
	runtime.KeepAlive(instruction)
	runtime.KeepAlive(content)
	runtime.KeepAlive(labels)
	runtime.KeepAlive(buttons)
	runtime.KeepAlive(footer)
	if int32(result) < 0 {
		return 0, fmt.Errorf("show the Windows startup dialog: HRESULT 0x%08x", uint32(result))
	}
	return button, nil
}

func handleStartupDialogNotification(hwnd, notification, _, _, link uintptr) uintptr {
	if notification == tdnHyperlinkClicked {
		address := [...]string{microsoftPrivacyEN, microsoftPrivacyDE, webViewDownload}
		if link < uintptr(len(address)) {
			_ = windows.ShellExecute(windows.Handle(hwnd), wide("open"), wide(address[link]), nil, nil, windows.SW_SHOWNORMAL)
		}
	}
	return 0
}

func packInt(value uint32) dialogInt {
	return *(*dialogInt)(unsafe.Pointer(&value))
}

func packPtr(value uintptr) dialogPointer {
	return *(*dialogPointer)(unsafe.Pointer(&value))
}
