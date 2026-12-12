package main

import "unsafe"

const (
	wmGetFont       = 0x0031
	monitorNearest  = 2
	swpKeepZOrder   = 0x0004
	swpNoActivate   = 0x0010
	dtWordBreak     = 0x0010
	dtSingleLine    = 0x0020
	dtCalculateRect = 0x0400
	dtNoPrefix      = 0x0800
	gwlStyle        = -16
	bsMultiline     = 0x2000
)

var (
	privacyMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	privacyGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	privacyGetWindowRect     = user32.NewProc("GetWindowRect")
	privacyMapDialogRect     = user32.NewProc("MapDialogRect")
	privacySetWindowPos      = user32.NewProc("SetWindowPos")
	privacyGetDlgItem        = user32.NewProc("GetDlgItem")
	privacyGetWindowLong     = user32.NewProc("GetWindowLongW")
	privacySetWindowLong     = user32.NewProc("SetWindowLongW")
	privacyGetDC             = user32.NewProc("GetDC")
	privacyReleaseDC         = user32.NewProc("ReleaseDC")
	privacyDrawText          = user32.NewProc("DrawTextW")
	privacySelectObject      = privacyGDI.NewProc("SelectObject")
)

type privacyRect struct {
	left, top, right, bottom int32
}

func (r privacyRect) width() int32  { return r.right - r.left }
func (r privacyRect) height() int32 { return r.bottom - r.top }

type privacyMonitorInfo struct {
	size          uint32
	monitor, work privacyRect
	flags         uint32
}

type privacyUnits struct {
	baseX, baseY int32
}

func (u privacyUnits) x(dlu int32) int32 { return (dlu*u.baseX + 2) / 4 }
func (u privacyUnits) y(dlu int32) int32 { return (dlu*u.baseY + 4) / 8 }

func fitPrivacyDialog(hwnd uintptr) bool {
	monitor, _, _ := privacyMonitorFromWindow.Call(hwnd, monitorNearest)
	info := privacyMonitorInfo{size: uint32(unsafe.Sizeof(privacyMonitorInfo{}))}
	if ok, _, _ := privacyGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return true
	}
	var window, client privacyRect
	if ok, _, _ := privacyGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&window))); ok == 0 {
		return true
	}
	if window.left >= info.work.left && window.top >= info.work.top &&
		window.right <= info.work.right && window.bottom <= info.work.bottom {
		return true
	}
	if ok, _, _ := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client))); ok == 0 {
		return true
	}
	base := privacyRect{right: 4, bottom: 8}
	if ok, _, _ := privacyMapDialogRect.Call(hwnd, uintptr(unsafe.Pointer(&base))); ok == 0 {
		return true
	}
	units := privacyUnits{base.right, base.bottom}
	frameWidth, frameHeight := window.width()-client.width(), window.height()-client.height()
	width := min(client.width(), info.work.width()-frameWidth-units.x(8))
	height := min(client.height(), info.work.height()-frameHeight-units.y(8))
	if width <= 2*units.x(8) || height <= 2*units.y(5) {
		return false
	}

	dc, _, _ := privacyGetDC.Call(hwnd)
	if dc == 0 {
		return true
	}
	defer privacyReleaseDC.Call(hwnd, dc)
	layout := privacyCompactLayout{hwnd: hwnd, dc: dc, units: units, width: width, height: height}
	if !layout.place(false) {
		layout.width = min(client.width(), info.work.width()-frameWidth-units.x(2))
		layout.height = min(client.height(), info.work.height()-frameHeight-units.y(2))
		if !layout.place(true) {
			return false
		}
	}

	// The initial centering used the full-size template. Recenter after fitting it.
	outerWidth, outerHeight := layout.width+frameWidth, layout.height+frameHeight
	x := info.work.left + (info.work.width()-outerWidth)/2
	y := info.work.top + (info.work.height()-outerHeight)/2
	movePrivacyWindow(hwnd, x, y, outerWidth, outerHeight)
	return true
}

type privacyCompactLayout struct {
	hwnd, dc      uintptr
	units         privacyUnits
	width, height int32
}

func (l privacyCompactLayout) place(short bool) bool {
	de, en := privacyDialogCopy(true), privacyDialogCopy(false)
	gutter, marginY := l.units.x(8), l.units.y(5)
	rowGap := l.units.y(3)
	if short {
		gutter, marginY, rowGap = l.units.x(4), l.units.y(2), l.units.y(1)
	}
	width := l.width - 2*gutter
	top, heading := marginY, int32(0)
	headingOffset := int32(0)
	var icon privacyRect
	if !short {
		privacyGetWindowRect.Call(l.control(privacyIconControl), uintptr(unsafe.Pointer(&icon)))
		headingOffset = icon.width() + l.units.x(3)
		headingWidth := width - headingOffset
		if headingWidth <= 0 {
			return false
		}
		heading = max(l.units.y(14), l.heightOf(privacyHeadingControl, headingWidth, de.heading, en.heading))
		top += max(heading, icon.height()) + rowGap
	}

	deActions, enActions := de.startupLabels(short), en.startupLabels(short)
	actions := []struct {
		id     uintptr
		de, en string
	}{
		{startupCancel, deActions[0], enActions[0]},
		{startupBrowser, deActions[1], enActions[1]},
		{startupDesktop, deActions[2], enActions[2]},
	}
	actionGap := l.units.x(5)
	buttonPadding := l.units.x(10)
	if short {
		actionGap, buttonPadding = l.units.x(3), l.units.x(4)
	}
	buttonWidth, buttonHeight := width, l.units.y(15)
	longest, captionHeight := int32(0), int32(0)
	for _, action := range actions {
		for _, label := range []string{action.de, action.en} {
			bounds := l.textBounds(action.id, label, 0, dtSingleLine)
			longest = max(longest, bounds.width())
			captionHeight = max(captionHeight, bounds.height())
		}
	}
	if short {
		buttonHeight = captionHeight + l.units.y(4)
	}
	stacked := (width-2*actionGap)/3 < longest+buttonPadding
	multiline := stacked && longest+buttonPadding > width
	actionHeight := buttonHeight
	if stacked {
		if multiline {
			for _, action := range actions {
				buttonHeight = max(buttonHeight, l.heightOf(action.id, max(1, width-buttonPadding), action.de, action.en)+l.units.y(4))
			}
		}
		actionHeight = 3*buttonHeight + 2*rowGap
	} else {
		buttonWidth = (width - 2*actionGap) / 3
	}
	actionTop := l.height - marginY - actionHeight

	summaries := []struct {
		id     uintptr
		de, en string
	}{
		{privacyLocalControl, de.localData, en.localData},
		{privacyWindowControl, de.desktopSummary, en.desktopSummary},
		{privacyBrowserControl, de.browserSummary, en.browserSummary},
	}
	summaryHeights := make([]int32, len(summaries))
	summaryHeight := rowGap
	for i, summary := range summaries {
		summaryHeights[i] = max(l.units.y(8), l.heightOf(summary.id, width, summary.de, summary.en))
		summaryHeight += summaryHeights[i] + l.units.y(2)
	}

	labelHeight := max(l.units.y(10), l.heightOf(privacyLabelControl, width, de.label, en.label))
	comboWidth := l.units.x(54)
	languageWidth := l.units.x(43)
	if width < languageWidth+comboWidth {
		return false
	}
	var combo privacyRect
	privacyGetWindowRect.Call(l.control(privacyLanguageControl), uintptr(unsafe.Pointer(&combo)))
	languageHeight := max(labelHeight, combo.height())
	labelWidth := width - comboWidth - languageWidth - actionGap
	labelTextWidth := max(l.textBounds(privacyLabelControl, de.label, 0, dtSingleLine).width(),
		l.textBounds(privacyLabelControl, en.label, 0, dtSingleLine).width())
	inline := labelWidth >= labelTextWidth
	labelRows := languageHeight
	if !inline && !short {
		labelRows += labelHeight + rowGap
	}
	noticeEnd := actionTop - rowGap
	lineHeight := l.textBounds(privacyTextControl, "Ag", 0, dtSingleLine).height()
	noticeMinHeight := 5*lineHeight + l.units.y(2)
	if short {
		noticeMinHeight = 2*lineHeight + l.units.y(2)
	}
	if noticeEnd-top-labelRows-rowGap < noticeMinHeight {
		return false
	}
	if short {
		// The native title and the heading in the notice identify this shorter dialog.
		showWindow.Call(l.control(privacyIconControl), 0)
		showWindow.Call(l.control(privacyHeadingControl), 0)
		if !inline {
			showWindow.Call(l.control(privacyLabelControl), 0)
		}
	} else {
		l.move(privacyIconControl, gutter, marginY, icon.width(), icon.height())
		l.move(privacyHeadingControl, gutter+headingOffset, marginY, width-headingOffset, heading)
	}
	if !short && noticeEnd-top-summaryHeight-labelRows-rowGap >= noticeMinHeight {
		for i, summary := range summaries {
			l.move(summary.id, gutter, top, width, summaryHeights[i])
			top += summaryHeights[i] + l.units.y(2)
		}
		top += rowGap
	} else {
		// The complete notice also explains local data and both startup paths.
		for _, summary := range summaries {
			showWindow.Call(l.control(summary.id), 0)
		}
	}

	languageTop := top
	if !inline {
		labelWidth = width
		if !short {
			languageTop += labelHeight + rowGap
		}
	}
	l.move(privacyLabelControl, gutter, top, labelWidth, labelHeight)
	l.move(privacyLanguageLabel, gutter+max(0, width-comboWidth-languageWidth), languageTop,
		min(languageWidth, width-comboWidth), labelHeight)
	l.move(privacyLanguageControl, gutter+width-comboWidth, languageTop, comboWidth, l.units.y(47))
	top += labelRows + rowGap
	l.move(privacyTextControl, gutter, top, width, noticeEnd-top)

	for i, action := range actions {
		if multiline {
			l.enableMultiline(action.id)
		}
		x, y := gutter+int32(i)*(buttonWidth+actionGap), actionTop
		if stacked {
			x, y = gutter, actionTop+int32(i)*(buttonHeight+rowGap)
		}
		l.move(action.id, x, y, buttonWidth, buttonHeight)
	}
	return true
}

func (l privacyCompactLayout) heightOf(id uintptr, width int32, de, en string) int32 {
	return max(l.textBounds(id, de, width, dtWordBreak).height(), l.textBounds(id, en, width, dtWordBreak).height())
}

func (l privacyCompactLayout) textBounds(id uintptr, text string, width int32, flags uintptr) privacyRect {
	font, _, _ := sendDlgItemMessage.Call(l.hwnd, id, wmGetFont, 0, 0)
	if font != 0 {
		old, _, _ := privacySelectObject.Call(l.dc, font)
		defer privacySelectObject.Call(l.dc, old)
	}
	bounds := privacyRect{right: width}
	privacyDrawText.Call(l.dc, uintptr(unsafe.Pointer(wide(text))), ^uintptr(0),
		uintptr(unsafe.Pointer(&bounds)), flags|dtCalculateRect|dtNoPrefix)
	return bounds
}

func (l privacyCompactLayout) enableMultiline(id uintptr) {
	control := l.control(id)
	index := int32(gwlStyle)
	style, _, _ := privacyGetWindowLong.Call(control, uintptr(index))
	privacySetWindowLong.Call(control, uintptr(index), style|bsMultiline)
}

func (l privacyCompactLayout) control(id uintptr) uintptr {
	control, _, _ := privacyGetDlgItem.Call(l.hwnd, id)
	return control
}

func (l privacyCompactLayout) move(id uintptr, x, y, width, height int32) {
	movePrivacyWindow(l.control(id), x, y, width, height)
}

func movePrivacyWindow(hwnd uintptr, x, y, width, height int32) {
	privacySetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), swpKeepZOrder|swpNoActivate)
}
