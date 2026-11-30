"""One-off test of physical Windows DPI scaling and keyboard focus on the original PR 435 ZIP."""

import ctypes as ct
from ctypes import wintypes as win
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import time
import zlib

import test_windows_launcher as q

DWORD, LONG = win.DWORD, win.LONG
HANDLE, HWND = win.HANDLE, win.HWND
UINT = win.UINT
UPTR = win.WPARAM
LP = ct.c_void_p
gdi = ct.WinDLL("gdi32", use_last_error=True)
shcore = ct.WinDLL("shcore", use_last_error=True)

set_dpi_context = q.api(q.user, "SetProcessDpiAwarenessContext", win.BOOL, HANDLE)
display_sizes = q.api(q.user, "GetDisplayConfigBufferSizes", LONG, UINT, ct.POINTER(UINT), ct.POINTER(UINT))
display_query = q.api(q.user, "QueryDisplayConfig", LONG, UINT, ct.POINTER(UINT), LP, ct.POINTER(UINT), LP, LP)
display_read = q.api(q.user, "DisplayConfigGetDeviceInfo", LONG, LP)
display_write = q.api(q.user, "DisplayConfigSetDeviceInfo", LONG, LP)
monitor_from_point = q.api(q.user, "MonitorFromPoint", HANDLE, win.POINT, DWORD)
monitor_info = q.api(q.user, "GetMonitorInfoW", win.BOOL, HANDLE, LP)
monitor_dpi = q.api(shcore, "GetDpiForMonitor", LONG, HANDLE, ct.c_int, ct.POINTER(UINT), ct.POINTER(UINT))
foreground = q.api(q.user, "GetForegroundWindow", HWND)
activate = q.api(q.user, "SetForegroundWindow", win.BOOL, HWND)
enum_settings = q.api(q.user, "EnumDisplaySettingsW", win.BOOL, win.LPCWSTR, DWORD, LP)
change_settings = q.api(q.user, "ChangeDisplaySettingsW", LONG, LP, DWORD)
gui_thread = q.api(q.user, "GetGUIThreadInfo", win.BOOL, DWORD, LP)
send_input = q.api(q.user, "SendInput", UINT, UINT, LP, ct.c_int)
get_dc = q.api(q.user, "GetDC", HANDLE, HWND)
release_dc = q.api(q.user, "ReleaseDC", ct.c_int, HWND, HANDLE)
mem_dc = q.api(gdi, "CreateCompatibleDC", HANDLE, HANDLE)
delete_dc = q.api(gdi, "DeleteDC", win.BOOL, HANDLE)
delete_object = q.api(gdi, "DeleteObject", win.BOOL, HANDLE)
select_object = q.api(gdi, "SelectObject", HANDLE, HANDLE, HANDLE)
create_dib = q.api(gdi, "CreateDIBSection", HANDLE, HANDLE, LP, UINT, ct.POINTER(LP), HANDLE, DWORD)
blit = q.api(gdi, "BitBlt", win.BOOL, HANDLE, ct.c_int, ct.c_int, ct.c_int, ct.c_int,
             HANDLE, ct.c_int, ct.c_int, DWORD)

SCALES = (100, 125, 150, 175, 200, 225, 250, 300, 350, 400, 450, 500)
FOCUS = ((q.PRIVACY_TEXT, "notice"), (q.CANCEL_START, "cancel"), (q.START_BROWSER, "browser"),
         (q.START_DESKTOP, "window"), (q.PRIVACY_LANGUAGE, "language"))
OUTPUT = Path("output/windows-focus-scale")


class Luid(ct.Structure):
    _fields_ = [("low", DWORD), ("high", LONG)]


class DisplayPath(ct.Structure):
    _fields_ = [("adapter", Luid), ("source", UINT), ("rest", ct.c_byte * 60)]


class DeviceHeader(ct.Structure):
    _fields_ = [("kind", LONG), ("size", UINT), ("adapter", Luid), ("source", UINT)]


class ScaleRead(ct.Structure):
    _fields_ = [("header", DeviceHeader), ("minimum", LONG), ("current", LONG), ("maximum", LONG)]


class ScaleWrite(ct.Structure):
    _fields_ = [("header", DeviceHeader), ("relative", LONG)]


class DevMode(ct.Structure):
    _fields_ = [("device", win.WCHAR * 32), ("spec_version", win.WORD), ("driver_version", win.WORD),
                ("size", win.WORD), ("driver_extra", win.WORD), ("fields", DWORD),
                ("display_union", ct.c_byte * 16), ("print_options", win.WORD * 5),
                ("form", win.WCHAR * 32), ("log_pixels", win.WORD), ("bits", DWORD),
                ("width", DWORD), ("height", DWORD), ("flags", DWORD), ("frequency", DWORD),
                ("tail", DWORD * 8)]


class MonitorInfo(ct.Structure):
    _fields_ = [("size", DWORD), ("bounds", win.RECT), ("work", win.RECT), ("flags", DWORD)]


class GuiInfo(ct.Structure):
    _fields_ = [("size", DWORD), ("flags", DWORD), ("active", HWND), ("focus", HWND),
                ("capture", HWND), ("menu_owner", HWND), ("move_size", HWND), ("caret", HWND),
                ("caret_rect", win.RECT)]


class KeyInput(ct.Structure):
    _fields_ = [("vk", win.WORD), ("scan", win.WORD), ("flags", DWORD), ("time", DWORD), ("extra", UPTR)]


class MouseInput(ct.Structure):
    _fields_ = [("x", LONG), ("y", LONG), ("data", DWORD), ("flags", DWORD), ("time", DWORD), ("extra", UPTR)]


class InputUnion(ct.Union):
    _fields_ = [("key", KeyInput), ("mouse", MouseInput)]


class Input(ct.Structure):
    _fields_ = [("kind", DWORD), ("value", InputUnion)]


def check(result, description):
    q.require(result == 0, f"{description}: Windows error {result}")


def monitor_state():
    monitor = monitor_from_point(win.POINT(0, 0), 1)
    info = MonitorInfo(size=ct.sizeof(MonitorInfo))
    q.require_win32(monitor_info(monitor, ct.byref(info)), "Read physical monitor work area")
    x, y = UINT(), UINT()
    check(monitor_dpi(monitor, 0, ct.byref(x), ct.byref(y)), "Read effective monitor DPI")
    q.require(x.value == y.value, f"Unequal monitor DPI: {x.value}, {y.value}")
    return x.value, rect(info.bounds), rect(info.work)


def get_display_source():
    paths, modes = UINT(), UINT()
    check(display_sizes(2, ct.byref(paths), ct.byref(modes)), "Get active display counts")
    q.require(paths.value > 0 and modes.value > 0, "No physical display path on the runner.")
    path = (DisplayPath * paths.value)()
    mode = ct.create_string_buffer(64 * modes.value)
    check(display_query(2, ct.byref(paths), path, ct.byref(modes), mode, None), "Read active display paths")
    q.require(paths.value == 1, f"Expected one active CI monitor, found {paths.value}.")
    return path[0]


def read_scale(source):
    state = ScaleRead(DeviceHeader(-3, ct.sizeof(ScaleRead), source.adapter, source.source))
    check(display_read(ct.byref(state)), "Read the monitor's supported scale range")
    return state


def set_scale(source, relative, dpi):
    request = ScaleWrite(DeviceHeader(-4, ct.sizeof(ScaleWrite), source.adapter, source.source), relative)
    check(display_write(ct.byref(request)), "Set display scale on the disposable CI runner")
    q.wait_until(lambda: monitor_state()[0] == dpi and read_scale(source).current == relative,
                 f"Windows did not apply the requested effective {dpi} DPI.", seconds=12)


def rect(value):
    return value.left, value.top, value.right, value.bottom


def current_mode():
    q.require(ct.sizeof(DevMode) == 220, "Invalid DEVMODEW ABI for this Windows process.")
    mode = DevMode(size=ct.sizeof(DevMode))
    q.require_win32(enum_settings(None, 0xffffffff, ct.byref(mode)), "Read the current physical display mode")
    return mode


def larger_desktop(original):
    modes = {}
    index = 0
    while True:
        mode = DevMode(size=ct.sizeof(DevMode))
        if not enum_settings(None, index, ct.byref(mode)):
            break
        index += 1
        resolution = (mode.width, mode.height)
        if mode.bits == original.bits and mode.width <= 2560 and mode.height <= 1600:
            modes[resolution] = mode
    print("Supported physical resolutions:", sorted(modes))
    candidates = sorted(modes, key=lambda res: (min(res[0] / 800, res[1] / 600), res[0] * res[1]), reverse=True)
    for width, height in candidates:
        if width <= original.width or height <= original.height:
            continue
        mode = modes[(width, height)]
        if change_settings(ct.byref(mode), 2) != 0:
            continue
        if change_settings(ct.byref(mode), 0) == 0:
            q.wait_until(lambda: monitor_state()[1][2:] == (width, height),
                         "The physical desktop did not switch resolution.", seconds=8)
            print(f"Temporarily changed the physical desktop to {width} x {height}.")
            return
    print("The runner did not accept a larger physical desktop.")


def focus_of(dialog):
    info = GuiInfo(size=ct.sizeof(GuiInfo))
    thread = q.window_pid(dialog, None)
    q.require_win32(gui_thread(thread, ct.byref(info)), "Read actual GUI-thread keyboard focus")
    return info.focus


def press(dialog, *keys):
    q.require(foreground() == dialog, "The test dialog is not the foreground input target.")
    events = [Input(1, InputUnion(key=KeyInput(key, 0, 0, 0, 0))) for key in keys]
    events.extend(Input(1, InputUnion(key=KeyInput(key, 0, 2, 0, 0))) for key in reversed(keys))
    inputs = (Input * len(events))(*events)
    q.require_win32(send_input(len(inputs), inputs, ct.sizeof(Input)) == len(inputs), "Send physical-style keyboard events")


def intersection(a, b):
    return max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])


def inside(bounds, area):
    return intersection(bounds, area) == bounds


def capture(bounds, name):
    left, top, right, bottom = bounds
    width, height = right - left, bottom - top
    q.require(width > 0 and height > 0, "The dialog is outside the captured screen.")
    screen = get_dc(None)
    q.require_win32(screen, "Open the physical screen DC")
    dc = mem_dc(screen)
    dib, previous = None, None
    try:
        q.require_win32(dc, "Create capture DC")
        header = ct.create_string_buffer(struct.pack("<IiiHHIIiiII", 40, width, -height, 1, 32, 0, 0, 0, 0, 0, 0))
        address = LP()
        dib = create_dib(dc, header, 0, ct.byref(address), None, 0)
        q.require_win32(dib and address.value, "Allocate screen capture pixels")
        previous = select_object(dc, dib)
        q.require_win32(previous, "Select capture bitmap")
        q.require_win32(blit(dc, 0, 0, width, height, screen, left, top, 0x40CC0020), "Read rendered screen pixels")
        bgra = ct.string_at(address, width * height * 4)
    finally:
        if previous:
            select_object(dc, previous)
        if dib:
            delete_object(dib)
        if dc:
            delete_dc(dc)
        release_dc(None, screen)

    rgb = bytearray(width * height * 3)
    rgb[::3], rgb[1::3], rgb[2::3] = bgra[2::4], bgra[1::4], bgra[::4]
    stride = width * 3
    data = b"".join(b"\0" + rgb[y:y + stride] for y in range(0, len(rgb), stride))

    def chunk(kind, payload):
        return struct.pack(">I", len(payload)) + kind + payload + struct.pack(">I", zlib.crc32(kind + payload))

    image = b"\x89PNG\r\n\x1a\n"
    image += chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0))
    image += chunk(b"IDAT", zlib.compress(data)) + chunk(b"IEND", b"")
    (OUTPUT / f"{name}.png").write_bytes(image)
    return rgb


def changed_pixels(focused, unfocused, viewport, control):
    left, top, right, bottom = intersection(viewport, control)
    width = viewport[2] - viewport[0]
    x0 = left - viewport[0]
    x1 = right - viewport[0]
    count = 0
    for y in range(top - viewport[1], bottom - viewport[1]):
        for x in range(x0, x1):
            start = (y * width + x) * 3
            if max(abs(focused[start + channel] - unfocused[start + channel]) for channel in range(3)) >= 24:
                count += 1
    return count


def examine(package, cache, data, percent, locale, result):
    address = q.use_isolated_address()
    data.mkdir()
    os.environ["RAILKEEPER_DATA_DIR"] = str(data)
    with subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=data, stdin=subprocess.DEVNULL) as launcher:
        try:
            dialog = q.startup_dialog(launcher, address, cache)
            controls = [q.dialog_control(dialog, ident) for ident, _ in FOCUS]
            text, *_, lang = controls
            index = {"de": 0, "en": 1}[locale]
            q.require(q.dialog_message(lang, q.CB_SETCURSEL, index) == index, "The requested language is unavailable.")
            q.dialog_message(dialog, q.WM_COMMAND, q.PRIVACY_LANGUAGE | (q.CBN_SELCHANGE << 16), lang)
            expected = (package / f"PRIVACY-Windows.{locale}.txt").read_text(encoding="utf-8").rstrip("\n")
            q.require(q.control_text(text).replace("\r\n", "\n") == expected, "The shown text differs from the ZIP.")
            q.require(tuple(q.control_text(h) for h in (controls[3], controls[2], controls[1])) == q.CHOICES[locale],
                      "The three actions are unavailable or are not in the expected language.")
            if foreground() != dialog:
                activate(dialog)
            q.wait_until(lambda: foreground() == dialog, "The original dialog did not become foreground.", seconds=5)
            q.require(focus_of(dialog) == text, "The disclosure did not receive the initial keyboard focus.")
            dpi, screen, work = monitor_state()
            bounds = rect(q.window_rect(dialog))
            viewport = intersection(bounds, screen)
            control_bounds = [rect(q.window_rect(h)) for h in controls]
            result.update(monitor_dpi=dpi, window_dpi=q.get_dpi(dialog), display=screen, work_area=work, dialog=bounds,
                          controls={name: limits for (_, name), limits in zip(FOCUS, control_bounds)},
                          fully_in_work_area=inside(bounds, work),
                          controls_within_dialog_and_display=all(inside(box, viewport) for box in control_bounds),
                          tab_order=[], reverse_tab_order=[])
            shots = []
            for i, ((_, name), hwnd) in enumerate(zip(FOCUS, controls)):
                if i:
                    press(dialog, 0x09)
                q.wait_until(lambda: focus_of(dialog) == hwnd, f"Tab did not focus {name}.", seconds=3)
                result["tab_order"].append(name)
                time.sleep(0.12)
                shots.append(capture(viewport, f"{percent}-{locale}-{name}"))
            for (_, name), hwnd in reversed(list(zip(FOCUS, controls))[:-1]):
                press(dialog, 0x10, 0x09)
                q.wait_until(lambda: focus_of(dialog) == hwnd, f"Shift+Tab did not focus {name}.", seconds=3)
                result["reverse_tab_order"].append(name)
            result["focus_pixels_changed"] = {
                name: changed_pixels(shots[i], shots[(i + 1) % len(shots)], viewport, box)
                for i, ((_, name), box) in enumerate(zip(FOCUS, control_bounds))
            }
            line = q.dialog_message(text, q.EM_GETFIRSTVISIBLELINE)
            press(dialog, 0x22)
            q.wait_until(lambda: q.dialog_message(text, q.EM_GETFIRSTVISIBLELINE) > line,
                         "Page Down did not scroll the disclosure.", seconds=3)
            press(dialog, q.VK_ESCAPE)
            q.require(launcher.wait(10) == 0 and not q.health(address), "Escape did not cancel cleanly before startup.")
            q.require(not (cache / "RailKeeper" / "WebView2").exists(), "The focus test started WebView2.")
            result["escape_and_scroll"] = True
        finally:
            if launcher.poll() is None:
                launcher.kill()
                launcher.wait(10)


def main():
    q.require(os.environ.get("GITHUB_ACTIONS") == "true" and os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted",
              "This test changes display settings only on a disposable GitHub-hosted runner.")
    q.require_win32(set_dpi_context(HANDLE(-4)), "Enable per-monitor physical coordinates for the test tool")
    package = Path(sys.argv[1]).resolve(strict=True)
    OUTPUT.mkdir(parents=True, exist_ok=True)
    report = {"cases": []}
    failures = []
    try:
        initial, screen, _ = monitor_state()
        original_mode = current_mode()
        original_source = get_display_source()
        original_scale = read_scale(original_source)
        report.update(initial_dpi=initial, initial_display=screen)
        with tempfile.TemporaryDirectory(prefix="railkeeper-435-focus-") as temp:
            root = Path(temp)
            cache = root / "Windows profile"
            cache.mkdir()
            os.environ.update(LOCALAPPDATA=str(cache), RAILKEEPER_OPEN_BROWSER="false")

            def cases_at(percent):
                source = get_display_source()
                scale = read_scale(source)
                current = monitor_state()[0] * 100 // 96
                relative = scale.current + SCALES.index(percent) - SCALES.index(current)
                if not scale.minimum <= relative <= scale.maximum:
                    failures.append(f"The runner display does not offer {percent}% in its current mode.")
                    return False
                if current != percent:
                    set_scale(source, relative, percent * 96 // 100)
                q.require(monitor_state()[0] == percent * 96 // 100, "Measured DPI differs from requested DPI.")
                for locale in ("de", "en"):
                    case = {"scale": percent, "language": locale}
                    report["cases"].append(case)
                    try:
                        examine(package, cache, root / f"{percent}-{locale}", percent, locale, case)
                    except (RuntimeError, OSError, subprocess.TimeoutExpired) as exc:
                        case["error"] = str(exc)
                    print(json.dumps(case, ensure_ascii=True))
                return True

            try:
                cases_at(100)
                larger_desktop(original_mode)
                tried_high = [cases_at(percent) for percent in (150, 200)]
                if not any(tried_high):
                    cases_at(125)
            finally:
                current = current_mode()
                if (current.width, current.height) != (original_mode.width, original_mode.height):
                    check(change_settings(ct.byref(original_mode), 0), "Restore the initial display mode")
                    q.wait_until(lambda: monitor_state()[1] == screen,
                                 "The original desktop bounds were not restored.", seconds=8)
                source = get_display_source()
                if monitor_state()[0] != initial or read_scale(source).current != original_scale.current:
                    set_scale(source, original_scale.current, initial)
                report["restored_dpi"], report["restored_display"], _ = monitor_state()
    finally:
        report["setup_notes"] = failures
        (OUTPUT / "report.json").write_text(json.dumps(report, indent=2), encoding="utf-8")
        for failure in failures:
            print(failure)
    q.require(len(report["cases"]) >= 4, "No shape was exercised at a verified higher display scale.")
    for case in report["cases"]:
        q.require("error" not in case, case.get("error"))
        q.require(case["fully_in_work_area"] and case["controls_within_dialog_and_display"],
                  f"Clipped dialog or control at {case['scale']}% ({case['language']}).")
        q.require(all(count >= 3 for count in case["focus_pixels_changed"].values()),
                  f"A control showed no distinct rendered focus at {case['scale']}% ({case['language']}).")


if __name__ == "__main__":
    main()
