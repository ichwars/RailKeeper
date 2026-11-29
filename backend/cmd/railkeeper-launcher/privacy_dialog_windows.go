package main

import (
	_ "embed"
	"fmt"
	"runtime"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed PRIVACY-Windows.de.txt
var privacyNoticeDE string

//go:embed PRIVACY-Windows.en.txt
var privacyNoticeEN string

const (
	privacyTextControl    = 102
	privacyLabelControl   = 103
	privacyGermanControl  = 104
	privacyEnglishControl = 105

	wmInitDialog    = 0x0110
	wmCommand       = 0x0111
	wsPopup         = 0x80000000
	wsCaption       = 0x00c00000
	wsVisible       = 0x10000000
	wsChild         = 0x40000000
	wsBorder        = 0x00800000
	wsVScroll       = 0x00200000
	wsSysMenu       = 0x00080000
	wsTabStop       = 0x00010000
	dsSetFont       = 0x0040
	dsModalFrame    = 0x0080
	dsCenter        = 0x0800
	esMultiline     = 0x0004
	esAutoVScroll   = 0x0040
	esReadOnly      = 0x0800
	bsDefPushButton = 0x0001
	dialogButton    = 0x0080
	dialogEdit      = 0x0081
	dialogStatic    = 0x0082
)

var (
	dialogBoxIndirect = user32.NewProc("DialogBoxIndirectParamW")
	endDialog         = user32.NewProc("EndDialog")
	setDlgItemText    = user32.NewProc("SetDlgItemTextW")
	privacyDialogProc = windows.NewCallback(handlePrivacyDialog)
)

type privacyDialogText struct {
	title, label, notice, desktop, browser, cancel string
}

func privacyDialogCopy(german bool) privacyDialogText {
	if german {
		return privacyDialogText{
			title: "RailKeeper: Datenschutz", label: "Datenschutzhinweise",
			notice: privacyNoticeDE, desktop: "Im RailKeeper-Fenster starten",
			browser: "Im Standardbrowser starten", cancel: "Abbrechen",
		}
	}
	return privacyDialogText{
		title: "RailKeeper: Privacy", label: "Privacy information",
		notice: privacyNoticeEN, desktop: "Start in the RailKeeper window",
		browser: "Start in the default browser", cancel: "Cancel",
	}
}

func windowsPrivacyText(notice string) string {
	return strings.ReplaceAll(strings.TrimSuffix(notice, "\n"), "\n", "\r\n")
}

func showPrivacyDialog() (int32, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	template := privacyDialogTemplate()
	language, _, _ := getUserDefaultUILanguage.Call()
	result, _, callErr := dialogBoxIndirect.Call(
		0, uintptr(unsafe.Pointer(&template[0])), 0, privacyDialogProc, language,
	)
	runtime.KeepAlive(template)
	if int32(result) == -1 {
		return 0, fmt.Errorf("show the Windows privacy dialog: %w", callErr)
	}
	return int32(result), nil
}

func handlePrivacyDialog(hwnd, message, wParam, lParam uintptr) uintptr {
	switch message {
	case wmInitDialog:
		setPrivacyDialogLanguage(hwnd, lParam&0x3ff == 7)
		return 1 // Windows focuses the first tab stop, the privacy text.
	case wmClose:
		endDialog.Call(hwnd, startupCancel)
		return 1
	case wmCommand:
		switch uint16(wParam) {
		case privacyGermanControl, privacyEnglishControl:
			setPrivacyDialogLanguage(hwnd, uint16(wParam) == privacyGermanControl)
			return 1
		case startupDesktop, startupBrowser, startupCancel:
			endDialog.Call(hwnd, uintptr(uint16(wParam)))
			return 1
		}
	}
	return 0
}

func setPrivacyDialogLanguage(hwnd uintptr, german bool) {
	text := privacyDialogCopy(german)
	setWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(text.title))))
	for _, control := range []struct {
		id   uintptr
		text string
	}{
		{privacyLabelControl, text.label},
		{privacyTextControl, windowsPrivacyText(text.notice)},
		{startupDesktop, text.desktop},
		{startupBrowser, text.browser},
		{startupCancel, text.cancel},
	} {
		setDlgItemText.Call(hwnd, control.id, uintptr(unsafe.Pointer(wide(control.text))))
	}
}

func privacyDialogTemplate() []uint16 {
	// Standard DLGTEMPLATE, followed by DWORD-aligned DLGITEMTEMPLATE entries.
	// Positions are dialog units, based on the same font as the native controls.
	style := uint32(wsPopup | wsVisible | wsCaption | wsSysMenu | dsSetFont | dsModalFrame | dsCenter)
	dialog := []uint16{uint16(style), uint16(style >> 16), 0, 0, 7, 0, 0, 266, 167}
	dialog = append(dialog, 0, 0, 0, 9) // No menu, standard class, title set on initialization.
	dialog = appendDialogString(dialog, "Segoe UI")
	for _, control := range []struct {
		id, class, x, y, width, height uint16
		style                          uint32
		title                          string
	}{
		{privacyLabelControl, dialogStatic, 8, 7, 250, 10, 0, ""},
		{privacyTextControl, dialogEdit, 8, 20, 250, 99, wsBorder | wsVScroll | wsTabStop | esMultiline | esAutoVScroll | esReadOnly, ""},
		{startupDesktop, dialogButton, 8, 125, 122, 15, wsTabStop, ""},
		{startupBrowser, dialogButton, 136, 125, 122, 15, wsTabStop, ""},
		{privacyGermanControl, dialogButton, 8, 145, 43, 14, wsTabStop, "Deutsch"},
		{privacyEnglishControl, dialogButton, 55, 145, 43, 14, wsTabStop, "English"},
		{startupCancel, dialogButton, 190, 145, 68, 14, wsTabStop | bsDefPushButton, ""},
	} {
		if len(dialog)%2 != 0 {
			dialog = append(dialog, 0)
		}
		style := wsChild | wsVisible | control.style
		dialog = append(dialog, uint16(style), uint16(style>>16), 0, 0,
			control.x, control.y, control.width, control.height, control.id, 0xffff, control.class)
		dialog = appendDialogString(dialog, control.title)
		dialog = append(dialog, 0) // No control creation data.
	}
	return dialog
}

func appendDialogString(dialog []uint16, text string) []uint16 {
	return append(append(dialog, utf16.Encode([]rune(text))...), 0)
}
