"""Exercise both setup modes with the executables and web files from the Windows ZIP."""

import argparse
import json
import secrets
import subprocess
from pathlib import Path

from runtime import Runtime


def run(package, root):
    root.mkdir(mode=0o700, parents=True, exist_ok=False)
    checks = []
    for mode, host, configuration in (
        ("loopback", "127.0.0.1", {}),
        ("network", "0.0.0.0", {}),
        ("proxy", "127.0.0.1", {"RAILKEEPER_TRUSTED_PROXY_CIDRS": "127.0.0.1/32"}),
    ):
        folder = root / mode
        data = folder / "Profile" / "RailKeeper" / "data"
        code_file = data / "setup-code.txt"
        code_required = mode != "loopback"
        credentials = {"username": "setup-owner", "password": secrets.token_urlsafe(32)}
        with Runtime(package / "RailKeeper.exe", package, package / "web", data, folder / "first-start",
                     windows_default=True, listen_host=host, configuration=configuration) as server:
            state = server.client.request("GET", "/api/v1/setup/status")
            if state != {"setupRequired": True, "cookieSecure": False, "setupCodeRequired": code_required}:
                raise AssertionError(f"{mode}: unexpected first-run setup status")
            code = server.client.setup_code
            if code_file.is_file() != code_required or bool(code) != code_required:
                raise AssertionError(f"{mode}: unexpected provisioning of the local setup code")
            request = {**credentials, "email": "setup-owner@example.test"}
            if code_required:
                for attempt in (request, {**request, "setupCode": "synthetic-incorrect-code-for-setup-test"}):
                    response = server.client.request("POST", "/api/v1/setup/admin", attempt, 403)
                    if response.get("error") != "invalid_setup_code":
                        raise AssertionError(f"{mode}: missing or invalid authorization was not rejected")
            result = subprocess.run(
                ["node", str(Path(__file__).with_name("windows-setup.mjs"))],
                input=json.dumps({"base": server.client.base, "credentials": request, "mode": mode,
                                  "setupCode": code, "output": str(folder)}),
                text=True, capture_output=True, timeout=120,
            )
            if result.returncode:
                raise AssertionError(f"{mode}: Windows setup browser test failed: {result.stderr[-2200:]}")
            if code_required:
                server.client.request("POST", "/api/v1/setup/admin", {**request, "setupCode": code}, 409)
            elif code_file.exists():
                raise AssertionError("Direct local setup must not create setup-code.txt")
        with Runtime(package / "RailKeeper.exe", package, package / "web", data, folder / "restart",
                     windows_default=True, listen_host=host, configuration=configuration) as server:
            if server.client.request("GET", "/api/v1/setup/status")["setupRequired"]:
                raise AssertionError(f"{mode}: the existing administrator did not survive restart")
            if server.client.login(credentials).get("username") != credentials["username"]:
                raise AssertionError(f"{mode}: first administrator could not log in after restart")
        checks.append(f"windows-zip-{mode}-first-admin-and-existing-login")
        print("PASS " + checks[-1], flush=True)
    (root / "report.json").write_text(json.dumps({"checks": checks}, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--package", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    run(args.package.resolve(), args.output.resolve())
