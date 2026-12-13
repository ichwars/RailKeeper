"""Smoke-test the registered Windows build on the disposable GitHub runner."""

from pathlib import Path
import json
import os
import subprocess
import sys
import tempfile
import winreg

from test_windows_launcher import (
    attach_console,
    free_console,
    health,
    send_console_interrupt,
    use_isolated_address,
    wait_until,
)

STATE = r"Software\RailKeeper\Installer"
UNINSTALL = r"Software\Microsoft\Windows\CurrentVersion\Uninstall\{EAD5E5D4-2EDE-44C7-BCDF-FC5CBE7A886B}_is1"


def registration(key):
    try:
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, key, access=winreg.KEY_READ | winreg.KEY_WOW64_64KEY) as handle:
            return dict(winreg.EnumValue(handle, index)[:2] for index in range(winreg.QueryInfoKey(handle)[1]))
    except FileNotFoundError:
        return None


def active_registration():
    record = registration(STATE)
    if record is None:
        return None
    return dict(zip(("Slot", "Version", "Mode", "Notice"), record["Active"].split("|"), strict=True))


def install(setup, log, *, extra=(), success=True):
    result = subprocess.run(
        [str(setup), "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/LANG=german", f"/LOG={log}", *extra],
        timeout=120, check=False,
    )
    if (result.returncode == 0) != success:
        raise AssertionError(f"Unexpected Setup exit code {result.returncode}. Log: {log}")


def main():
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
        raise RuntimeError("Run the installer smoke test only on a disposable GitHub-hosted Windows runner.")
    setup = Path(sys.argv[1]).resolve(strict=True)
    local = Path(os.environ["LOCALAPPDATA"])
    program = local / "Programs" / "RailKeeper"
    data = local / "RailKeeper" / "data"
    assert not program.exists() and not data.exists() and registration(STATE) is None
    address = use_isolated_address()
    env = dict(os.environ, RAILKEEPER_OPEN_BROWSER="false")
    env.pop("RAILKEEPER_DATA_DIR", None)
    with tempfile.TemporaryDirectory(prefix="railkeeper-setup-smoke-") as temp:
        log = Path(temp) / "setup.log"
        install(setup, log, extra=("/MODE=browser",))
        initial = active_registration()
        assert initial["Mode"] == "browser"
        assert registration(UNINSTALL)["DisplayName"] == "RailKeeper"
        running = program / "versions" / initial["Slot"] / "RailKeeper.exe"
        with subprocess.Popen([running, "--standalone"], env=env, creationflags=subprocess.CREATE_NEW_CONSOLE) as server:
            try:
                wait_until(lambda: health(address), "Installed RailKeeper did not start.")
                assert (data / "railkeeper.db").is_file()
                assert (data / ".railkeeper-installed-data").is_file()
                install(setup, log, success=False)
                assert active_registration() == initial and health(address)
                assert free_console() and attach_console(server.pid)
                try:
                    send_console_interrupt(server.pid)
                    assert server.wait(timeout=30) == 0
                finally:
                    free_console()
            finally:
                if server.poll() is None:
                    server.kill()
        database = data / "railkeeper.db"
        data_file = data / "setup-smoke.txt"
        data_file.write_text("KEEP", encoding="utf-8")
        foreign_file = program / "setup-smoke.txt"
        foreign_file.write_text("KEEP", encoding="utf-8")
        install(setup, log)
        active = active_registration()
        assert active["Slot"] != initial["Slot"] and active["Mode"] == "browser"
        assert data_file.read_text(encoding="utf-8") == "KEEP"
        # After FreeConsole, subprocess must not inherit the previous console handles.
        installed = program / "versions" / active["Slot"] / "RailKeeper.exe"
        version = subprocess.run(
            [installed, "version"], stdin=subprocess.DEVNULL, capture_output=True, timeout=30, check=True,
        )
        assert json.loads(version.stdout)["version"] == active["Version"]

        uninstaller = registration(UNINSTALL)["UninstallString"].strip('"')
        subprocess.run(
            [uninstaller, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART"],
            stdin=subprocess.DEVNULL, capture_output=True, timeout=120, check=True,
        )
        wait_until(lambda: registration(STATE) is None and registration(UNINSTALL) is None,
                   "The RailKeeper installation is still registered.")
        wait_until(lambda: not (program / "versions").exists(), "Program files remain after uninstall.")
        assert database.is_file() and data_file.read_text(encoding="utf-8") == "KEEP"
        assert foreign_file.read_text(encoding="utf-8") == "KEEP"
        print("Verified Windows Setup, running-app protection, regular shutdown, repair and data-preserving uninstall.")


if __name__ == "__main__":
    main()
