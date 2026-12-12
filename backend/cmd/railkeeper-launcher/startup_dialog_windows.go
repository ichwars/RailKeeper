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
	webViewDownload            = "https://developer.microsoft.com/microsoft-edge/webview2/#download-section"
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
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initializeSTA(); err != nil {
		return 0, err
	}
	defer windows.CoUninitialize()

	german := windowsUsesGerman()
	labels := privacyDialogCopy(german)
	instructionText := "Microsoft Edge WebView2 is missing"
	bodyText := "The RailKeeper window requires the WebView2 Evergreen Runtime. You can open your collection in your default browser."
	linkLabel := "Download WebView2 from Microsoft"
	if german {
		instructionText = "Microsoft Edge WebView2 fehlt"
		bodyText = "Für das eigene RailKeeper-Fenster ist die WebView2 Evergreen Runtime erforderlich. Du kannst deine Sammlung im Standardbrowser öffnen."
		linkLabel = "WebView2 bei Microsoft herunterladen"
	}
	dialog := launcherTaskDialog{
		flags:         tdfEnableHyperlinks | tdfUseCommandLinks,
		instruction:   instructionText,
		content:       bodyText,
		actions:       []dialogAction{{startupBrowser, labels.browser}, {startupCancel, labels.cancel}},
		defaultButton: startupCancel,
		footer:        fmt.Sprintf(`<a href="%s">%s</a>`, webViewDownload, linkLabel),
	}
	return dialog.show()
}

func packInt(value uint32) dialogInt {
	return *(*dialogInt)(unsafe.Pointer(&value))
}

func packPtr(value uintptr) dialogPointer {
	return *(*dialogPointer)(unsafe.Pointer(&value))
}
