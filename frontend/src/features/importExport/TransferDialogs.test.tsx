import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { api, ApiError } from "../../shared/api";
import type {
  DataTransferArtifact,
  DataTransferIssue,
  DataTransferJob,
  DataTransferPreview,
  DataTransferProfile,
  DataTransferSummary,
  DataTransferVehicleSetPreview
} from "./dataTransferModel";
import { ImportExportView } from "./ImportExportView";
import { TransferImportDialog } from "./TransferImportDialog";
import { TransferReviewTable } from "./TransferReviewTable";

const importProfile = profileFixture({
  id: "profile-import",
  name: "Fahrzeugimport",
  direction: "import",
  format: "csv",
  areas: ["vehicles"]
});

const jsonImportProfile = profileFixture({
  id: "profile-import-json",
  name: "RailKeeper-Import",
  direction: "import",
  format: "railkeeper-json",
  areas: ["vehicles"]
});

const exhibitionProfile = profileFixture({
  id: "profile-exhibition",
  name: "Messeliste Köln",
  areas: ["exhibitionLists"],
  options: { includeImages: false }
});

const exportProfile = profileFixture({
  id: "profile-export",
  name: "Werkstattbestand",
  areas: ["vehicles", "accessories"],
  options: { includeImages: true, notes: "Quartalsarchiv" }
});

const draftImportJob = jobFixture({
  id: "job-import",
  profileId: importProfile.id,
  profileName: importProfile.name,
  direction: "import",
  format: "csv",
  areas: ["vehicles"]
});

const importIssue: DataTransferIssue = {
  id: "issue-1",
  jobId: draftImportJob.id,
  area: "vehicles",
  recordKey: "RK-1001",
  rowNumber: 2,
  field: "inventoryNumber",
  severity: "error",
  code: "duplicate_inventory_number",
  message: "Inventarnummer ist bereits vorhanden.",
  proposedResolution: "replace_or_copy",
  selectedResolution: "",
  createdAt: "2026-08-20T08:00:00Z",
  updatedAt: "2026-08-20T08:00:00Z"
};

const previewFixture: DataTransferPreview = {
  job: jobFixture({
    ...draftImportJob,
    state: "review_required",
    stage: "review",
    sourceName: "fahrzeuge.csv",
    sourceSha256: "sha-preview",
    revision: 2,
    totalRecords: 1,
    errorRecords: 1
  }),
  records: [{
    area: "vehicles",
    recordKey: "RK-1001",
    rowNumber: 2,
    classification: "error",
    proposedAction: "replace",
    targetId: "vehicle-1",
    data: { inventoryNumber: "RK-1001", manufacturer: "Märklin", name: "BR 103" }
  }],
  issues: [importIssue],
  totalRecords: 1,
  readyRecords: 0,
  warningRecords: 0,
  errorRecords: 1,
  csvMapping: [
    { index: 0, sourceHeader: "Inventarnummer", normalizedHeader: "inventarnummer",
      targetField: "inventoryNumber", origin: "alias" }
  ],
  vehicleFields: [
    { key: "inventoryNumber", labelDE: "Inventarnummer", labelEN: "Inventory number", kind: "string" },
    { key: "manufacturer", labelDE: "Hersteller", labelEN: "Manufacturer", kind: "string" },
    { key: "name", labelDE: "Bezeichnung", labelEN: "Name", kind: "string" }
  ]
};

const summaryFixture: DataTransferSummary = {
  openJobs: 0,
  selectedRecords: 0,
  lastExportAt: "",
  artifactCount: 0,
  artifactBytes: 0,
  openFolderAvailable: false,
  artifactDirectory: "C:\\RailKeeper\\Exporte"
};

describe("data transfer operational dialogs", () => {
  beforeEach(() => {
    vi.spyOn(api, "dataTransferSummary").mockResolvedValue(summaryFixture);
    vi.spyOn(api, "dataTransferProfiles").mockResolvedValue([
      importProfile, jsonImportProfile, exhibitionProfile, exportProfile
    ]);
    vi.spyOn(api, "dataTransferJobs").mockResolvedValue([]);
    vi.spyOn(api, "createDataTransferProfile").mockImplementation(async (input) => profileFixture(input));
    vi.spyOn(api, "updateDataTransferProfile").mockImplementation(async (id, input) => profileFixture({ id, ...input }));
    vi.spyOn(api, "createDataTransferImportJob").mockResolvedValue(draftImportJob);
    vi.spyOn(api, "uploadDataTransferImport").mockResolvedValue(previewFixture);
    vi.spyOn(api, "resolveDataTransferIssue").mockResolvedValue(jobFixture({
      ...previewFixture.job,
      state: "ready",
      revision: 3,
      readyRecords: 1,
      errorRecords: 0
    }));
    vi.spyOn(api, "confirmDataTransferImport").mockResolvedValue(jobFixture({
      ...previewFixture.job,
      state: "completed",
      stage: "completed",
      readyRecords: 1,
      errorRecords: 0
    }));
    vi.spyOn(api, "createDataTransferExportJob").mockImplementation(async ({ profileId }) => {
      const profile = [exhibitionProfile, exportProfile].find((item) => item.id === profileId) || exportProfile;
      return jobFixture({
        id: "job-export",
        profileId: profile.id,
        profileName: profile.name,
        direction: "export",
        format: profile.format,
        areas: profile.areas,
        options: profile.options
      });
    });
    vi.spyOn(api, "executeDataTransferExportJob").mockResolvedValue({
      job: jobFixture({
        id: "job-export",
        profileId: exportProfile.id,
        profileName: exportProfile.name,
        direction: "export",
        format: exportProfile.format,
        areas: exportProfile.areas,
        options: exportProfile.options,
        state: "completed",
        stage: "completed",
        sourceName: "railkeeper-transfer.json",
        totalRecords: 37,
        readyRecords: 37
      }),
      artifact: artifactFixture(),
      openFolderAvailable: false
    });
    vi.spyOn(api, "deleteDataTransferArtifact").mockResolvedValue(undefined);
  });

  it("uses application-owned selection controls in every transfer dialog", async () => {
    const user = userEvent.setup();
    const { container } = render(<ImportExportView roles={["Admin"]} />);

    await user.click(await screen.findByRole("button", { name: "Profil anlegen" }));
    expect(container.ownerDocument.querySelector("select")).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Dialog schließen" }));

    await user.click(screen.getByRole("button", { name: "Neuer Import" }));
    expect(container.ownerDocument.querySelector("select")).not.toBeInTheDocument();
    await user.click(screen.getAllByRole("button", { name: "Schließen" }).at(-1)!);

    await user.click(screen.getByRole("button", { name: "Neuer Export" }));
    expect(container.ownerDocument.querySelector("select")).not.toBeInTheDocument();
  });

  it("disables CSV for exhibition lists and explains why", async () => {
    render(<ImportExportView roles={["Admin"]} />);

    fireEvent.click(await screen.findByRole("button", { name: "Profil anlegen" }));
    const dialog = screen.getByRole("dialog", { name: "Transferprofil anlegen" });
    fireEvent.click(within(dialog).getByRole("checkbox", { name: "Fahrzeuge" }));
    fireEvent.click(within(dialog).getByRole("checkbox", { name: "Ausstellungslisten" }));

    expect(within(dialog).getByRole("radio", { name: "CSV" })).toBeDisabled();
    expect(within(dialog).getByText("Ausstellungslisten sind nur als JSON verfügbar.")).toBeInTheDocument();
  });

  it("does not expose unimplemented raw JSON options in profile management", async () => {
    render(<ImportExportView roles={["Admin"]} />);

    fireEvent.click(await screen.findByRole("button", { name: "Profil anlegen" }));
    const dialog = screen.getByRole("dialog", { name: "Transferprofil anlegen" });

    expect(within(dialog).queryByText("Optionen (JSON)")).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("textbox", { name: "Optionen (JSON)" })).not.toBeInTheDocument();
  });

  it("shows source columns and revalidates a manual CSV mapping before review", async () => {
    const user = userEvent.setup();
    const unmapped = {
      ...previewFixture,
      csvMapping: [{ index: 0, sourceHeader: "Eigene Nummer", normalizedHeader: "eigenenummer",
        targetField: "", origin: "unmapped" as const }]
    };
    const mapped = {
      ...unmapped,
      csvMapping: [{ ...unmapped.csvMapping[0], targetField: "inventoryNumber", origin: "manual" as const }]
    };
    vi.mocked(api.uploadDataTransferImport).mockResolvedValueOnce(unmapped).mockResolvedValueOnce(mapped);
    render(<ImportExportView roles={["Editor"]} />);

    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), importProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["a;b"], "fahrzeuge.csv", {
      type: "text/csv"
    }));

    expect(await within(dialog).findByRole("heading", { name: "Erkannte CSV-Zuordnung" })).toBeInTheDocument();
    expect(within(dialog).getByText("Eigene Nummer")).toBeInTheDocument();
    expect(within(dialog).queryByRole("heading", { name: "Vorschau" })).not.toBeInTheDocument();
    expect(within(dialog).getByText("fahrzeuge.csv")).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Zuordnung prüfen" })).toBeDisabled();
    await selectAppOption(user, within(dialog).getByLabelText("Zielfeld für Eigene Nummer"), "Inventarnummer");
    await user.click(within(dialog).getByRole("checkbox", { name: "Zuordnung im Profil speichern" }));
    await user.click(within(dialog).getByRole("button", { name: "Zuordnung prüfen" }));
    expect(await within(dialog).findByRole("heading", { name: "Vorschau" })).toBeInTheDocument();
    expect(api.uploadDataTransferImport).toHaveBeenLastCalledWith("job-import", expect.any(File), {
      columns: [expect.objectContaining({ sourceHeader: "Eigene Nummer", targetField: "inventoryNumber",
        origin: "manual" })],
      saveToProfile: true
    });
  });

  it("sends RailKeeper JSON previews directly to review", async () => {
    const user = userEvent.setup();
    const jsonJob = jobFixture({ ...draftImportJob, profileId: jsonImportProfile.id,
      profileName: jsonImportProfile.name, format: "railkeeper-json" });
    vi.mocked(api.createDataTransferImportJob).mockResolvedValueOnce(jsonJob);
    vi.mocked(api.uploadDataTransferImport).mockResolvedValueOnce({
      ...previewFixture,
      job: { ...previewFixture.job, profileId: jsonImportProfile.id, profileName: jsonImportProfile.name,
        format: "railkeeper-json" }
    });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), jsonImportProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["{}"], "backup.json"));
    expect(await within(dialog).findByRole("heading", { name: "Vorschau" })).toBeInTheDocument();
    expect(within(dialog).queryByRole("heading", { name: /Zuordnung/ })).not.toBeInTheDocument();
  });

  it("hydrates a persisted preview when job details finish loading after the dialog opens", async () => {
    const persistedJob = jobFixture({
      ...previewFixture.job,
      state: "ready",
      readyRecords: 1,
      errorRecords: 0,
      preview: { records: previewFixture.records }
    });
    let resolveDetails: ((details: { job: DataTransferJob; issues: DataTransferIssue[]; artifacts: DataTransferArtifact[] }) => void)
      | undefined;
    vi.mocked(api.dataTransferJobs).mockResolvedValue([persistedJob]);
    vi.spyOn(api, "dataTransferJob").mockImplementation(() => new Promise((resolve) => {
      resolveDetails = resolve;
    }));

    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Import bestätigen" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    expect(within(dialog).queryByRole("heading", { name: "Vorschau" })).not.toBeInTheDocument();

    resolveDetails?.({ job: persistedJob, issues: [], artifacts: [] });

    expect(await within(dialog).findByRole("heading", { name: "Erkannte CSV-Zuordnung" })).toBeInTheDocument();
    fireEvent.click(within(dialog).getByRole("button", { name: "Weiter zur Prüfung" }));
    expect(await within(dialog).findByRole("heading", { name: "Vorschau" })).toBeInTheDocument();
    expect(within(dialog).getByText("RK-1001")).toBeInTheDocument();
  });

  it("blocks unresolved errors and only confirms after an explicit resolution", async () => {
    const user = userEvent.setup();
    render(<ImportExportView roles={["Editor"]} />);

    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), importProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["a;b"], "fahrzeuge.csv", {
      type: "text/csv"
    }));
    await user.click(within(dialog).getByRole("button", { name: "Weiter zur Prüfung" }));

    const blockedConfirm = await within(dialog).findByRole("button", { name: "0 Datensätze importieren" });
    expect(blockedConfirm).toBeDisabled();
    expect(api.confirmDataTransferImport).not.toHaveBeenCalled();
    const resolutionSelect = within(dialog).getByLabelText("Auflösung für RK-1001");
    await user.click(resolutionSelect);
    expect(screen.getByRole("option", { name: "Aktion wählen" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Bestehenden Datensatz überschreiben" })).toBeInTheDocument();
    expect(screen.getByRole("option", {
      name: "Als neuen Datensatz mit neuer Inventarnummer importieren"
    })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Diesen Datensatz nicht importieren" })).toBeInTheDocument();
    const recordCellContent = within(dialog).getByText("RK-1001").closest(".transfer-review-record");
    expect(recordCellContent).not.toBeNull();
    expect(recordCellContent?.parentElement?.tagName).toBe("TD");

    await user.click(screen.getByRole("option", { name: "Bestehenden Datensatz überschreiben" }));
    const enabledConfirm = await within(dialog).findByRole("button", { name: "1 Datensatz importieren" });
    expect(enabledConfirm).toBeEnabled();
    await user.click(enabledConfirm);

    await waitFor(() => expect(api.confirmDataTransferImport).toHaveBeenCalledWith("job-import", 3));
  });

  it("uses explicit English vehicle actions for manufacturer and article matches", async () => {
    const user = userEvent.setup();
    const matchingIssue: DataTransferIssue = {
      ...importIssue,
      code: "matching_manufacturer_article_number",
      proposedResolution: "use_existing",
      message: "Manufacturer and article number match an existing vehicle."
    };
    render(<TransferReviewTable
      busy={false}
      issues={[matchingIssue]}
      language="en"
      onResolve={vi.fn(async () => undefined)}
      records={[{ ...previewFixture.records[0], classification: "warning", proposedAction: "use_existing" }]}
    />);

    await user.click(screen.getByLabelText("Resolution for RK-1001"));
    expect(screen.getByRole("option", { name: "Choose action" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Use existing vehicle" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Import as an additional new vehicle" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Do not import this record" })).toBeInTheDocument();
  });

  it("uses explicit English accessory actions for manufacturer and article matches", async () => {
    const user = userEvent.setup();
    const matchingIssue: DataTransferIssue = {
      ...importIssue,
      area: "accessories",
      code: "matching_manufacturer_article_number",
      proposedResolution: "use_existing",
      message: "Manufacturer and article number match an existing accessory."
    };
    render(<TransferReviewTable
      busy={false}
      issues={[matchingIssue]}
      language="en"
      onResolve={vi.fn(async () => undefined)}
      records={[{
        ...previewFixture.records[0],
        area: "accessories",
        classification: "warning",
        proposedAction: "use_existing"
      }]}
    />);

    await user.click(screen.getByLabelText("Resolution for RK-1001"));
    expect(screen.getByRole("option", { name: "Choose action" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Use existing accessory" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Import as an additional new accessory" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Do not import this record" })).toBeInTheDocument();
  });

  it("uses explicit German accessory actions for manufacturer and article matches", async () => {
    const user = userEvent.setup();
    const matchingIssue: DataTransferIssue = {
      ...importIssue,
      area: "accessories",
      code: "matching_manufacturer_article_number",
      proposedResolution: "use_existing",
      message: "Hersteller und Artikelnummer stimmen mit vorhandenem Zubehör überein."
    };
    render(<TransferReviewTable
      busy={false}
      issues={[matchingIssue]}
      language="de"
      onResolve={vi.fn(async () => undefined)}
      records={[{
        ...previewFixture.records[0],
        area: "accessories",
        classification: "warning",
        proposedAction: "use_existing"
      }]}
    />);

    await user.click(screen.getByLabelText("Auflösung für RK-1001"));
    expect(screen.getByRole("option", { name: "Aktion wählen" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Vorhandenen Zubehörartikel verwenden" })).toBeInTheDocument();
    expect(screen.getByRole("option", {
      name: "Zusätzlich als neuen Zubehörartikel importieren"
    })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Diesen Datensatz nicht importieren" })).toBeInTheDocument();
  });

  it("shows detected vehicle sets and resolves a set as one unit", async () => {
    const user = userEvent.setup();
    const records = ["RK-A", "RK-B", "RK-C"].map((recordKey, index) => ({
      area: "vehicles" as const,
      recordKey,
      rowNumber: index + 2,
      classification: "ready" as const,
      proposedAction: "create" as const,
      data: { inventoryNumber: recordKey, manufacturer: "Märklin", name: `Fahrzeug ${index + 1}` }
    }));
    const vehicleSets: DataTransferVehicleSetPreview[] = [
      vehicleSetPreviewFixture({
        recordKey: "vehicle-set:id:source-1",
        classification: "ready",
        memberRecordKeys: ["RK-A", "RK-B"],
        data: vehicleSetDataFixture("Set-001", "Nahverkehr", ["RK-A", "RK-B"])
      }),
      vehicleSetPreviewFixture({
        recordKey: "vehicle-set:id:source-2",
        classification: "error",
        proposedAction: "replace",
        memberRecordKeys: ["RK-B", "RK-C"],
        data: vehicleSetDataFixture("Set-002", "Güterzug", ["RK-B", "RK-C"])
      })
    ];
    const setIssue: DataTransferIssue = {
      ...importIssue,
      id: "issue-set-2",
      recordKey: "vehicle-set:id:source-2",
      rowNumber: null,
      field: "inventoryNumber",
      code: "duplicate_vehicle_set_inventory_number",
      message: "Set-Inventarnummer ist bereits vorhanden."
    };
    const persistedJob = jobFixture({
      id: "job-set-import",
      profileId: jsonImportProfile.id,
      profileName: jsonImportProfile.name,
      direction: "import",
      format: "railkeeper-json",
      areas: ["vehicles"],
      state: "review_required",
      stage: "review",
      sourceName: "fahrzeugsets.json",
      revision: 2,
      totalRecords: 3,
      errorRecords: 1,
      preview: { records, vehicleSets }
    });
    const readyJob = {
      ...persistedJob,
      state: "ready" as const,
      revision: 3,
      readyRecords: 3,
      errorRecords: 0
    };
    const onResolve = vi.fn(async () => readyJob);

    render(<TransferImportDialog
      initialDetails={{ job: persistedJob, issues: [setIssue], artifacts: [] }}
      initialJob={persistedJob}
      initialRequiresReupload={false}
      language="de"
      onCancelJob={vi.fn(async () => undefined)}
      onClose={vi.fn()}
      onConfirm={vi.fn(async () => undefined)}
      onCreateJob={vi.fn(async () => draftImportJob)}
      onRefreshJob={vi.fn(async () => ({ job: readyJob, issues: [], artifacts: [] }))}
      onResolve={onResolve}
      onUpload={vi.fn(async () => previewFixture)}
      profiles={[jsonImportProfile]}
    />);

    const setReview = screen.getByRole("heading", { name: "Erkannte Fahrzeugsets" }).closest("section")!;
    expect(setReview).toBeVisible();
    expect(within(setReview).getByText("Set-001")).toBeVisible();
    expect(within(setReview).queryByText("vehicle-set:id:source-1")).not.toBeInTheDocument();
    expect(within(setReview).getByText("Nahverkehr")).toBeVisible();
    expect(within(setReview).getAllByText("2 Mitglieder")).toHaveLength(2);
    expect(within(setReview).getByText("Bereit")).toBeVisible();
    await user.click(screen.getByLabelText("Auflösung für Set Set-002"));
    expect(screen.getByRole("option", { name: "Bestehendes Set aktualisieren" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Als neues Set importieren" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Dieses Set nicht importieren" })).toBeInTheDocument();
    await user.click(screen.getByRole("option", { name: "Bestehendes Set aktualisieren" }));

    expect(onResolve).toHaveBeenCalledWith("job-set-import", "issue-set-2", "replace");
    expect(await screen.findByRole("button", { name: "3 Datensätze importieren" })).toBeEnabled();
  });

  it("excludes every member when a detected vehicle set is skipped", () => {
    const records = ["RK-A", "RK-B", "RK-C"].map((recordKey) => ({
      area: "vehicles" as const,
      recordKey,
      classification: "ready" as const,
      proposedAction: "create" as const,
      data: { inventoryNumber: recordKey }
    }));
    const vehicleSets = [vehicleSetPreviewFixture({
      recordKey: "Set-001",
      classification: "warning",
      memberRecordKeys: ["RK-A", "RK-B"],
      data: vehicleSetDataFixture("Set-001", "Nahverkehr", ["RK-A", "RK-B"])
    })];
    const skippedIssue: DataTransferIssue = {
      ...importIssue,
      id: "issue-set-skip",
      recordKey: "Set-001",
      rowNumber: null,
      code: "duplicate_vehicle_set_inventory_number",
      selectedResolution: "skip"
    };
    const readyJob = jobFixture({
      id: "job-set-skip",
      profileId: jsonImportProfile.id,
      profileName: jsonImportProfile.name,
      direction: "import",
      format: "railkeeper-json",
      areas: ["vehicles"],
      state: "ready",
      stage: "review",
      sourceName: "fahrzeugsets.json",
      totalRecords: 3,
      readyRecords: 3,
      preview: { records, vehicleSets }
    });

    render(<TransferImportDialog
      initialDetails={{ job: readyJob, issues: [skippedIssue], artifacts: [] }}
      initialJob={readyJob}
      initialRequiresReupload={false}
      language="de"
      onCancelJob={vi.fn(async () => undefined)}
      onClose={vi.fn()}
      onConfirm={vi.fn(async () => undefined)}
      onCreateJob={vi.fn(async () => draftImportJob)}
      onRefreshJob={vi.fn(async () => ({ job: readyJob, issues: [skippedIssue], artifacts: [] }))}
      onResolve={vi.fn(async () => readyJob)}
      onUpload={vi.fn(async () => previewFixture)}
      profiles={[jsonImportProfile]}
    />);

    expect(screen.getByRole("button", { name: "1 Datensatz importieren" })).toBeEnabled();
  });

  it("retries into a fresh draft flow without confirming the historical import", async () => {
    const failedJob = jobFixture({
      id: "job-failed",
      profileId: "",
      profileName: "Fehlgeschlagener Fahrzeugimport",
      direction: "import",
      format: "csv",
      areas: ["vehicles"],
      state: "failed",
      stage: "failed"
    });
    const retry = jobFixture({
      ...failedJob,
      id: "job-retry",
      state: "draft",
      stage: "created",
      revision: 1
    });
    vi.mocked(api.dataTransferJobs).mockResolvedValue([failedJob]);
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: failedJob, issues: [], artifacts: [] });
    vi.spyOn(api, "retryDataTransferJob").mockResolvedValue(retry);

    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Erneut versuchen" }));

    const retryDialog = await screen.findByRole("dialog", { name: "Import prüfen" });
    expect(within(retryDialog).getByText("Fehlgeschlagener Fahrzeugimport")).toBeInTheDocument();
    expect(api.retryDataTransferJob).toHaveBeenCalledWith("job-failed");
    expect(api.confirmDataTransferImport).not.toHaveBeenCalled();
  });

  it("shows export areas, format, options, and the final exported count", async () => {
    const user = userEvent.setup();
    render(<ImportExportView roles={["Viewer"]} />);

    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);

    expect(within(dialog).getByText("Fahrzeuge, Zubehör")).toBeInTheDocument();
    expect(within(dialog).getByText("JSON")).toBeInTheDocument();
    expect(within(dialog).getByText("includeImages: ja")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));

    expect(await within(dialog).findByText("37 Datensätze exportiert")).toBeInTheDocument();
    expect(api.createDataTransferExportJob).toHaveBeenCalledWith({ profileId: exportProfile.id });
    expect(api.executeDataTransferExportJob).toHaveBeenCalledWith("job-export");
  });

  it("resumes a persisted draft export from job details", async () => {
    const draft = jobFixture({ id: "job-export-draft", profileId: exportProfile.id, profileName: exportProfile.name });
    vi.mocked(api.dataTransferJobs).mockResolvedValue([draft]);
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: draft, issues: [], artifacts: [] });

    render(<ImportExportView roles={["Viewer"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Export fortsetzen" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    await waitFor(() => expect(api.executeDataTransferExportJob).toHaveBeenCalledWith(draft.id));
  });

  it.each(["completed", "completed_with_warnings", "failed", "cancelled"] as const)(
    "allows editors to retry terminal state %s",
    async (state) => {
      const terminal = jobFixture({ id: `job-${state}`, state, stage: state === "cancelled" ? "cancelled" :
        state === "failed" ? "failed" : "completed" });
      vi.mocked(api.dataTransferJobs).mockResolvedValue([terminal]);
      vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: terminal, issues: [], artifacts: [] });
      vi.spyOn(api, "retryDataTransferJob").mockResolvedValue(jobFixture({ id: "job-retry-export" }));
      render(<ImportExportView roles={["Editor"]} />);
      fireEvent.click(await screen.findByRole("button", { name: "Erneut versuchen" }));
      expect(await screen.findByRole("dialog", { name: "Export erstellen" })).toBeInTheDocument();
    }
  );

  it("never offers retry to viewers", async () => {
    const terminal = jobFixture({ state: "failed", stage: "failed" });
    vi.mocked(api.dataTransferJobs).mockResolvedValue([terminal]);
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: terminal, issues: [], artifacts: [] });
    render(<ImportExportView roles={["Viewer"]} />);
    expect((await screen.findAllByText(terminal.profileName)).length).toBeGreaterThan(0);
    expect(screen.queryByRole("button", { name: "Erneut versuchen" })).not.toBeInTheDocument();
  });

  it("re-reads the persistent preview after a resolve conflict", async () => {
    const user = userEvent.setup();
    vi.mocked(api.resolveDataTransferIssue).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: { ...previewFixture.job, preview: {
      records: previewFixture.records } }, issues: [importIssue], artifacts: [] });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), importProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["a;b"], "fahrzeuge.csv"));
    await user.click(within(dialog).getByRole("button", { name: "Weiter zur Prüfung" }));
    await selectAppOption(user, within(dialog).getByLabelText("Auflösung für RK-1001"),
      "Bestehenden Datensatz überschreiben");
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("persistente Vorschau wurde neu gelesen");
    expect(within(dialog).getByRole("heading", { name: "Erkannte CSV-Zuordnung" })).toBeInTheDocument();
  });

  it("keeps accepted CSV mapping after resolving a conflict in the same preview", async () => {
    const user = userEvent.setup();
    const persistedReviewJob = {
      ...previewFixture.job,
      preview: {
        records: previewFixture.records,
        csvMapping: previewFixture.csvMapping,
        vehicleFields: previewFixture.vehicleFields
      }
    };
    const readyJob = {
      ...persistedReviewJob,
      state: "ready" as const,
      revision: 3,
      readyRecords: 1,
      errorRecords: 0
    };
    const baseProps = {
      initialRequiresReupload: false,
      language: "de" as const,
      onCancelJob: vi.fn(async () => undefined),
      onClose: vi.fn(),
      onConfirm: vi.fn(async () => undefined),
      onCreateJob: vi.fn(async () => draftImportJob),
      onRefreshJob: vi.fn(async () => ({ job: readyJob, issues: [], artifacts: [] })),
      onUpload: vi.fn(async () => previewFixture),
      profiles: [importProfile]
    };
    const onResolve = vi.fn(async () => readyJob);
    const { rerender } = render(<TransferImportDialog {...baseProps}
      initialJob={persistedReviewJob}
      initialDetails={{ job: persistedReviewJob, issues: [importIssue], artifacts: [] }}
      onResolve={onResolve} />);

    await user.click(screen.getByRole("button", { name: "Weiter zur Prüfung" }));
    await selectAppOption(user, screen.getByLabelText("Auflösung für RK-1001"),
      "Bestehenden Datensatz überschreiben");
    rerender(<TransferImportDialog {...baseProps}
      initialJob={readyJob}
      initialDetails={{ job: readyJob, issues: [{ ...importIssue, selectedResolution: "replace" }], artifacts: [] }}
      onResolve={onResolve} />);

    expect(screen.queryByRole("heading", { name: "Erkannte CSV-Zuordnung" })).not.toBeInTheDocument();
    expect(screen.getByText("Alle Konflikte sind aufgelöst. Der geprüfte Stand kann importiert werden.")).toBeVisible();
    expect(screen.getByRole("button", { name: "1 Datensatz importieren" })).toBeEnabled();
  });

  it.each([
    ["job", (job: DataTransferJob) => ({ ...job, id: "job-other" }), false],
    ["source", (job: DataTransferJob) => ({ ...job, sourceSha256: "sha-other" }), false],
    ["mapping", (job: DataTransferJob) => ({ ...job, preview: {
      ...job.preview,
      csvMapping: [{ ...previewFixture.csvMapping![0], targetField: "manufacturer" }]
    } }), false],
    ["reupload requirement", (job: DataTransferJob) => job, true]
  ] as const)("resets accepted CSV mapping after a changed %s", async (_name, changeJob, requiresReupload) => {
    const user = userEvent.setup();
    const persistedJob = {
      ...previewFixture.job,
      preview: {
        records: previewFixture.records,
        csvMapping: previewFixture.csvMapping,
        vehicleFields: previewFixture.vehicleFields
      }
    };
    const props = {
      language: "de" as const,
      onCancelJob: vi.fn(async () => undefined),
      onClose: vi.fn(),
      onConfirm: vi.fn(async () => undefined),
      onCreateJob: vi.fn(async () => draftImportJob),
      onRefreshJob: vi.fn(async () => ({ job: persistedJob, issues: [importIssue], artifacts: [] })),
      onResolve: vi.fn(async () => persistedJob),
      onUpload: vi.fn(async () => previewFixture),
      profiles: [importProfile]
    };
    const { rerender } = render(<TransferImportDialog {...props}
      initialJob={persistedJob}
      initialDetails={{ job: persistedJob, issues: [importIssue], artifacts: [] }}
      initialRequiresReupload={false} />);
    await user.click(screen.getByRole("button", { name: "Weiter zur Prüfung" }));
    expect(screen.getByRole("heading", { name: "Vorschau" })).toBeInTheDocument();

    const changedJob = changeJob(persistedJob);
    rerender(<TransferImportDialog {...props}
      initialJob={changedJob}
      initialDetails={{ job: changedJob, issues: [importIssue], artifacts: [] }}
      initialRequiresReupload={requiresReupload} />);

    expect(await screen.findByRole("heading", { name: "Erkannte CSV-Zuordnung" })).toBeInTheDocument();
  });

  it("shows a localized export rate limit and keeps the draft available", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(
      new ApiError("too many attempts", "data_transfer_export_rate_limited", 429)
    );
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("Zu viele Exportanfragen");
    expect(within(dialog).getByRole("button", { name: "Export ausführen" })).toBeEnabled();
  });

  it("shows a localized limit error and refreshes the failed export job", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(
      new ApiError("limit exceeded", "data_transfer_export_too_large", 422)
    );
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({
      job: jobFixture({ id: "job-export", state: "failed" }), issues: [], artifacts: []
    });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("maximale Dateigröße oder Datensatzanzahl");
    expect(await within(dialog).findByRole("button", { name: "Erneut versuchen" })).toBeEnabled();
  });

  it("re-reads a draft export after an execution conflict", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: jobFixture({ id: "job-export" }), issues: [], artifacts: [] });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("Auftrag wurde zwischenzeitlich geändert");
    expect(within(dialog).getByRole("button", { name: "Export ausführen" })).toBeEnabled();
    await user.click(within(dialog).getAllByRole("button", { name: "Schließen" }).at(-1)!);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it.each([
    new TypeError("Lost reply"), new ApiError("Already completed", "conflict", 409),
    new ApiError("Lost gateway reply", "gateway", 503)
  ])("reads the completed job after an uncertain or conflicting confirmation: %s", async (failure) => {
    const user = userEvent.setup();
    const ready = jobFixture({ ...previewFixture.job, format: "railkeeper-json", state: "ready",
      revision: 3, preview: { records: previewFixture.records } });
    const completed = { ...ready, state: "completed" as const, revision: 4 };
    const confirm = vi.fn().mockRejectedValue(failure), refresh = vi.fn().mockResolvedValue({ job: completed,
      issues: [], artifacts: [] }), cancel = vi.fn();
    render(<TransferImportDialog initialJob={ready} initialDetails={{ job: ready, issues: [], artifacts: [] }}
      initialRequiresReupload={false} language="de" profiles={[]} onConfirm={confirm} onRefreshJob={refresh}
      onClose={vi.fn()} onCancelJob={cancel} onCreateJob={vi.fn()} onResolve={vi.fn()} onUpload={vi.fn()} />);
    await user.click(screen.getByRole("button", { name: "1 Datensatz importieren" }));
    expect(await screen.findByRole("status")).toHaveTextContent("bereits abgeschlossen");
    expect(screen.queryByRole("button", { name: "1 Datensatz importieren" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Auftrag abbrechen" })).not.toBeInTheDocument();
    expect(screen.getByLabelText("Importdatei", { selector: "input" })).toBeDisabled();
    expect(confirm).toHaveBeenCalledExactlyOnceWith(ready.id, 3);
    expect(refresh).toHaveBeenCalledExactlyOnceWith(ready.id);
    expect(cancel).not.toHaveBeenCalled();
  });

  it("keeps an unknown outcome blocked until a read succeeds, without another confirmation", async () => {
    const user = userEvent.setup();
    const ready = jobFixture({ ...previewFixture.job, format: "railkeeper-json", state: "ready",
      preview: { records: previewFixture.records } });
    const confirm = vi.fn().mockRejectedValue(new TypeError("Lost reply"));
    const refresh = vi.fn().mockRejectedValueOnce(new TypeError("Offline"))
      .mockResolvedValueOnce({ job: { ...ready, state: "completed", revision: ready.revision + 1 }, issues: [], artifacts: [] });
    render(<TransferImportDialog initialJob={ready} initialDetails={{ job: ready, issues: [], artifacts: [] }}
      initialRequiresReupload={false} language="en" profiles={[]} onConfirm={confirm} onRefreshJob={refresh}
      onClose={vi.fn()} onCancelJob={vi.fn()} onCreateJob={vi.fn()} onResolve={vi.fn()} onUpload={vi.fn()} />);
    await user.click(screen.getByRole("button", { name: "Import 1 record" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("outcome is still uncertain");
    expect(screen.getByLabelText("Import file", { selector: "input" })).toBeDisabled();
    expect(screen.queryByRole("button", { name: "Cancel job" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Check job status" }));
    expect(await screen.findByRole("status")).toHaveTextContent("already completed");
    expect(confirm).toHaveBeenCalledOnce(); expect(refresh).toHaveBeenCalledTimes(2);
  });

  it("requires a fresh upload after a confirm conflict", async () => {
    const user = userEvent.setup();
    vi.mocked(api.confirmDataTransferImport).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    const refreshedReady = { ...previewFixture.job, state: "ready" as const, readyRecords: 1,
      errorRecords: 0, preview: { records: previewFixture.records } };
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: refreshedReady,
      issues: [{ ...importIssue, selectedResolution: "replace" }], artifacts: [] });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), importProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["a;b"], "fahrzeuge.csv"));
    await user.click(within(dialog).getByRole("button", { name: "Weiter zur Prüfung" }));
    await selectAppOption(user, within(dialog).getByLabelText("Auflösung für RK-1001"),
      "Bestehenden Datensatz überschreiben");
    await user.click(await within(dialog).findByRole("button", { name: "1 Datensatz importieren" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("erneut hochladen");
    expect(within(dialog).getByRole("button", { name: "Weiter zur Prüfung" })).toBeDisabled();
    await user.click(within(dialog).getAllByRole("button", { name: "Schließen" }).at(-1)!);
    fireEvent.click(await screen.findByRole("button", { name: "Import bestätigen" }));
    const reopened = screen.getByRole("dialog", { name: "Import prüfen" });
    expect(await within(reopened).findByRole("alert")).toHaveTextContent("erneut hochladen");
    expect(within(reopened).getByRole("button", { name: "Weiter zur Prüfung" })).toBeDisabled();
    await user.upload(within(reopened).getByLabelText("Importdatei", { selector: "input" }), new File(["a;b;c"], "fahrzeuge-neu.csv"));
    await user.click(screen.getByRole("button", { name: "Änderung übernehmen" }));
    expect(within(reopened).getByRole("button", { name: "Weiter zur Prüfung" })).toBeEnabled();
  });

  it("keeps RailKeeper JSON blocked until a fresh upload after a confirm conflict", async () => {
    const user = userEvent.setup();
    const jsonPreview = { ...previewFixture, job: { ...previewFixture.job, profileId: jsonImportProfile.id,
      profileName: jsonImportProfile.name, format: "railkeeper-json" as const } };
    const jsonReady = { ...jsonPreview.job, state: "ready" as const, readyRecords: 1, errorRecords: 0,
      preview: { records: previewFixture.records } };
    vi.mocked(api.createDataTransferImportJob).mockResolvedValueOnce({ ...draftImportJob,
      profileId: jsonImportProfile.id, profileName: jsonImportProfile.name, format: "railkeeper-json" });
    vi.mocked(api.uploadDataTransferImport).mockResolvedValueOnce(jsonPreview).mockResolvedValueOnce(jsonPreview);
    vi.mocked(api.resolveDataTransferIssue).mockResolvedValueOnce(jsonReady);
    vi.mocked(api.confirmDataTransferImport).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: jsonReady,
      issues: [{ ...importIssue, selectedResolution: "replace" }], artifacts: [] });

    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Import" }));
    const dialog = screen.getByRole("dialog", { name: "Import prüfen" });
    await selectAppOption(user, within(dialog).getByLabelText("Importprofil"), jsonImportProfile.name);
    await user.upload(within(dialog).getByLabelText("Importdatei", { selector: "input" }), new File(["{}"], "backup.json"));
    await selectAppOption(user, within(dialog).getByLabelText("Auflösung für RK-1001"),
      "Bestehenden Datensatz überschreiben");
    await user.click(await within(dialog).findByRole("button", { name: "1 Datensatz importieren" }));

    expect(await within(dialog).findByRole("alert")).toHaveTextContent("erneut hochladen");
    expect(within(dialog).queryByRole("button", { name: "1 Datensatz importieren" })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("heading", { name: "Vorschau" })).not.toBeInTheDocument();
    await user.click(within(dialog).getAllByRole("button", { name: "Schließen" }).at(-1)!);
    fireEvent.click(await screen.findByRole("button", { name: "Import bestätigen" }));
    const reopened = screen.getByRole("dialog", { name: "Import prüfen" });
    expect(await within(reopened).findByRole("alert")).toHaveTextContent("erneut hochladen");
    expect(within(reopened).queryByRole("heading", { name: "Vorschau" })).not.toBeInTheDocument();
    await user.upload(within(reopened).getByLabelText("Importdatei", { selector: "input" }),
      new File(["{\"fresh\":true}"], "backup-neu.json"));
    await user.click(screen.getByRole("button", { name: "Änderung übernehmen" }));
    expect(await within(reopened).findByRole("heading", { name: "Vorschau" })).toBeInTheDocument();
  });

  it("shows a running export recovery without execute or retry actions", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({
      job: jobFixture({ id: "job-export", state: "running", stage: "snapshot" }), issues: [], artifacts: []
    });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByText("Export läuft")).toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "Export ausführen" })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "Erneut versuchen" })).not.toBeInTheDocument();
  });

  it.each(["failed", "cancelled", "completed", "completed_with_warnings"] as const)(
    "requires retry before resuming a recovered %s export without artifact",
    async (state) => {
      const user = userEvent.setup();
      vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
      const terminal = jobFixture({ id: "job-export", state, stage: state === "failed" ? "failed" :
        state === "cancelled" ? "cancelled" : "completed" });
      vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: terminal, issues: [], artifacts: [] });
      vi.spyOn(api, "retryDataTransferJob").mockResolvedValue(jobFixture({ id: "job-export-retry" }));
      render(<ImportExportView roles={["Editor"]} />);
      fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
      const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
      await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
      await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
      expect(await within(dialog).findByRole("button", { name: "Erneut versuchen" })).toBeInTheDocument();
      expect(within(dialog).queryByRole("button", { name: "Export ausführen" })).not.toBeInTheDocument();
      await user.click(within(dialog).getByRole("button", { name: "Erneut versuchen" }));
      expect(await within(dialog).findByRole("button", { name: "Export ausführen" })).toBeEnabled();
    }
  );

  it("does not offer export retry to a Viewer after terminal recovery", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({
      job: jobFixture({ id: "job-export", state: "failed", stage: "failed" }), issues: [], artifacts: []
    });
    render(<ImportExportView roles={["Viewer"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByText("Fehlgeschlagen")).toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "Erneut versuchen" })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "Export ausführen" })).not.toBeInTheDocument();
  });

  it("shows the active artifact after completed export recovery", async () => {
    const user = userEvent.setup();
    vi.mocked(api.executeDataTransferExportJob).mockRejectedValueOnce(new ApiError("revision", "conflict", 409));
    const completed = jobFixture({ id: "job-export", state: "completed", stage: "completed", totalRecords: 4 });
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: completed, issues: [],
      artifacts: [artifactFixture({ jobId: completed.id })] });
    render(<ImportExportView roles={["Editor"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Neuer Export" }));
    const dialog = screen.getByRole("dialog", { name: "Export erstellen" });
    await selectAppOption(user, within(dialog).getByLabelText("Exportprofil"), exportProfile.name);
    await user.click(within(dialog).getByRole("button", { name: "Export ausführen" }));
    expect(await within(dialog).findByText("4 Datensätze exportiert")).toBeInTheDocument();
    expect(within(dialog).getByRole("link", { name: "Datei herunterladen" })).toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "Export ausführen" })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("alert")).not.toBeInTheDocument();
  });

  it("lists import and disabled profiles in profile management", async () => {
    const user = userEvent.setup();
    const disabledImport = profileFixture({ id: "disabled-import", name: "Altimport", direction: "import",
      enabled: false });
    vi.mocked(api.dataTransferProfiles).mockResolvedValue([importProfile, disabledImport, exportProfile]);
    render(<ImportExportView roles={["Admin"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Profil anlegen" }));
    const dialog = screen.getByRole("dialog", { name: "Transferprofil anlegen" });
    const manager = within(dialog).getByLabelText("Profil verwalten");
    await user.click(manager);
    expect(screen.getByRole("option", { name: /Import: Fahrzeugimport \(aktiv\)/ })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: /Import: Altimport \(deaktiviert\)/ })).toBeInTheDocument();
  });

  it("updates a profile without rewriting the historical job snapshot", async () => {
    const user = userEvent.setup();
    const historicalJob = jobFixture({
      id: "job-history",
      profileId: exportProfile.id,
      profileName: "Werkstattbestand (alt)",
      direction: "export",
      state: "completed",
      stage: "completed",
      sourceName: "railkeeper-transfer.json"
    });
    vi.mocked(api.dataTransferJobs).mockResolvedValue([historicalJob]);
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({ job: historicalJob, issues: [], artifacts: [] });

    render(<ImportExportView roles={["Admin"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "Werkstattbestand bearbeiten" }));
    const dialog = screen.getByRole("dialog", { name: "Transferprofil bearbeiten" });
    const dangerActions = dialog.querySelector(".data-transfer-dialog-actions-danger");
    const mainActions = dialog.querySelector(".data-transfer-dialog-actions-main");
    expect(dangerActions).toContainElement(within(dialog).getByRole("button", { name: "Profil deaktivieren" }));
    expect(mainActions).toContainElement(within(dialog).getByRole("button", { name: "Abbrechen" }));
    expect(mainActions).toContainElement(within(dialog).getByRole("button", { name: "Änderungen speichern" }));
    const name = within(dialog).getByLabelText("Profilname");
    await user.clear(name);
    await user.type(name, "Werkstattbestand neu");
    await user.click(within(dialog).getByRole("button", { name: "Änderungen speichern" }));

    await waitFor(() => expect(api.updateDataTransferProfile).toHaveBeenCalledWith(
      exportProfile.id,
      expect.objectContaining({ name: "Werkstattbestand neu", options: exportProfile.options })
    ));
    expect((await screen.findAllByText("Werkstattbestand (alt)")).length).toBeGreaterThan(0);
  });

  it("requires confirmation before deleting a local artifact", async () => {
    const completedJob = jobFixture({
      id: "job-completed",
      profileName: "Abgeschlossener Export",
      state: "completed",
      stage: "completed",
      sourceName: "railkeeper-transfer.json"
    });
    vi.mocked(api.dataTransferJobs).mockResolvedValue([completedJob]);
    vi.spyOn(api, "dataTransferJob").mockResolvedValue({
      job: completedJob,
      issues: [],
      artifacts: [artifactFixture({ jobId: completedJob.id })]
    });
    render(<ImportExportView roles={["Admin"]} />);
    fireEvent.click(await screen.findByRole("button", { name: "railkeeper-transfer.json löschen" }));

    const dialog = screen.getByRole("dialog", { name: "Exportdatei löschen?" });
    expect(within(dialog).getByText(/railkeeper-transfer\.json/)).toBeInTheDocument();
    fireEvent.click(within(dialog).getByRole("button", { name: "Datei löschen" }));
    await waitFor(() => expect(api.deleteDataTransferArtifact).toHaveBeenCalledWith("artifact-1"));
  });
});

async function selectAppOption(
  user: ReturnType<typeof userEvent.setup>,
  trigger: HTMLElement,
  optionName: string
) {
  await user.click(trigger);
  await user.click(screen.getByRole("option", { name: optionName }));
}

function profileFixture(overrides: Partial<DataTransferProfile> = {}): DataTransferProfile {
  return {
    id: "profile-1",
    name: "Exportprofil",
    direction: "export",
    format: "railkeeper-json",
    areas: ["vehicles"],
    options: {},
    enabled: true,
    createdByUserId: "user-1",
    createdAt: "2026-08-20T08:00:00Z",
    updatedAt: "2026-08-20T08:00:00Z",
    ...overrides
  };
}

function jobFixture(overrides: Partial<DataTransferJob> = {}): DataTransferJob {
  return {
    id: "job-1",
    profileId: "profile-1",
    profileName: "Exportprofil",
    direction: "export",
    format: "railkeeper-json",
    areas: ["vehicles"],
    options: {},
    state: "draft",
    stage: "created",
    sourceName: "",
    sourceSha256: "",
    packageVersion: 1,
    revision: 1,
    totalRecords: 0,
    readyRecords: 0,
    warningRecords: 0,
    errorRecords: 0,
    preview: {},
    createdByUserId: "user-1",
    confirmedByUserId: "",
    confirmedAt: "",
    completedAt: "",
    resultMessage: "",
    createdAt: "2026-08-20T08:00:00Z",
    updatedAt: "2026-08-20T08:00:00Z",
    ...overrides
  };
}

function vehicleSetPreviewFixture(
  overrides: Partial<DataTransferVehicleSetPreview> = {}
): DataTransferVehicleSetPreview {
  return {
    recordKey: "Set-001",
    classification: "ready",
    proposedAction: "create",
    memberRecordKeys: ["RK-A", "RK-B"],
    data: vehicleSetDataFixture("Set-001", "Fahrzeugset", ["RK-A", "RK-B"]),
    ...overrides
  };
}

function vehicleSetDataFixture(inventoryNumber: string, name: string, memberKeys: string[]) {
  return {
    inventoryNumber,
    name,
    manufacturer: "Märklin",
    articleNumber: "12345",
    articleSourceUrl: "",
    gauge: "H0",
    epoch: "VI",
    railwayCompany: "DB AG",
    category: "Set",
    gattung: "",
    description: "",
    ean: "",
    productionPeriod: "",
    listPrice: "",
    acquisitionType: "",
    acquiredFrom: "",
    purchasePrice: "",
    purchaseDate: "",
    storageLocation: "",
    storageDetails: "",
    condition: "",
    conditionDetails: "",
    packaging: "",
    members: memberKeys.map((vehicleInventoryNumber, index) => ({
      vehicleId: "",
      vehicleInventoryNumber,
      position: index + 1
    }))
  };
}

function artifactFixture(overrides: Partial<DataTransferArtifact> = {}): DataTransferArtifact {
  return {
    id: "artifact-1",
    jobId: "job-export",
    relativePath: "exports/railkeeper-transfer.json",
    displayName: "railkeeper-transfer.json",
    mimeType: "application/json",
    sizeBytes: 4096,
    sha256: "artifact-sha",
    deletedAt: "",
    createdAt: "2026-08-20T08:01:00Z",
    ...overrides
  };
}
