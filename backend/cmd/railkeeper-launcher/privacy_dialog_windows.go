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
	privacyTextControl     = 102
	privacyLabelControl    = 103
	privacyLanguageControl = 104
	privacyLanguageLabel   = 105
	privacyHeadingControl  = 106
	privacyLocalControl    = 107
	privacyWindowControl   = 108
	privacyBrowserControl  = 109
	privacyIconControl     = 110
	privacyDialogTooSmall  = 3

	wmSetFont       = 0x0030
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
	ssIcon          = 0x0003
	stmSetIcon      = 0x0170
	emSetMargins    = 0x00d3
	ecBothMargins   = 0x0003
	cbAddString     = 0x0143
	cbGetCurSel     = 0x0147
	cbSetCurSel     = 0x014e
	cbnSelChange    = 0x0001
	cbsDropDownList = 0x0003
	dialogButton    = 0x0080
	dialogEdit      = 0x0081
	dialogStatic    = 0x0082
	dialogCombo     = 0x0085
)

var (
	privacyGDI         = windows.NewLazySystemDLL("gdi32.dll")
	createPrivacyFont  = privacyGDI.NewProc("CreateFontW")
	deletePrivacyFont  = privacyGDI.NewProc("DeleteObject")
	dialogBoxIndirect  = user32.NewProc("DialogBoxIndirectParamW")
	endDialog          = user32.NewProc("EndDialog")
	setDlgItemText     = user32.NewProc("SetDlgItemTextW")
	sendDlgItemMessage = user32.NewProc("SendDlgItemMessageW")
	getPrivacyDPI      = user32.NewProc("GetDpiForSystem")
	privacyDialogProc  = windows.NewCallback(handlePrivacyDialog)
)

type privacyDialogText struct {
	heading, localData, desktopSummary, browserSummary string
	label, language, notice, desktop, browser, cancel  string
	shortDesktop, shortBrowser                         string
}

func (t privacyDialogText) startupLabels(short bool) [3]string {
	if short {
		return [3]string{t.cancel, t.shortBrowser, t.shortDesktop}
	}
	return [3]string{t.cancel, t.browser, t.desktop}
}

func privacyDialogCopy(german bool) privacyDialogText {
	if german {
		return privacyDialogText{
			heading:        "RailKeeper starten",
			localData:      "Deine Sammlung liegt im lokalen Datenordner auf diesem PC.",
			desktopSummary: "RailKeeper-Fenster: Verwendet WebView2 für das eigene Programmfenster.",
			browserSummary: "Standardbrowser: Öffnet die lokale Seite im eingestellten Browser.",
			label:          "Datenschutzhinweise",
			language:       "Sprache",
			notice:         privacyNoticeDE,
			desktop:        "Im RailKeeper-Fenster starten",
			browser:        "Im Standardbrowser starten",
			cancel:         "Abbrechen",
			shortDesktop:   "Eigenes Fenster",
			shortBrowser:   "Standardbrowser",
		}
	}
	return privacyDialogText{
		heading:        "Start RailKeeper",
		localData:      "Your collection is stored in the local data folder on this PC.",
		desktopSummary: "RailKeeper window: Uses WebView2 for the dedicated app window.",
		browserSummary: "Default browser: Opens the local page in your current default browser.",
		label:          "Privacy information",
		language:       "Language",
		notice:         privacyNoticeEN,
		desktop:        "Start in the RailKeeper window",
		browser:        "Start in the default browser",
		cancel:         "Cancel",
		shortDesktop:   "App window",
		shortBrowser:   "Default browser",
	}
}

func windowsPrivacyText(notice string) string {
	return strings.ReplaceAll(strings.TrimSuffix(notice, "\n"), "\n", "\r\n")
}

func showPrivacyDialog() (int32, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	dpi := uintptr(96)
	if getPrivacyDPI.Find() == nil {
		dpi, _, _ = getPrivacyDPI.Call()
	}
	headingHeight := -int(15 * dpi / 72)
	// A negative height specifies the character height. Weight 600 is semibold.
	font, _, _ := createPrivacyFont.Call(uintptr(headingHeight), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(wide("Segoe UI"))))
	if font != 0 {
		defer deletePrivacyFont.Call(font)
	}

	template := privacyDialogTemplate()
	result, _, callErr := dialogBoxIndirect.Call(
		0, uintptr(unsafe.Pointer(&template[0])), 0, privacyDialogProc, font,
	)
	runtime.KeepAlive(template)
	if int32(result) == -1 {
		return 0, fmt.Errorf("show the Windows privacy dialog: %w", callErr)
	}
	if result == privacyDialogTooSmall {
		return 0, fmt.Errorf("Die Windows-Arbeitsfläche ist zu klein für den Datenschutzhinweis. Vergrößere die nutzbare Fläche oder reduziere die Anzeigeskalierung. / The Windows work area is too small for the privacy notice. Increase the usable area or reduce display scaling.")
	}
	return int32(result), nil
}

func handlePrivacyDialog(hwnd, message, wParam, lParam uintptr) uintptr {
	switch message {
	case wmInitDialog:
		if icon := setRailKeeperDialogIcon(hwnd); icon != 0 {
			sendDlgItemMessage.Call(hwnd, privacyIconControl, stmSetIcon, icon, 0)
		}
		if lParam != 0 {
			sendDlgItemMessage.Call(hwnd, privacyHeadingControl, wmSetFont, lParam, 1)
		}
		sendDlgItemMessage.Call(hwnd, privacyTextControl, emSetMargins, ecBothMargins, 8|8<<16)
		german := windowsUsesGerman()
		for _, name := range []string{"Deutsch", "English"} {
			sendDlgItemMessage.Call(hwnd, privacyLanguageControl, cbAddString, 0, uintptr(unsafe.Pointer(wide(name))))
		}
		selected := uintptr(1)
		if german {
			selected = 0
		}
		sendDlgItemMessage.Call(hwnd, privacyLanguageControl, cbSetCurSel, selected, 0)
		if !fitPrivacyDialog(hwnd) {
			endDialog.Call(hwnd, privacyDialogTooSmall)
			return 1
		}
		setPrivacyDialogLanguage(hwnd, german)
		return 1 // Windows focuses the first tab stop, the privacy text.
	case wmClose:
		endDialog.Call(hwnd, startupCancel)
		return 1
	case wmCommand:
		switch uint16(wParam) {
		case privacyLanguageControl:
			if uint16(wParam>>16) == cbnSelChange {
				selected, _, _ := sendDlgItemMessage.Call(hwnd, privacyLanguageControl, cbGetCurSel, 0, 0)
				setPrivacyDialogLanguage(hwnd, selected == 0)
				return 1
			}
		case startupDesktop, startupBrowser, startupCancel:
			endDialog.Call(hwnd, uintptr(uint16(wParam)))
			return 1
		}
	}
	return 0
}

func setPrivacyDialogLanguage(hwnd uintptr, german bool) {
	text := privacyDialogCopy(german)
	heading, _, _ := privacyGetDlgItem.Call(hwnd, privacyHeadingControl)
	index := int32(gwlStyle)
	style, _, _ := privacyGetWindowLong.Call(heading, uintptr(index))
	actions := text.startupLabels(style&wsVisible == 0)
	for _, control := range []struct {
		id   uintptr
		text string
	}{
		{privacyHeadingControl, text.heading},
		{privacyLocalControl, text.localData},
		{privacyWindowControl, text.desktopSummary},
		{privacyBrowserControl, text.browserSummary},
		{privacyLabelControl, text.label},
		{privacyLanguageLabel, text.language},
		{privacyTextControl, windowsPrivacyText(text.notice)},
		{startupCancel, actions[0]},
		{startupBrowser, actions[1]},
		{startupDesktop, actions[2]},
	} {
		setDlgItemText.Call(hwnd, control.id, uintptr(unsafe.Pointer(wide(control.text))))
	}
}

func privacyDialogTemplate() []uint16 {
	// Standard DLGTEMPLATE, followed by DWORD-aligned DLGITEMTEMPLATE entries.
	// Positions are dialog units, based on the same font as the native controls.
	style := uint32(wsPopup | wsVisible | wsCaption | wsSysMenu | dsSetFont | dsModalFrame | dsCenter)
	dialog := []uint16{uint16(style), uint16(style >> 16), 0, 0, 0, 0, 0, 340, 224}
	dialog = append(dialog, 0, 0) // No menu, standard dialog class.
	dialog = appendDialogString(dialog, "RailKeeper")
	dialog = append(dialog, 9)
	dialog = appendDialogString(dialog, "Segoe UI")
	controls := []struct {
		id, class, x, y, width, height uint16
		style                          uint32
		title                          string
	}{
		{privacyIconControl, dialogStatic, 12, 8, 24, 23, ssIcon, ""},
		{privacyHeadingControl, dialogStatic, 39, 11, 289, 20, 0, ""},
		{privacyLocalControl, dialogStatic, 12, 36, 316, 12, 0, ""},
		{privacyWindowControl, dialogStatic, 12, 51, 316, 12, 0, ""},
		{privacyBrowserControl, dialogStatic, 12, 64, 316, 12, 0, ""},
		{privacyLabelControl, dialogStatic, 12, 88, 210, 12, 0, ""},
		{privacyTextControl, dialogEdit, 12, 104, 316, 83, wsBorder | wsVScroll | wsTabStop | esMultiline | esAutoVScroll | esReadOnly, ""},
		{startupCancel, dialogButton, 12, 198, 100, 17, wsTabStop, ""},
		{startupBrowser, dialogButton, 120, 198, 100, 17, wsTabStop, ""},
		{startupDesktop, dialogButton, 228, 198, 100, 17, wsTabStop, ""},
		{privacyLanguageLabel, dialogStatic, 232, 88, 37, 12, 0, ""},
		{privacyLanguageControl, dialogCombo, 274, 84, 54, 47, wsTabStop | cbsDropDownList, ""},
	}
	dialog[4] = uint16(len(controls))
	for _, control := range controls {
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
