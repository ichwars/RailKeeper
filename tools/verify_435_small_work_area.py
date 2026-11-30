"""Verify adaptive first-launch dialog visibility in hosted Windows CI."""

import ctypes as ct
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

import verify_435_focus_scaling as wincheck
import test_windows_launcher as q

DISPLAY_MODES = ((1440, 900),)
RESERVED_WORK_AREAS = ((1280, 1024), (1280, 900), (1024, 768), (1024, 720), (800, 600), (680, 390))
SCALES = (150, 200)
OUTPUT = Path("output/windows-small-work-area")

system_parameters = q.api(q.user, "SystemParametersInfoW", wincheck.win.BOOL,
                          wincheck.UINT, wincheck.UINT, wincheck.LP, wincheck.UINT)

CONTROLS = (*wincheck.FOCUS, (q.PRIVACY_HEADING, "heading"),
            (107, "local-summary"), (108, "window-summary"), (109, "browser-summary"),
            (103, "privacy-label"), (105, "language-label"))


def work_area():
    return wincheck.monitor_state()[2]


def set_work_area(bounds):
    if work_area() != bounds:
        rect = wincheck.win.RECT(*bounds)
        q.require_win32(system_parameters(0x002f, 0, ct.byref(rect), 0),
                        "Apply the temporary desktop work area")
        q.wait_until(lambda: work_area() == bounds,
                     f"Actual Windows work area {work_area()} did not match {bounds}.", seconds=3)


def physical_mode(mode):
    current = wincheck.current_mode()
    suffix = (mode.width, mode.height)
    if (current.width, current.height) != suffix:
        wincheck.check(wincheck.change_settings(ct.byref(mode), 0), f"Apply display mode {suffix}")
        q.wait_until(lambda: wincheck.monitor_state()[1][2:] == suffix,
                     f"The physical display did not switch to {suffix}.", seconds=8)


def enumerated_modes(bits):
    modes = {}
    for i in range(300):
        mode = wincheck.DevMode(size=ct.sizeof(wincheck.DevMode))
        if not wincheck.enum_settings(None, i, ct.byref(mode)):
            break
        if mode.bits == bits:
            modes[(mode.width, mode.height)] = mode
    return modes


def use_scale(percent, report, name):
    source = wincheck.get_display_source()
    state = wincheck.read_scale(source)
    current = wincheck.monitor_state()[0] * 100 // 96
    current_index = wincheck.SCALES.index(current)
    relative = state.current + wincheck.SCALES.index(percent) - current_index
    if not state.minimum <= relative <= state.maximum:
        choices = [p for i, p in enumerate(wincheck.SCALES)
                   if state.minimum <= state.current + i - current_index <= state.maximum]
        entry = {"case": name, "requested_scale": percent, "available_scales": choices,
                 "display": wincheck.monitor_state()[1]}
        report["unsupported"].append(entry)
        print(json.dumps(entry))
        return False
    if relative != state.current or current != percent:
        wincheck.set_scale(source, relative, percent * 96 // 100)
    return True


def measure(package, cache, data, name, percent, locale, requested_work_area=None):
    address = q.use_isolated_address()
    data.mkdir()
    os.environ["RAILKEEPER_DATA_DIR"] = str(data)
    with subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=data, stdin=subprocess.DEVNULL) as launcher:
        try:
            dialog = q.startup_dialog(launcher, address, cache)
            optional = {"local-summary", "window-summary", "browser-summary"}
            handles = {}
            for ident, label in CONTROLS:
                hwnd = q.get_dialog_item(dialog, ident)
                if label in optional | {"heading", "privacy-label"} and not q.is_visible(hwnd):
                    continue
                handles[label] = q.dialog_control(dialog, ident)
            if locale == "de":
                combo = handles["language"]
                q.require(q.dialog_message(combo, q.CB_SETCURSEL, 0) == 0, "German selection unavailable.")
                q.dialog_message(dialog, q.WM_COMMAND, q.PRIVACY_LANGUAGE | (q.CBN_SELCHANGE << 16), combo)
            else:
                combo = handles["language"]
                q.require(q.dialog_message(combo, q.CB_SETCURSEL, 1) == 1, "English selection unavailable.")
                q.dialog_message(dialog, q.WM_COMMAND, q.PRIVACY_LANGUAGE | (q.CBN_SELCHANGE << 16), combo)
            shown = tuple(q.control_text(handles[name]) for name in ("window", "browser", "cancel"))
            labels = q.CHOICES if "heading" in handles else q.SHORT_CHOICES
            q.require(shown == labels[locale], "Dialog actions did not use the expected language.")
            q.require(q.control_text(handles["notice"]).replace("\r\n", "\n") ==
                      (package / f"PRIVACY-Windows.{locale}.txt").read_text(encoding="utf-8").rstrip("\n"),
                      "Visible notice differs from the original ZIP.")

            if wincheck.foreground() != dialog:
                wincheck.activate(dialog)
            q.wait_until(lambda: wincheck.foreground() == dialog,
                         "The dialog did not become the foreground window.", seconds=5)
            time.sleep(0.12)
            dpi, screen, area = wincheck.monitor_state()
            q.require(dpi == q.get_dpi(dialog) == percent * 96 // 100, "Requested DPI was not applied to the dialog.")
            q.require(requested_work_area is None or area == requested_work_area,
                      f"The effective work area changed unexpectedly: {area}")
            bounds = wincheck.rect(q.window_rect(dialog))
            controls = {label: wincheck.rect(q.window_rect(hwnd)) for label, hwnd in handles.items()}
            physical = wincheck.intersection(bounds, screen)
            available = wincheck.intersection(bounds, area)
            wincheck.capture(physical, name)
            if available != physical and available[0] < available[2] and available[1] < available[3]:
                wincheck.capture(available, name + "-within-work-area")
            record = {
                "case": name, "requested_scale": percent, "language": locale,
                "mode": "reserved-work-area" if requested_work_area else "physical-resolution",
                "monitor_dpi": dpi, "window_dpi": q.get_dpi(dialog),
                "display": screen, "work_area": area, "dialog": bounds, "controls": controls,
                "dialog_within_work_area": wincheck.inside(bounds, area),
                "dialog_within_physical_display": wincheck.inside(bounds, screen),
                "controls_outside_work_area": [label for label, box in controls.items() if not wincheck.inside(box, area)],
                "controls_outside_physical_display": [label for label, box in controls.items() if not wincheck.inside(box, screen)],
            }
            actions = [controls[label] for label in ("cancel", "browser", "window")]
            same_size = len({(right - left, bottom - top) for left, top, right, bottom in actions}) == 1
            q.require(same_size, "Startup actions have different sizes.")
            q.require(all(a[0] >= b[2] or a[1] >= b[3] or b[0] >= a[2] or b[1] >= a[3]
                          for a, b in zip(actions, actions[1:])), "Startup actions overlap.")
            q.require(all(controls["notice"][3] < top for _, top, _, _ in actions),
                      "The scroll area overlaps a startup action.")
            record["stacked_actions"] = len({box[1] for box in actions}) == 3
            record["summaries_visible"] = optional.issubset(handles)
            record["heading_visible"] = "heading" in handles
            notice = controls["notice"]
            record["notice_height"] = notice[3] - notice[1]
            q.require(record["notice_height"] >= percent * 80 // 100, "The notice cannot show five full lines.")
            if not record["heading_visible"]:
                q.require(not record["stacked_actions"], "The compact actions do not fit on one row.")
            if requested_work_area == (0, 0, 500, 235) or (requested_work_area == (0, 0, 680, 390) and percent == 200):
                q.require(not record["heading_visible"] and not record["summaries_visible"],
                          "The short area did not exercise the condensed layout.")
            q.require(wincheck.focus_of(dialog) == handles["notice"], "Initial focus is not on the notice.")
            for label in ("cancel", "browser", "window", "language", "notice"):
                wincheck.press(dialog, 0x09)
                q.wait_until(lambda: wincheck.focus_of(dialog) == handles[label],
                             f"Tab did not reach {label}.", seconds=3)
            first_line = q.dialog_message(handles["notice"], q.EM_GETFIRSTVISIBLELINE)
            wincheck.press(dialog, 0x22)
            q.wait_until(lambda: q.dialog_message(handles["notice"], q.EM_GETFIRSTVISIBLELINE) > first_line,
                         "Page Down did not scroll the notice.", seconds=3)
            record["tab_order_and_scroll"] = True
            wincheck.press(dialog, q.VK_ESCAPE)
            q.require(launcher.wait(8) == 0 and not q.health(address), "Esc did not close before server startup.")
            q.require(not (cache / "RailKeeper" / "WebView2").exists(), "The test unexpectedly started WebView2.")
            return record
        finally:
            if launcher.poll() is None:
                launcher.kill()
                launcher.wait(10)


def test_all(package, root, report, modes):
    cache = root / "Profile"
    cache.mkdir()
    os.environ.update(LOCALAPPDATA=str(cache), RAILKEEPER_OPEN_BROWSER="false")

    def cases(prefix, percent, area=None):
        for locale in ("de", "en"):
            name = f"{prefix}-{percent}-{locale}"
            for attempt in range(3 if area else 1):
                try:
                    if area:
                        set_work_area(area)
                    entry = measure(package, cache, root / f"{name}-{attempt}", name, percent, locale, area)
                    break
                except (OSError, RuntimeError, subprocess.TimeoutExpired) as exc:
                    entry = {"case": name, "error": str(exc)}
                    if not area or "work area changed unexpectedly" not in str(exc):
                        break
                    print(f"Retry {name} after the shell restored its natural work area.")
                    time.sleep(0.4)
            report["cases"].append(entry)
            print(json.dumps(entry, ensure_ascii=True))

    natural_area = work_area()
    q.require(wincheck.monitor_state()[0] == 96, "Expected the runner to start at 96 DPI.")
    try:
        cases("reserved-500x235", 100, (0, 0, 500, 235))
    finally:
        set_work_area(natural_area)

    for width, height in DISPLAY_MODES:
        label = f"physical-{width}x{height}"
        if (width, height) not in modes:
            report["unsupported"].append({"case": label, "reason": "The runner did not enumerate this display mode."})
            continue
        physical_mode(modes[(width, height)])
        for percent in SCALES:
            if use_scale(percent, report, label):
                cases(label, percent)

    q.require((1600, 1200) in modes, "Missing the proven physical mode for reserved work-area checks.")
    physical_mode(modes[(1600, 1200)])
    for percent in SCALES:
        if not use_scale(percent, report, "reserved"):
            continue
        # Explorer updates the taskbar and work area asynchronously after a scale change.
        time.sleep(4)
        natural_area = work_area()
        try:
            for width, height in RESERVED_WORK_AREAS:
                bounds = (0, 0, width, height)
                cases(f"reserved-{width}x{height}", percent, bounds)
        finally:
            set_work_area(natural_area)


def main():
    q.require(os.environ.get("GITHUB_ACTIONS") == "true" and os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted",
              "This test changes display settings only on a disposable GitHub-hosted runner.")
    q.require_win32(wincheck.set_dpi_context(wincheck.HANDLE(-4)), "Use physical desktop coordinates")
    package = Path(sys.argv[1]).resolve(strict=True)
    OUTPUT.mkdir(parents=True, exist_ok=True)
    wincheck.OUTPUT = OUTPUT
    original_dpi, original_display, original_work = wincheck.monitor_state()
    original_mode = wincheck.current_mode()
    original_scale = wincheck.read_scale(wincheck.get_display_source())
    report = {"original_monitor_dpi": original_dpi, "original_display": original_display,
              "original_work_area": original_work, "cases": [], "unsupported": []}
    try:
        try:
            with tempfile.TemporaryDirectory(prefix="railkeeper-438-short-works-") as temp:
                test_all(package, Path(temp), report, enumerated_modes(original_mode.bits))
        finally:
            physical_mode(original_mode)
            source = wincheck.get_display_source()
            if wincheck.monitor_state()[0] != original_dpi or wincheck.read_scale(source).current != original_scale.current:
                wincheck.set_scale(source, original_scale.current, original_dpi)
            set_work_area(original_work)
            report["restored_monitor_dpi"], report["restored_display"], report["restored_work_area"] = wincheck.monitor_state()
    finally:
        (OUTPUT / "report.json").write_text(json.dumps(report, indent=2), encoding="utf-8")
    successful = [case for case in report["cases"] if "error" not in case]
    q.require(len(successful) == len(report["cases"]), "One or more test cases could not be observed.")
    q.require(sum(case["mode"] == "reserved-work-area" and case["requested_scale"] in SCALES for case in successful) ==
              len(RESERVED_WORK_AREAS) * len(SCALES) * 2, "The requested work-area matrix was incomplete.")
    outside = [case["case"] for case in successful
               if not case["dialog_within_work_area"] or case["controls_outside_work_area"]]
    q.require(not outside, f"Dialog or controls outside the available work area: {outside}")
    print("Every dialog and all its visible controls fit inside the measured work area.")


if __name__ == "__main__":
    main()
