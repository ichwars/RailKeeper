import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";

import { api, ApiError, type VehicleSet, type VehicleSetAttachment } from "../../shared/api";
import { VehicleSetAttachments } from "./VehicleSetAttachments";

const vehicleSet: VehicleSet = {
  id: "set-1", inventoryNumber: "RK-SET-1", name: "Rheingold", manufacturer: "Roco",
  gauge: "H0", category: "Wagen", gattung: "Reisezugwagen", members: [],
  createdAt: "", updatedAt: "", mainImageMode: "automatic"
};

function setup() {
  const attachments: VehicleSetAttachment[] = [];
  vi.spyOn(api, "vehicleSetAttachments").mockImplementation(async () => [...attachments]);
  const upload = vi.spyOn(api, "uploadVehicleSetAttachment");
  const save = async (id: string, file: File) => {
    const attachment = {
      id: String(attachments.length + 1), vehicleSetId: id, fileName: file.name,
      originalName: file.name, sizeBytes: file.size, createdAt: "", updatedAt: ""
    };
    attachments.push(attachment);
    return attachment;
  };
  return { upload, save };
}

const file = (name: string) => new File(["Test"], name, { type: "text/plain" });
const result = () => within(screen.getByRole("dialog", { name: "Dateien: Fortschritt und Ergebnis" }));

async function begin(user: ReturnType<typeof userEvent.setup>, files: File[]) {
  const { container } = render(<VehicleSetAttachments setId={vehicleSet.id} vehicleSet={vehicleSet} />);
  const button = screen.getByRole("button", { name: "Beilage hochladen" });
  await waitFor(() => expect(button).toBeEnabled());
  const picker = container.querySelector<HTMLInputElement>('input[type="file"]')!;
  await user.upload(picker, files);
  const dialog = within(screen.getByRole("dialog", { name: "Dateien jetzt speichern?" }));
  await user.click(dialog.getByRole("button", { name: "Ausgewählte Dateien speichern" }));
}

it("shows each set file's outcome and resumes without sending an already saved file again", async () => {
  const user = userEvent.setup();
  const { upload, save } = setup();
  upload.mockImplementationOnce(save).mockRejectedValueOnce(new ApiError("Abgelehnt", "rejected", 400))
    .mockImplementation(save);

  await begin(user, [file("eins.txt"), file("zwei.txt"), file("drei.txt")]);
  await waitFor(() => expect(result().getByRole("button", { name: "Offene Dateien fortsetzen" })).toBeEnabled());
  const row = (name: string) => within(result().getByText(name, { exact: true }).closest("li")!);
  expect(row("eins.txt").getByText("Gespeichert")).toBeInTheDocument();
  expect(row("zwei.txt").getByText("Abgelehnt, kann erneut versucht werden")).toBeInTheDocument();
  expect(row("drei.txt").getByText("Noch nicht versucht")).toBeInTheDocument();

  await user.click(result().getByRole("button", { name: "Offene Dateien fortsetzen" }));
  await waitFor(() => expect(result().getAllByText("Gespeichert")).toHaveLength(3));
  expect(upload.mock.calls.map(([id, selected]) => [id, selected.name])).toEqual([
    ["set-1", "eins.txt"], ["set-1", "zwei.txt"], ["set-1", "zwei.txt"], ["set-1", "drei.txt"]
  ]);
});

it("never resends a file whose first write could have succeeded", async () => {
  const user = userEvent.setup();
  const { upload, save } = setup();
  upload.mockRejectedValueOnce(new Error("Verbindung unterbrochen")).mockImplementation(save);

  await begin(user, [file("unklar.txt"), file("offen.txt")]);
  await waitFor(() => expect(result().getByRole("button", { name: "Offene Dateien fortsetzen" })).toBeEnabled());
  expect(result().getByText("Antwort unklar, zuerst Dateiliste prüfen")).toBeInTheDocument();
  await user.click(result().getByRole("button", { name: "Offene Dateien fortsetzen" }));
  await waitFor(() => expect(result().getByText("Gespeichert")).toBeInTheDocument());
  expect(upload.mock.calls.map(([, selected]) => selected.name)).toEqual(["unklar.txt", "offen.txt"]);
});
