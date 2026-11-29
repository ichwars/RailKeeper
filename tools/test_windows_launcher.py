"""Exercise the relocated, extracted Windows ZIP on the native Windows runner."""

from contextlib import closing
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
import time
import urllib.error
import urllib.request


def api(dll, name, result, *args):
    function = getattr(dll, name)
    function.restype = result
    function.argtypes = args
    return function


kernel = ct.WinDLL("kernel32", use_last_error=True)
user = ct.WinDLL("user32", use_last_error=True)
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
close_handle = api(kernel, "CloseHandle", win.BOOL, win.HANDLE)
enum_windows_callback = ct.WINFUNCTYPE(win.BOOL, win.HWND, win.LPARAM)
enum_windows = api(user, "EnumWindows", win.BOOL, enum_windows_callback, win.LPARAM)
enum_child_windows = api(user, "EnumChildWindows", win.BOOL, win.HWND, enum_windows_callback, win.LPARAM)
window_pid = api(user, "GetWindowThreadProcessId", win.DWORD, win.HWND, ct.POINTER(win.DWORD))
get_window_class = api(user, "GetClassNameW", ct.c_int, win.HWND, win.LPWSTR, ct.c_int)
get_window_text = api(user, "GetWindowTextW", ct.c_int, win.HWND, win.LPWSTR, ct.c_int)
is_visible = api(user, "IsWindowVisible", win.BOOL, win.HWND)
post_message = api(user, "PostMessageW", win.BOOL, win.HWND, win.UINT, win.WPARAM, win.LPARAM)
is_window = api(user, "IsWindow", win.BOOL, win.HWND)
is_minimized = api(user, "IsIconic", win.BOOL, win.HWND)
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
WM_KEYDOWN = 0x0100
VK_ESCAPE = 0x1B
TDM_CLICK_BUTTON = 0x0400 + 102
START_DESKTOP = 100
START_BROWSER = 101
CANCEL_START = 2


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


def dialog_texts(dialog):
    texts = set()

    @enum_windows_callback
    def read_control(hwnd, _):
        text = ct.create_unicode_buffer(4096)
        length = ct.c_size_t()
        if send_message_timeout(hwnd, WM_GETTEXT, len(text), ct.addressof(text), 2, 500, ct.byref(length)):
            if length.value:
                texts.add(text.value)
        return True

    enum_child_windows(dialog, read_control, 0)
    return texts


def startup_dialog(launcher, address, cache):
    wait_until(lambda: find_window(launcher.pid, "#32770"), "The native startup dialog did not appear.")
    dialog = find_window(launcher.pid, "#32770")
    choices = (
        {"Im RailKeeper-Fenster starten", "Im Standardbrowser starten", "Abbrechen"},
        {"Start in the RailKeeper window", "Start in the default browser", "Cancel"},
    )
    deadline = time.monotonic() + 5
    while True:
        texts = dialog_texts(dialog)
        if any(labels <= texts for labels in choices):
            break
        require(time.monotonic() < deadline, f"Privacy notice choices missing: {ascii(sorted(texts))}")
        time.sleep(0.1)
    require(not (cache / "RailKeeper" / "WebView2").exists(),
            "WebView2 created a profile before a startup choice.")
    require(not health(address), "RailKeeper started listening before a startup choice.")
    children = subprocess.check_output(
        ["powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
         f'Get-CimInstance Win32_Process -Filter "ParentProcessId = {launcher.pid}" | Select-Object -ExpandProperty Name'],
        text=True, timeout=20, creationflags=subprocess.CREATE_NO_WINDOW,
    )
    require(not children.strip(), f"Launcher started child processes before a choice: {children}")
    return dialog


def assert_privacy_cancellation(package, address, data, cache, receipt, *, action):
    previous = receipt.read_bytes() if receipt.exists() else None
    with subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=data) as launcher:
        try:
            dialog = startup_dialog(launcher, address, cache)
            message, value = {"Cancel": (TDM_CLICK_BUTTON, CANCEL_START),
                              "X": (WM_CLOSE, 0), "Escape": (WM_KEYDOWN, VK_ESCAPE)}[action]
            require_win32(post_message(dialog, message, value, 1 if action == "Escape" else 0),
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


def assert_launcher_lifecycle(package, address, working_dir, *, shutdown, cache=None, choice=None, env=None):
    launcher = subprocess.Popen([str(package / "Start RailKeeper.exe")], cwd=working_dir, env=env)
    try:
        if choice is not None:
            dialog = startup_dialog(launcher, address, cache)
            require_win32(post_message(dialog, TDM_CLICK_BUTTON, choice, 0), "Select the startup mode")
        browser = choice == START_BROWSER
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


def assert_server_lifecycle(package, address, launcher, *, shutdown, browser):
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


def assert_packaged_disclosures(package):
    # Windows draws the task dialog's body without exposing it through WM_GETTEXT.
    # Check that the real packaged starter contains both versions of the notice.
    executable = (package / "Start RailKeeper.exe").read_bytes()
    for disclosure in (
        "Microsoft erhält erforderliche Diagnosedaten",
        "Bei Abstürzen können Absturzdaten an Microsoft gehen.",
        "Microsoft Defender SmartScreen prüft Webinhalte",
        "Microsoft receives required diagnostic data",
        "Crashes may send crash data to Microsoft.",
        "Microsoft Defender SmartScreen checks web content",
    ):
        require(disclosure.encode() in executable, f"Missing disclosure in the packaged starter: {ascii(disclosure)}")
    print("The packaged launcher contains the German and English Microsoft disclosures.")


def use_isolated_address():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        address = f"127.0.0.1:{listener.getsockname()[1]}"
    os.environ["RAILKEEPER_ADDR"] = address
    return address


def main():
    package = Path(sys.argv[1]).resolve(strict=True)
    assert_packaged_disclosures(package)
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
        assert_privacy_cancellation(package, address, data, cache, receipt, action="Cancel")
        receipt.write_bytes(b"0\n")
        assert_privacy_cancellation(package, address, data, cache, receipt, action="X")
        receipt.write_bytes(b"invalid")
        assert_privacy_cancellation(package, address, data, cache, receipt, action="Escape")
        receipt.unlink()
        assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="Ctrl+C",
                                  cache=cache, choice=START_BROWSER)
        require(not receipt.exists(), "Browser mode recorded an acknowledgement for WebView2.")
        address = use_isolated_address()
        no_runtime = dict(os.environ, WEBVIEW2_BROWSER_EXECUTABLE_FOLDER=str(root / "Missing runtime"))
        assert_launcher_lifecycle(package, address, data, shutdown="Ctrl+C", cache=cache,
                                  choice=START_BROWSER, env=no_runtime)
        require(not receipt.exists(), "Browser mode with a runtime override recorded an acknowledgement.")
        assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="window X",
                                  cache=cache, choice=START_DESKTOP)
        require(receipt.read_bytes() == b"1\n", "The desktop choice did not record the current notice version.")
        assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown="window X")
        print("Desktop mode reused the browser's data and skipped the acknowledged notice on restart.")
        for shutdown in ("Ctrl+C", "pipe"):
            data = Path(root) / shutdown
            data.mkdir()
            os.environ["RAILKEEPER_DATA_DIR"] = str(data)
            assert_launcher_lifecycle(package, use_isolated_address(), data, shutdown=shutdown)
        assert_batch_failure_returns_to_prompt(package, Path(root))


if __name__ == "__main__":
    main()
