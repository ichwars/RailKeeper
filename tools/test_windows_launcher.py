"""Exercise the relocated, extracted Windows ZIP on the native Windows runner."""

from concurrent.futures import ThreadPoolExecutor
from contextlib import closing, contextmanager
import ctypes as ct
from ctypes import wintypes as win
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import sys
import tempfile
from textwrap import dedent
import threading
import time
import urllib.error
import urllib.request
import winreg


def api(dll, name, result, *args):
    function = getattr(dll, name)
    function.restype = result
    function.argtypes = args
    return function


kernel = ct.WinDLL("kernel32", use_last_error=True)
user = ct.WinDLL("user32", use_last_error=True)
shell = ct.WinDLL("shlwapi", use_last_error=True)
ip_helper = ct.WinDLL("iphlpapi", use_last_error=True)
attach_console = api(kernel, "AttachConsole", win.BOOL, win.DWORD)
free_console = api(kernel, "FreeConsole", win.BOOL)
console_window = api(kernel, "GetConsoleWindow", win.HWND)
console_processes = api(kernel, "GetConsoleProcessList", win.DWORD, ct.POINTER(win.DWORD), win.DWORD)
console_handler_callback = ct.WINFUNCTYPE(win.BOOL, win.DWORD)
set_console_handler = api(kernel, "SetConsoleCtrlHandler", win.BOOL, console_handler_callback, win.BOOL)
send_ctrl_event = api(kernel, "GenerateConsoleCtrlEvent", win.BOOL, win.DWORD, win.DWORD)
open_process = api(kernel, "OpenProcess", win.HANDLE, win.DWORD, win.BOOL, win.DWORD)
process_path = api(kernel, "QueryFullProcessImageNameW", win.BOOL,
                   win.HANDLE, win.DWORD, win.LPWSTR, ct.POINTER(win.DWORD))
wait_for_process = api(kernel, "WaitForSingleObject", win.DWORD, win.HANDLE, win.DWORD)
get_exit_code = api(kernel, "GetExitCodeProcess", win.BOOL, win.HANDLE, ct.POINTER(win.DWORD))
terminate_process = api(kernel, "TerminateProcess", win.BOOL, win.HANDLE, win.UINT)
get_user_ui_language = api(kernel, "GetUserDefaultUILanguage", win.WORD)
close_handle = api(kernel, "CloseHandle", win.BOOL, win.HANDLE)
enum_windows_callback = ct.WINFUNCTYPE(win.BOOL, win.HWND, win.LPARAM)
enum_windows = api(user, "EnumWindows", win.BOOL, enum_windows_callback, win.LPARAM)
window_pid = api(user, "GetWindowThreadProcessId", win.DWORD, win.HWND, ct.POINTER(win.DWORD))
get_window_class = api(user, "GetClassNameW", ct.c_int, win.HWND, win.LPWSTR, ct.c_int)
get_window_text = api(user, "GetWindowTextW", ct.c_int, win.HWND, win.LPWSTR, ct.c_int)
is_visible = api(user, "IsWindowVisible", win.BOOL, win.HWND)
post_message = api(user, "PostMessageW", win.BOOL, win.HWND, win.UINT, win.WPARAM, win.LPARAM)
is_window = api(user, "IsWindow", win.BOOL, win.HWND)
is_minimized = api(user, "IsIconic", win.BOOL, win.HWND)
get_dialog_item = api(user, "GetDlgItem", win.HWND, win.HWND, ct.c_int)
get_next_tab_item = api(user, "GetNextDlgTabItem", win.HWND, win.HWND, win.HWND, win.BOOL)
get_window_style = api(user, "GetWindowLongW", win.LONG, win.HWND, ct.c_int)
get_window_rect = api(user, "GetWindowRect", win.BOOL, win.HWND, ct.POINTER(win.RECT))
get_dpi = api(user, "GetDpiForWindow", win.UINT, win.HWND)
system_parameters = api(user, "SystemParametersInfoW", win.BOOL,
                        win.UINT, win.UINT, win.LPVOID, win.UINT)
tcp_table = api(ip_helper, "GetExtendedTcpTable", win.DWORD, win.LPVOID, ct.POINTER(win.DWORD),
                win.BOOL, win.ULONG, win.UINT, win.ULONG)
assoc_query_string = api(shell, "AssocQueryStringW", win.LONG, win.DWORD, win.DWORD,
                         win.LPCWSTR, win.LPCWSTR, win.LPWSTR, ct.POINTER(win.DWORD))
send_message_timeout = api(user, "SendMessageTimeoutW", win.LPARAM, win.HWND, win.UINT, win.WPARAM,
                           win.LPARAM, win.UINT, win.UINT, ct.POINTER(ct.c_size_t))

PROCESS_TERMINATE = 0x0001
PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
SYNCHRONIZE = 0x00100000
WAIT_OBJECT_0 = 0
WAIT_TIMEOUT = 258
CTRL_C_EVENT = 0
WM_CLOSE = 0x0010
WM_GETTEXT = 0x000D
WM_GETICON = 0x007F
WM_KEYDOWN = 0x0100
WM_COMMAND = 0x0111
STM_GETICON = 0x0171
TDM_CLICK_BUTTON = 0x0400 + 102
EM_SCROLL = 0x00B5
EM_GETFIRSTVISIBLELINE = 0x00CE
SB_PAGEDOWN = 3
GWL_STYLE = -16
ES_READONLY = 0x0800
WS_VSCROLL = 0x00200000
BS_TYPEMASK = 0x000F
CB_SETCURSEL = 0x014E
CBN_SELCHANGE = 1
ASSOCF_IS_PROTOCOL = 0x1000
ASSOCSTR_EXECUTABLE = 2
TCP_TABLE_OWNER_PID_CONNECTIONS = 4
ERROR_INSUFFICIENT_BUFFER = 122
EDGE_FIRST_RUN_POLICY = r"SOFTWARE\Policies\Microsoft\Edge"
VK_ESCAPE = 0x1B
START_DESKTOP = 100
START_BROWSER = 101
CANCEL_START = 2
CLOSE_RAILKEEPER = 100
PRIVACY_TEXT = 102
PRIVACY_LANGUAGE = 104
PRIVACY_HEADING = 106
PRIVACY_ICON = 110
CHOICES = {
    "de": ("Im RailKeeper-Fenster starten", "Im Standardbrowser starten", "Abbrechen"),
    "en": ("Start in the RailKeeper window", "Start in the default browser", "Cancel"),
}
SHORT_CHOICES = {
    "de": ("Eigenes Fenster", "Standardbrowser", "Abbrechen"),
    "en": ("App window", "Default browser", "Cancel"),
}


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def require_win32(ok, operation):
    if not ok:
        raise OSError(f"{operation}: {ct.WinError(ct.get_last_error())}")


def wait_until(predicate, message, seconds=30):
    deadline = time.monotonic() + seconds
    while not predicate():
        require(time.monotonic() < deadline, message)
        time.sleep(0.1)


def find_window(pid, window_class, title=None):
    found = None

    @enum_windows_callback
    def find(hwnd, _):
        nonlocal found
        owner = win.DWORD()
        window_pid(hwnd, ct.byref(owner))
        if owner.value == pid and is_visible(hwnd):
            name = ct.create_unicode_buffer(64)
            title_buffer = ct.create_unicode_buffer(64)
            get_window_class(hwnd, name, len(name))
            get_window_text(hwnd, title_buffer, len(title_buffer))
            if name.value == window_class and (title is None or title == title_buffer.value):
                found = hwnd
        return True

    require_win32(enum_windows(find, 0), f"Find window class {window_class}")
    return found


def find_desktop_window(pid):
    # The launcher sets this title after successful WebView2 navigation.
    return find_window(pid, "RailKeeperDesktopWindow", "RailKeeper")


def health(address):
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    try:
        with opener.open(f"http://{address}/health", timeout=1) as response:
            return response.status == 200
    except (urllib.error.URLError, TimeoutError):
        return False


def dialog_message(hwnd, message, value=0, arg=0):
    result = ct.c_size_t()
    require_win32(send_message_timeout(hwnd, message, value, arg, 2, 1000, ct.byref(result)),
                  f"Send dialog message {message:#x}")
    return result.value


def control_text(hwnd):
    text = ct.create_unicode_buffer(16384)
    dialog_message(hwnd, WM_GETTEXT, len(text), ct.addressof(text))
    return text.value


def dialog_control(dialog, identifier):
    control = get_dialog_item(dialog, identifier)
    require(control and is_visible(control), f"Missing visible dialog control {identifier}")
    return control


def window_rect(hwnd):
    bounds = win.RECT()
    require_win32(get_window_rect(hwnd, ct.byref(bounds)), "Read the dialog control bounds")
    return bounds


def startup_dialog(launcher, address, cache):
    wait_until(lambda: find_window(launcher.pid, "#32770"), "The native startup dialog did not appear.")
    dialog = find_window(launcher.pid, "#32770")
    text = dialog_control(dialog, PRIVACY_TEXT)
    wait_until(lambda: control_text(text).startswith("RailKeeper"),
               "The native dialog did not populate the notice.")
    require(not (cache / "RailKeeper" / "WebView2").exists(),
            "WebView2 created a profile before a startup choice.")
    require(not health(address), "RailKeeper started listening before a startup choice.")
    # Windows can reuse the ID of a parent that exited while its children survived.
    query = dedent(f"""
        $parent = Get-CimInstance Win32_Process -Filter "ProcessId = {launcher.pid}"
        if ($null -eq $parent -or $null -eq $parent.CreationDate) {{ throw 'Launcher creation time unavailable.' }}
        Get-CimInstance Win32_Process -Filter "ParentProcessId = {launcher.pid}" |
            Where-Object {{ $null -eq $_.CreationDate -or $_.CreationDate -ge $parent.CreationDate }} |
            Select-Object -ExpandProperty Name
    """)
    children = subprocess.check_output(
        ["powershell.exe", "-NoProfile", "-NonInteractive", "-Command", query],
        text=True, timeout=20, creationflags=subprocess.CREATE_NO_WINDOW,
    )
    require(not children.strip(), f"Launcher started child processes before a choice: {children}")
    return dialog


def capture_notice(dialog, locale):
    if os.environ.get("GITHUB_ACTIONS") != "true":
        return
    output = Path("output/windows-baseline-launcher").resolve()
    output.mkdir(parents=True, exist_ok=True)
    bounds = window_rect(dialog)
    script = dedent(f"""
    $ErrorActionPreference = "Stop"
    Add-Type -AssemblyName System.Drawing
    Add-Type -TypeDefinition @'
    using System;
    using System.Runtime.InteropServices;
    public static class RailKeeperCapture {{
        [DllImport("user32.dll")]
        public static extern bool PrintWindow(IntPtr window, IntPtr dc, uint flags);
    }}
    '@
    $bitmap = [Drawing.Bitmap]::new({bounds.right - bounds.left}, {bounds.bottom - bounds.top})
    $graphics = [Drawing.Graphics]::FromImage($bitmap)
    try {{
        $dc = $graphics.GetHdc()
        try {{
            if (-not [RailKeeperCapture]::PrintWindow([IntPtr]::new({dialog}), $dc, 2)) {{ exit 1 }}
        }} finally {{ $graphics.ReleaseHdc($dc) }}
        $bitmap.Save($env:RK_TEST_NOTICE_SCREENSHOT, [Drawing.Imaging.ImageFormat]::Png)
    }} finally {{
        $graphics.Dispose()
        $bitmap.Dispose()
    }}
    """)
    result = subprocess.run(
        ["powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script],
        env=dict(os.environ, RK_TEST_NOTICE_SCREENSHOT=str(output / f"native-notice-{locale}.png")),
        creationflags=subprocess.CREATE_NO_WINDOW, timeout=20,
    )
    if result.returncode:
        print(f"Could not capture the {locale} native notice (exit {result.returncode}).")


def assert_visible_disclosures(dialog, package, *, work_area=None, short_layout=False):
    text = dialog_control(dialog, PRIVACY_TEXT)
    locale = "de" if get_user_ui_language() & 0x3FF == 7 else "en"
    expected = package / f"PRIVACY-Windows.{locale}.txt"
    require(control_text(text).replace("\r\n", "\n") == expected.read_text(encoding="utf-8").rstrip("\n"),
            "The startup notice did not match the Windows display language.")
    require(dialog_message(dialog, WM_GETICON, 0) and dialog_message(dialog, WM_GETICON, 1),
            "The startup window did not load the RailKeeper window icons.")
    icon = get_dialog_item(dialog, PRIVACY_ICON)
    require(icon and dialog_message(icon, STM_GETICON), "The application icon is missing from the notice.")
    require(bool(is_visible(icon)) != short_layout, "The inline icon visibility does not match the layout.")
    if not short_layout:
        require(window_rect(icon).right <= window_rect(dialog_control(dialog, PRIVACY_HEADING)).left,
                "The application icon overlaps the notice heading.")
    style = get_window_style(text, GWL_STYLE)
    require(style & (ES_READONLY | WS_VSCROLL) == ES_READONLY | WS_VSCROLL,
            "The notice text must be read-only and vertically scrollable.")
    actions = [dialog_control(dialog, action) for action in (START_DESKTOP, START_BROWSER, CANCEL_START)]
    require(get_next_tab_item(dialog, text, False) == actions[2] and
            get_next_tab_item(dialog, actions[2], False) == actions[1] and
            get_next_tab_item(dialog, actions[1], False) == actions[0],
            "Tab order does not lead from the notice to both startup choices.")
    button_types = {get_window_style(action, GWL_STYLE) & BS_TYPEMASK for action in actions}
    button_bounds = [window_rect(action) for action in actions]
    button_sizes = {(bounds.right - bounds.left, bounds.bottom - bounds.top) for bounds in button_bounds}
    require(len(button_types) == len(button_sizes) == 1,
            "Cancel and both startup choices must use the same button style and size.")
    cancel, browser, window = reversed(button_bounds)
    if work_area and not short_layout:
        require(cancel.left == browser.left == window.left and
                cancel.bottom < browser.top and browser.bottom < window.top,
                "The three narrow-layout actions are not stacked without overlap.")
    else:
        require(cancel.top == browser.top == window.top,
                "The default layout did not keep the three actions in one row.")
    bounds = window_rect(dialog)
    if work_area:
        require(work_area.left <= bounds.left < bounds.right <= work_area.right and
                work_area.top <= bounds.top < bounds.bottom <= work_area.bottom,
                "The compact dialog does not fit in the available work area.")
    heading = get_dialog_item(dialog, PRIVACY_HEADING)
    require(bool(is_visible(heading)) != short_layout, "The heading visibility does not match the layout.")
    if short_layout:
        notice_bounds = window_rect(text)
        require(notice_bounds.bottom - notice_bounds.top >= 80 * get_dpi(dialog) // 96,
                "The short layout leaves too little room to read the notice.")
    for action in actions:
        button = window_rect(action)
        require(bounds.left < button.left < button.right < bounds.right and
                window_rect(text).bottom < button.top < button.bottom < bounds.bottom,
                "A startup action is clipped or overlaps the notice.")
    language = dialog_control(dialog, PRIVACY_LANGUAGE)
    for index, locale in enumerate(("de", "en")):
        require(dialog_message(language, CB_SETCURSEL, index) == index,
                f"The {locale} language choice was unavailable.")
        dialog_message(dialog, WM_COMMAND, PRIVACY_LANGUAGE | (CBN_SELCHANGE << 16), language)
        if not short_layout:
            require(control_text(heading) == ("RailKeeper starten" if locale == "de" else "Start RailKeeper"),
                    f"The {locale} startup heading was not visible.")
        notice = (package / f"PRIVACY-Windows.{locale}.txt").read_text(encoding="utf-8").rstrip("\n")
        require(control_text(text).replace("\r\n", "\n") == notice,
                f"The visible {locale} notice differs from the full offline ZIP text.")
        labels = SHORT_CHOICES if short_layout else CHOICES
        require(tuple(map(control_text, actions)) == labels[locale],
                f"The {locale} notice did not show all startup choices.")
        prefix = "short-" if short_layout else "compact-" if work_area else ""
        capture_notice(dialog, prefix + locale)
        before = dialog_message(text, EM_GETFIRSTVISIBLELINE)
        dialog_message(text, EM_SCROLL, SB_PAGEDOWN)
        require(dialog_message(text, EM_GETFIRSTVISIBLELINE) > before,
                f"The {locale} notice did not scroll to its later paragraphs.")
    print(f"Both complete ZIP notices are visible and scrollable at {get_dpi(dialog)} DPI, with all choices in bounds.")


def default_browser_executable():
    path = ct.create_unicode_buffer(32768)
    size = win.DWORD(len(path))
    result = assoc_query_string(ASSOCF_IS_PROTOCOL, ASSOCSTR_EXECUTABLE, "http", None, path, ct.byref(size))
    require(result == 0 and path.value, f"Could not resolve the runner's default HTTP browser: {result:#x}")
    return Path(path.value)


class TcpOwnerRow(ct.Structure):
    _fields_ = [(name, win.DWORD) for name in
                ("state", "local_address", "local_port", "remote_address", "remote_port", "pid")]


def browser_reached_port(browser, port):
    size = win.DWORD()
    result = tcp_table(None, ct.byref(size), False, socket.AF_INET, TCP_TABLE_OWNER_PID_CONNECTIONS, 0)
    require(result == ERROR_INSUFFICIENT_BUFFER, f"Size the native TCP table: Windows error {result}")
    table = ct.create_string_buffer(size.value)
    result = tcp_table(table, ct.byref(size), False, socket.AF_INET, TCP_TABLE_OWNER_PID_CONNECTIONS, 0)
    if result == ERROR_INSUFFICIENT_BUFFER:
        return False
    require(result == 0, f"Read the native TCP table: Windows error {result}")
    count = win.DWORD.from_buffer(table).value
    rows = (TcpOwnerRow * count).from_buffer(table, ct.sizeof(win.DWORD))
    loopback = int.from_bytes(socket.inet_aton("127.0.0.1"), "little")
    for row in rows:
        if (not 5 <= row.state <= 11 or row.remote_address != loopback or
                socket.ntohs(row.remote_port & 0xFFFF) != port or not row.pid):
            continue
        handle = open_process(PROCESS_QUERY_LIMITED_INFORMATION, False, row.pid)
        if not handle:
            continue
        try:
            path = ct.create_unicode_buffer(32768)
            length = win.DWORD(len(path))
            if process_path(handle, 0, path, ct.byref(length)) and Path(path.value) == browser:
                return True
        finally:
            close_handle(handle)
    return False


@contextmanager
def ready_default_browser(browser, cache):
    if os.environ.get("GITHUB_ACTIONS") != "true" or browser.name.lower() != "msedge.exe":
        yield
        return

    # GitHub-hosted Windows uses a fresh profile. Dismiss its onboarding through
    # the supported runner-only policy while keeping the OS HTTP association.
    policy_name = "HideFirstRunExperience"
    access = winreg.KEY_READ | winreg.KEY_WRITE
    with winreg.CreateKeyEx(winreg.HKEY_CURRENT_USER, EDGE_FIRST_RUN_POLICY, access=access) as key:
        try:
            original = winreg.QueryValueEx(key, policy_name)
        except FileNotFoundError:
            original = None
        winreg.SetValueEx(key, policy_name, 0, winreg.REG_DWORD, 1)

        process = None
        try:
            profile = cache / "Microsoft" / "Edge" / "User Data"
            process = subprocess.Popen([str(browser), f"--user-data-dir={profile}", "--no-first-run",
                                        "--no-default-browser-check", "about:blank"])
            wait_until(lambda: (profile / "Local State").is_file() or process.poll() is not None,
                       "The runner's browser did not initialize its temporary profile.")
            require(process.poll() is None, "The runner's browser did not stay open after onboarding.")
            require(default_browser_executable() == browser, "The runner's HTTP association changed.")
            yield
        finally:
            try:
                if process is not None and process.poll() is None:
                    subprocess.run(["taskkill.exe", "/PID", str(process.pid), "/T", "/F"],
                                   capture_output=True, creationflags=subprocess.CREATE_NO_WINDOW, timeout=20)
                    process.wait(timeout=10)
            finally:
                if original is None:
                    winreg.DeleteValue(key, policy_name)
                else:
                    value, kind = original
                    winreg.SetValueEx(key, policy_name, 0, kind, value)


def assert_privacy_cancellation(package, address, data, cache, receipt, *, action,
                                check_text=False, work_area=None, short_layout=False):
    previous = receipt.read_bytes() if receipt.exists() else None
    with subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=data) as launcher:
        try:
            dialog = startup_dialog(launcher, address, cache)
            if check_text:
                assert_visible_disclosures(dialog, package, work_area=work_area, short_layout=short_layout)
            message, value = {"Cancel": (WM_COMMAND, CANCEL_START),
                              "X": (WM_CLOSE, 0), "Escape": (WM_KEYDOWN, VK_ESCAPE)}[action]
            target = dialog_control(dialog, PRIVACY_TEXT) if action == "Escape" else dialog
            require_win32(post_message(target, message, value, 1 if action == "Escape" else 0),
                          f"Dismiss the startup dialog with {action}")
            require(launcher.wait(timeout=10) == 0, f"{action} did not exit the launcher cleanly.")
            require(not health(address) and not (data / "railkeeper.db").exists(),
                    f"{action} unexpectedly started RailKeeper.")
            require((receipt.read_bytes() if receipt.exists() else None) == previous,
                    f"{action} changed the notice record.")
        finally:
            if launcher.poll() is None:
                launcher.kill()
    print(f"{action} dismissed the native notice without WebView2, server or a new acknowledgement.")


def assert_launcher_lifecycle(package, address, working_dir, *, shutdown, cache=None, choice=None, env=None,
                              configured_browser=None):
    launcher = subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=working_dir, env=env)
    try:
        dialog = startup_dialog(launcher, address, cache) if choice is not None else None
        browser = choice == START_BROWSER
        if configured_browser:
            port = int(address.rsplit(":", 1)[1])
            stop = threading.Event()

            def observe():
                while not stop.is_set():
                    if browser_reached_port(configured_browser, port):
                        return True
                    stop.wait(0.025)
                return False

            with ThreadPoolExecutor(max_workers=1) as pool:
                connection = pool.submit(observe)
                try:
                    require_win32(post_message(dialog, WM_COMMAND, choice, 0), "Select the startup mode")
                    assert_server_lifecycle(package, address, launcher, shutdown=shutdown, browser=browser,
                                            browser_connection=connection)
                    print(f"The registered HTTP browser ({configured_browser.name}) connected to {address}.")
                finally:
                    stop.set()
        else:
            if dialog:
                require_win32(post_message(dialog, WM_COMMAND, choice, 0), "Select the startup mode")
            assert_server_lifecycle(package, address, launcher, shutdown=shutdown, browser=browser)
        if browser:
            require(not (cache / "RailKeeper" / "WebView2").exists(),
                    "The browser fallback created a WebView2 profile.")
    finally:
        if launcher.poll() is None:
            launcher.kill()
        launcher.wait(timeout=10)

    database = working_dir / "railkeeper.db"
    require(not (working_dir / "setup-code.txt").exists(), "Local launcher created a first-run setup code.")
    with closing(sqlite3.connect(f"{database.as_uri()}?mode=rw", uri=True)) as reopened:
        require(reopened.execute("PRAGMA quick_check").fetchone() == ("ok",),
                "SQLite could not be reopened cleanly after shutdown.")


class GuiThreadInfo(ct.Structure):
    _fields_ = [("size", win.DWORD), ("flags", win.DWORD),
                *[(name, win.HWND) for name in ("active", "focus", "capture", "menu_owner", "move_size", "caret")],
                ("caret_rect", win.RECT)]


def assert_close_while_editing(desktop, launcher, address):
    get_gui_thread_info = api(user, "GetGUIThreadInfo", win.BOOL, win.DWORD, ct.POINTER(GuiThreadInfo))
    german = get_user_ui_language() & 0x3FF == 7
    expected_close = "RailKeeper beenden" if german else "Close RailKeeper"
    expected_continue = "Weiterarbeiten" if german else "Keep working"

    enum_child_windows = api(user, "EnumChildWindows", win.BOOL, win.HWND, enum_windows_callback, win.LPARAM)

    def visible_buttons(dialog):
        buttons = {}

        @enum_windows_callback
        def collect(hwnd, _):
            name = ct.create_unicode_buffer(32)
            get_window_class(hwnd, name, len(name))
            if name.value == "Button" and is_visible(hwnd):
                buttons[control_text(hwnd)] = hwnd
            return True

        enum_child_windows(dialog, collect, 0)
        return buttons

    def open_confirmation():
        require_win32(post_message(desktop, WM_CLOSE, 0, 0), "Open the unsaved-changes confirmation")
        find = lambda: find_window(launcher.pid, "#32770", "RailKeeper")
        wait_until(find, "The dirty test document did not open a native confirmation.", seconds=10)
        dialog = find()
        buttons = {}

        def controls_ready():
            nonlocal buttons
            buttons = visible_buttons(dialog)
            return expected_continue in buttons and expected_close in buttons

        try:
            wait_until(controls_ready, "The expected close confirmation buttons did not appear.", seconds=3)
        except RuntimeError as err:
            raise RuntimeError(f"{err} Visible buttons: {list(buttons)!r}") from err
        return dialog, buttons

    dialog, buttons = open_confirmation()
    keep_working = buttons[expected_continue]
    require(dialog_message(dialog, WM_GETICON, 0) and dialog_message(dialog, WM_GETICON, 1),
            "The close confirmation did not load the RailKeeper window icons.")
    thread_id = window_pid(dialog, None)
    info = GuiThreadInfo()
    info.size = ct.sizeof(info)
    require_win32(get_gui_thread_info(thread_id, ct.byref(info)), "Read native close-dialog focus")
    require(info.focus == keep_working, "The initial focus was not on Keep working.")
    print(f"Native unsaved-changes dialog: {'de' if german else 'en'}, {get_dpi(dialog)} DPI, icon and default focus verified.")
    require_win32(post_message(dialog, TDM_CLICK_BUTTON, CANCEL_START, 0), "Keep working in the desktop app")
    wait_until(lambda: not is_window(dialog), "Keep working did not dismiss the confirmation.", seconds=10)
    require(launcher.poll() is None and is_window(desktop) and health(address),
            "Keep working unexpectedly shut down the app.")
    dialog, _ = open_confirmation()
    require_win32(post_message(dialog, TDM_CLICK_BUTTON, CLOSE_RAILKEEPER, 0), "Confirm closing the desktop app")


def assert_server_lifecycle(package, address, launcher, *, shutdown, browser, browser_connection=None):
    wait_until(lambda: health(address), "RailKeeper did not become ready from the relocated launcher.")
    desktop = None
    if browser:
        require(launcher.wait(timeout=10) == 0, "Browser mode did not hand off to standalone RailKeeper.")
    else:
        wait_until(lambda: find_desktop_window(launcher.pid),
                   "RailKeeper did not finish loading its local app in a visible WebView2 window.", seconds=60)
        desktop = find_desktop_window(launcher.pid)
        require(launcher.poll() is None, "The launcher did not stay alive to supervise its server.")
    port = int(address.rsplit(":", 1)[1])
    # Find the process serving this test's isolated endpoint.
    pid = int(subprocess.check_output([
        "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
        f"(Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort {port} -State Listen -ErrorAction Stop).OwningProcess",
    ], text=True, timeout=20, creationflags=subprocess.CREATE_NO_WINDOW).strip())
    process = open_process(SYNCHRONIZE | PROCESS_QUERY_LIMITED_INFORMATION | PROCESS_TERMINATE, False, pid)
    require_win32(process, "Open the RailKeeper process serving the test endpoint")
    verified_process = False
    try:
        path = ct.create_unicode_buffer(32768)
        size = win.DWORD(len(path))
        require_win32(process_path(process, 0, path, ct.byref(size)), "Read the RailKeeper process path")
        require(Path(path.value).samefile(package / "RailKeeper.exe"),
                f"Starter launched an executable outside the extracted ZIP: {path.value}")

        verified_process = True
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with opener.open(f"http://{address}/api/v1/setup/status", timeout=3) as response:
            setup = json.load(response)
        require(setup["setupRequired"] and setup["setupCodeRequired"] is False,
                "The local Windows launcher did not offer setup without a code.")
        if browser:
            if browser_connection is not None:
                try:
                    browser_connection.result(timeout=40)
                except TimeoutError as exc:
                    raise RuntimeError(f"The registered HTTP browser did not connect to {address}.") from exc
            command_line = subprocess.check_output(
                ["powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
                 f'(Get-CimInstance Win32_Process -Filter "ProcessId = {pid}").CommandLine'],
                text=True, timeout=20, creationflags=subprocess.CREATE_NO_WINDOW,
            ).strip()
            require(command_line.endswith(" --standalone"),
                    f"Browser mode used an unexpected invocation: {command_line}")
        require_win32(attach_console(pid), "Attach to the RailKeeper console")
        try:
            window = console_window()
            require(window and is_window(window), "RailKeeper has no console window.")
            if not browser:
                require(is_minimized(window), "The starter opened a console that was not minimized.")
                print("The relocated starter launched RailKeeper with a minimized console window.")

            if shutdown == "pipe":
                # Only terminate the test's launcher. Windows closes its private
                # shutdown pipe, which must make the server exit on its own.
                launcher.terminate()
                launcher.wait(timeout=10)
            elif shutdown == "window X":
                require_win32(post_message(desktop, WM_CLOSE, 0, 0), "Close the RailKeeper desktop window")
            elif shutdown == "close with edits":
                assert_close_while_editing(desktop, launcher, address)
            else:
                send_console_interrupt(pid)

            require(wait_for_process(process, 15000) == WAIT_OBJECT_0, "RailKeeper did not exit after shutdown.")
            exit_code = win.DWORD()
            require_win32(get_exit_code(process, ct.byref(exit_code)), "Read the RailKeeper exit code")
            require(exit_code.value == 0, f"Unexpected shutdown exit code: {exit_code.value:#x}")
        finally:
            require_win32(free_console(), "Detach the probe from the RailKeeper console")

        wait_until(lambda: not is_window(window), "The console window remained after RailKeeper exited.", seconds=10)
        if desktop:
            wait_until(lambda: not is_window(desktop), "The desktop window remained after RailKeeper exited.", seconds=10)
        wait_until(lambda: not health(address), "RailKeeper's listener remained after shutdown.", seconds=5)
        if browser:
            print("The native browser choice launched the relocated standalone server without WebView2.")
        elif shutdown == "pipe":
            print("Closing the launcher's pipe stopped RailKeeper cleanly and closed its console.")
        else:
            require(launcher.wait(timeout=10) == 0, "The launcher did not report a clean exit.")
            print(f"{shutdown} stopped RailKeeper cleanly and closed the WebView2 window and console.")
    finally:
        if verified_process and wait_for_process(process, 0) == WAIT_TIMEOUT:
            terminate_process(process, 1)
            wait_for_process(process, 5000)
        close_handle(process)


@console_handler_callback
def swallow_probe_interrupt(event):
    return event == CTRL_C_EVENT


def send_console_interrupt(pid):
    attached = (win.DWORD * 8)()
    count = console_processes(attached, len(attached))
    require(count == 2 and set(attached[:count]) == {pid, os.getpid()},
            "Refusing to send Ctrl+C to a console shared with other processes.")
    # A handler lasts until FreeConsole. The null-handler flag would be inherited by later launches.
    require_win32(set_console_handler(swallow_probe_interrupt, True), "Keep the console probe alive during Ctrl+C")
    require_win32(send_ctrl_event(CTRL_C_EVENT, 0), "Send Ctrl+C to the RailKeeper console")


def assert_batch_failure_returns_to_prompt(package, working_dir):
    env = dict(os.environ, RAILKEEPER_ADDR="127.0.0.1:not-a-port")
    commands = (
        f'call "{package / "start-railkeeper.bat"}"\n'
        "echo RAILKEEPER_TEST_EXIT=!errorlevel!\n"
        "echo RAILKEEPER_TEST_CWD=!cd!\n"
        "exit /b 0\n"
    )
    result = subprocess.run(
        [os.environ["COMSPEC"], "/d", "/q", "/v:on"], input=commands, text=True,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, errors="replace",
        creationflags=subprocess.CREATE_NEW_CONSOLE, cwd=working_dir, env=env, timeout=20, check=True,
    )
    # With redirected input, cmd writes its prompt and the echo result on the same line.
    lines = [line.rpartition(">")[2] for line in result.stdout.splitlines()]
    require("server listen failed" in result.stdout and "RAILKEEPER_TEST_EXIT=1" in lines,
            f"The batch launcher did not propagate the application startup failure:\n{result.stdout}")
    marker = "RAILKEEPER_TEST_CWD="
    cwd = next((Path(line.removeprefix(marker)) for line in lines if line.startswith(marker)), None)
    # cmd may display the short Windows path even when the caller used a long path.
    require(cwd is not None and cwd.samefile(working_dir),
            f"The caller's Command Prompt did not retain its working directory:\n{result.stdout}")
    print("The batch launcher returned exit code 1 and restored the calling Command Prompt's directory.")


def assert_compact_privacy_dialog(package, data, cache, receipt):
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
        return
    original = win.RECT()
    require_win32(system_parameters(0x0030, 0, ct.byref(original), 0), "Read the runner work area")
    try:
        for height in (390, 235):
            small = win.RECT(original.left, original.top, min(original.left + 500, original.right),
                             min(original.top + height, original.bottom))
            require_win32(system_parameters(0x002f, 0, ct.byref(small), 0), "Set a smaller runner work area")
            actual = win.RECT()
            require_win32(system_parameters(0x0030, 0, ct.byref(actual), 0), "Read the smaller runner work area")
            require(bytes(actual) == bytes(small), "Windows did not apply the requested work area.")
            assert_privacy_cancellation(package, use_isolated_address(), data, cache, receipt,
                                        action="Escape", check_text=True, work_area=actual, short_layout=height == 235)
            print(f"Both notices fit the 500 × {height} runner work area.")
    finally:
        require_win32(system_parameters(0x002f, 0, ct.byref(original), 0), "Restore the runner work area")


def use_isolated_address():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        address = f"127.0.0.1:{listener.getsockname()[1]}"
    os.environ["RAILKEEPER_ADDR"] = address
    return address


def main():
    package = Path(sys.argv[1]).resolve(strict=True)
    require_win32(free_console(), "Detach from the test runner console")
    with tempfile.TemporaryDirectory(prefix="railkeeper-launcher-data-") as root:
        root = Path(root)
        cache = root / "Windows profile"
        receipt = cache / "RailKeeper" / "webview2-privacy-notice"
        receipt.parent.mkdir(parents=True)
        os.environ.update(LOCALAPPDATA=str(cache), RAILKEEPER_OPEN_BROWSER="false")
        data = root / "Shared collection"
        data.mkdir()
        os.environ["RAILKEEPER_DATA_DIR"] = str(data)
        address = use_isolated_address()
        assert_privacy_cancellation(package, address, data, cache, receipt, action="Cancel", check_text=True)
        assert_compact_privacy_dialog(package, data, cache, receipt)
        address = use_isolated_address()
        receipt.write_bytes(b"1\n")
        assert_privacy_cancellation(package, address, data, cache, receipt, action="X")
        receipt.write_bytes(b"invalid")
        assert_privacy_cancellation(package, address, data, cache, receipt, action="Escape")
        receipt.unlink()
        browser = default_browser_executable()
        with ready_default_browser(browser, cache):
            os.environ["RAILKEEPER_OPEN_BROWSER"] = "true"
            try:
                assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="Ctrl+C",
                                          cache=cache, choice=START_BROWSER, configured_browser=browser)
            finally:
                os.environ["RAILKEEPER_OPEN_BROWSER"] = "false"
        require(not receipt.exists(), "Browser mode recorded an acknowledgement for WebView2.")
        address = use_isolated_address()
        no_runtime = dict(os.environ, WEBVIEW2_BROWSER_EXECUTABLE_FOLDER=str(root / "Missing runtime"))
        assert_launcher_lifecycle(package, address, data, shutdown="Ctrl+C", cache=cache,
                                  choice=START_BROWSER, env=no_runtime)
        require(not receipt.exists(), "Browser mode with a runtime override recorded an acknowledgement.")
        assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="window X",
                                  cache=cache, choice=START_DESKTOP)
        require(receipt.read_bytes() == b"2\n", "The desktop choice did not record the current notice version.")
        assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="window X")
        print("Desktop mode reused the browser's data and skipped the acknowledged notice on restart.")
        static = root / "Synthetic workspace"
        static.mkdir()
        (static / "index.html").write_text(
            "<!doctype html><meta charset=utf-8><title>Launcher test</title>"
            "<main data-railkeeper-editing>Synthetic unsaved form</main>", encoding="utf-8",
        )
        # The launcher still serves the packaged executable and uses its normal WebView2 edit guard.
        address = use_isolated_address()
        env = dict(os.environ, RAILKEEPER_STATIC_DIR=str(static))
        assert_launcher_lifecycle(package, address, data, shutdown="close with edits", env=env)
        for shutdown in ("Ctrl+C", "pipe"):
            data = Path(root) / shutdown
            data.mkdir()
            os.environ["RAILKEEPER_DATA_DIR"] = str(data)
            assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown=shutdown)
        assert_batch_failure_returns_to_prompt(package, Path(root))


if __name__ == "__main__":
    main()
