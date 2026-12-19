import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { api, ApiError } from "../../shared/api";
import { setLanguage } from "../../shared/i18n";
import { SetupView } from "./SetupView";

describe("first administrator authorization", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    setLanguage("de");
  });

  const status = { setupRequired: true, cookieSecure: false };

  function fillSetup(password = "a secure password") {
    fireEvent.change(screen.getByLabelText("Benutzername"), { target: { value: "owner" } });
    fireEvent.change(screen.getByLabelText("E-Mail-Adresse"), { target: { value: "owner@example.test" } });
    fireEvent.change(screen.getByLabelText("Passwort", { exact: true }), { target: { value: password } });
    fireEvent.change(screen.getByLabelText("Passwort wiederholen"), { target: { value: password } });
  }

  it("masks a pasted setup code and retains it when setup is rejected", async () => {
    const user = userEvent.setup();
    const submit = vi.spyOn(api, "createAdmin").mockRejectedValue(new Error("Invalid setup code"));
    const complete = vi.fn();
    const { container } = render(<SetupView status={status} onComplete={complete} />);
    const code = screen.getByLabelText("Einrichtungscode");
    expect(code).toHaveAttribute("type", "password");
    await user.click(code);
    await user.paste(" local-one-use-code ");
    fillSetup();
    fireEvent.submit(container.querySelector("form")!);
    expect(await screen.findByText("Invalid setup code")).toBeInTheDocument();
    expect(submit).toHaveBeenCalledExactlyOnceWith({
      username: "owner", email: "owner@example.test", password: "a secure password", setupCode: "local-one-use-code"
    });
    expect(code).toHaveValue(" local-one-use-code ");
    expect(complete).not.toHaveBeenCalled();
  });

  it("finishes setup only after the authorized request succeeds", async () => {
    vi.spyOn(api, "createAdmin").mockResolvedValue({ status: "created" });
    const complete = vi.fn();
    const { container } = render(<SetupView status={{ ...status, setupCodeRequired: true }} onComplete={complete} />);
    fireEvent.change(screen.getByLabelText("Einrichtungscode"), { target: { value: "local-one-use-code" } });
    fillSetup();
    fireEvent.submit(container.querySelector("form")!);
    await waitFor(() => expect(complete).toHaveBeenCalledExactlyOnceWith("owner"));
  });

  it("requires twelve Unicode code points during setup", async () => {
    const submit = vi.spyOn(api, "createAdmin").mockResolvedValue({ status: "created" });
    const shortPassword = "😀".repeat(11);
    render(<SetupView status={{ ...status, setupCodeRequired: false }} onComplete={vi.fn()} />);
    const user = userEvent.setup();
    const button = screen.getByRole("button", { name: "Admin erstellen" });
    fillSetup(shortPassword);
    await user.click(button);
    expect(screen.getByText(/mindestens 12 Zeichen/)).toBeInTheDocument();
    expect(submit).not.toHaveBeenCalled();

    const password = shortPassword + "é";
    fillSetup(password);
    await user.click(button);
    expect(submit).toHaveBeenCalledExactlyOnceWith({ username: "owner", email: "owner@example.test", password });
  });

  it("explains a cookie setting that would prevent this HTTP session", async () => {
    render(<SetupView status={{ ...status, cookieSecure: true }} onComplete={vi.fn()} />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Cookie-Einstellung passt nicht");
  });

  it("explains a rejected code in the selected language", async () => {
    vi.spyOn(api, "createAdmin").mockRejectedValue(new ApiError("Forbidden", "invalid_setup_code", 403));
    const { container } = render(<SetupView status={status} onComplete={vi.fn()} />);
    fillSetup();
    fireEvent.submit(container.querySelector("form")!);
    expect(await screen.findByText(/Der Einrichtungscode fehlt/)).toBeInTheDocument();
  });

  it("hides and omits the setup code when the server allows direct local setup", async () => {
    const submit = vi.spyOn(api, "createAdmin").mockResolvedValue({ status: "created" });
    const complete = vi.fn();
    const { container } = render(<SetupView status={{ ...status, setupCodeRequired: false }} onComplete={complete} />);
    expect(screen.queryByLabelText("Einrichtungscode")).not.toBeInTheDocument();
    expect(screen.queryByText(/setup-code\.txt/)).not.toBeInTheDocument();
    fillSetup();
    fireEvent.submit(container.querySelector("form")!);
    await waitFor(() => expect(complete).toHaveBeenCalledExactlyOnceWith("owner"));
    expect(submit).toHaveBeenCalledExactlyOnceWith({
      username: "owner", email: "owner@example.test", password: "a secure password"
    });
  });
});
