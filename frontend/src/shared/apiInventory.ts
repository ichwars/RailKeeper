import type {
  CreateVehicleRequest, CreateVehicleSetRequest, OverviewValuation, Vehicle, VehicleAttachment,
  VehicleAttachmentUpdateInput, VehicleCatalogBackfillReport, VehicleExternalMapping,
  VehicleExternalMappingInput, VehicleImageCreation, VehicleImageImportInput, VehicleSet, VehicleSetInput,
  VehicleSetMainImageMode, VehicleSetAttachment
} from "./apiInventoryModels";
import type {
  ArticleSearchInput, ArticleSearchResponse, InventoryNumberScheme, InventoryNumberSchemeCreateInput,
  InventoryNumberSchemeInput, VehicleAttachmentImportInput
} from "./apiMasterDataModels";
import type { APIRequest } from "./apiTransport";


export function createInventoryAPI(request: APIRequest) {
  return {
    catalogBackfillReport: () => request<VehicleCatalogBackfillReport>("/catalog/legacy-backfill"),
    backfillLegacyCatalog: () => request<VehicleCatalogBackfillReport>("/catalog/legacy-backfill", { method: "POST" }),
    vehicles: (query = "") =>
      request<Vehicle[]>(`/vehicles${query ? `?q=${encodeURIComponent(query)}` : ""}`),
    vehicleReportData: async (vehicleIds: string[]) => {
      // Keep batches of generated vehicle IDs within the API's JSON body limit.
      const batchSize = 1000;
      const vehicles: Vehicle[] = [];
      for (let start = 0; start < vehicleIds.length; start += batchSize) {
        const batch = await request<Vehicle[]>("/vehicles/report-data", {
          method: "POST",
          body: JSON.stringify({ vehicleIds: vehicleIds.slice(start, start + batchSize) })
        });
        vehicles.push(...batch);
      }
      return vehicles;
    },
    overviewValuation: () => request<OverviewValuation>("/overview/valuation"),
    createVehicle: (input: CreateVehicleRequest & { externalMapping?: VehicleExternalMappingInput; creationId?: string }) =>
      request<Vehicle>("/vehicles", {
        method: "POST",
        body: JSON.stringify(input)
      }),
    createVehicleSet: (input: CreateVehicleSetRequest) =>
      request<VehicleSet>("/vehicle-sets", {
        method: "POST",
        body: JSON.stringify(input)
      }),
    vehicleSet: (id: string) => request<VehicleSet>(`/vehicle-sets/${encodeURIComponent(id)}`),
    updateVehicleSet: (id: string, input: VehicleSetInput) =>
      request<VehicleSet>(`/vehicle-sets/${encodeURIComponent(id)}`, {
        method: "PATCH",
        body: JSON.stringify(input)
      }),
    vehicleSetAttachments: (setId: string, signal?: AbortSignal) =>
      request<VehicleSetAttachment[]>(`/vehicle-sets/${encodeURIComponent(setId)}/attachments`, { signal }),
    uploadVehicleSetAttachment: (setId: string, file: File, category: string, description: string) => {
      const body = new FormData();
      body.append("file", file);
      body.append("category", category);
      body.append("description", description);
      return request<VehicleSetAttachment>(`/vehicle-sets/${encodeURIComponent(setId)}/attachments`, { method: "POST", body }, { timeoutMs: 30000 });
    },
    updateVehicleSetAttachment: (setId: string, id: string, input: VehicleAttachmentUpdateInput) =>
      request<VehicleSetAttachment>(`/vehicle-sets/${encodeURIComponent(setId)}/attachments/${encodeURIComponent(id)}`, { method: "PUT", body: JSON.stringify(input) }),
    deleteVehicleSetAttachment: (setId: string, id: string, revision?: string) =>
      request<void>(`/vehicle-sets/${encodeURIComponent(setId)}/attachments/${encodeURIComponent(id)}` + (revision ? `?expectedRevision=${encodeURIComponent(revision)}` : ""), {
        method: "DELETE"
      }),
    vehicleSetAttachmentDownloadUrl: (setId: string, id: string) => `/api/v1/vehicle-sets/${encodeURIComponent(setId)}/attachments/${encodeURIComponent(id)}/download`,
    vehicleSetAttachmentArchiveUrl: (setId: string, ids: string[]) =>
      `/api/v1/vehicle-sets/${encodeURIComponent(setId)}/attachment-archive?${new URLSearchParams(ids.map(id => ["file", id]))}`,
    setVehicleSetMainImage: (id: string, input: { mode: VehicleSetMainImageMode; memberImageId?: string }) =>
      request<VehicleSet>(`/vehicle-sets/${encodeURIComponent(id)}/main-image`, {
        method: "PUT",
        body: JSON.stringify(input)
      }),
    uploadVehicleSetImage: (id: string, file: File) => {
      const form = new FormData();
      form.append("file", file);
      return request<VehicleSet>(`/vehicle-sets/${encodeURIComponent(id)}/image`, {
        method: "POST",
        body: form
      }, { timeoutMs: 30000 });
    },
    deleteVehicleSetImage: (id: string) =>
      request<void>(`/vehicle-sets/${encodeURIComponent(id)}/image`, { method: "DELETE" }),
    vehicle: (id: string) => request<Vehicle>(`/vehicles/${encodeURIComponent(id)}`),
    updateVehicle: (id: string, input: CreateVehicleRequest) =>
      request<Vehicle>(`/vehicles/${encodeURIComponent(id)}`, {
        method: "PUT",
        body: JSON.stringify(input)
      }),
    deleteVehicle: (id: string) =>
      request<void>(`/vehicles/${encodeURIComponent(id)}`, {
        method: "DELETE"
      }),
    uploadVehicleImage: (
      vehicleId: string, file: File, title = "", isPrimary = false, maintenanceId = "", expectedImagesRevision?: string
    ) => {
      const form = new FormData();
      form.append("file", file);
      form.append("title", title);
      form.append("isPrimary", String(isPrimary));
      form.append("maintenanceId", maintenanceId);
      if (expectedImagesRevision !== undefined) form.append("expectedImagesRevision", expectedImagesRevision);
      return request<VehicleImageCreation>(
        `/vehicles/${encodeURIComponent(vehicleId)}/images`,
        {
          method: "POST",
          body: form
        },
        { timeoutMs: 30000 }
      );
    },
    importVehicleImageFromUrl: (vehicleId: string, input: VehicleImageImportInput) =>
      request<VehicleImageCreation>(
        `/vehicles/${encodeURIComponent(vehicleId)}/images/import-url`,
        {
          method: "POST",
          body: JSON.stringify(input)
        },
        { timeoutMs: 30000 }
      ),
    deleteVehicleImage: (vehicleId: string, imageId: string, expectedRevision?: string) =>
      request<void>(`/vehicles/${encodeURIComponent(vehicleId)}/images/${encodeURIComponent(imageId)}${expectedRevision === undefined ? "" : `?expectedRevision=${encodeURIComponent(expectedRevision)}`}`, {
        method: "DELETE"
      }),
    uploadVehicleAttachment: (vehicleId: string, file: File, category = "", description = "", maintenanceId = "") => {
      const form = new FormData();
      form.append("file", file);
      form.append("category", category);
      form.append("description", description);
      form.append("maintenanceId", maintenanceId);
      return request<VehicleAttachment>(
        `/vehicles/${encodeURIComponent(vehicleId)}/attachments`,
        {
          method: "POST",
          body: form
        },
        { timeoutMs: 30000 }
      );
    },
    updateVehicleAttachment: (vehicleId: string, attachmentId: string, input: VehicleAttachmentUpdateInput) =>
      request<VehicleAttachment>(
        `/vehicles/${encodeURIComponent(vehicleId)}/attachments/${encodeURIComponent(attachmentId)}`,
        {
          method: "PUT",
          body: JSON.stringify(input)
        }
      ),
    deleteVehicleAttachment: (vehicleId: string, attachmentId: string, expectedRevision?: string) =>
      request<void>(`/vehicles/${encodeURIComponent(vehicleId)}/attachments/${encodeURIComponent(attachmentId)}${expectedRevision === undefined ? "" : `?expectedRevision=${encodeURIComponent(expectedRevision)}`}`, {
        method: "DELETE"
      }),
    vehicleAttachmentArchiveUrl: (vehicleId: string, ids: string[]) =>
      `/api/v1/vehicles/${encodeURIComponent(vehicleId)}/attachment-archive?${new URLSearchParams(ids.map(id => ["file", id]))}`,
    vehicleAttachmentDownloadUrl: (vehicleId: string, attachmentId: string) =>
      `/api/v1/vehicles/${encodeURIComponent(vehicleId)}/attachments/${encodeURIComponent(attachmentId)}/download`,
    importVehicleSetAttachmentFromUrl: (setId: string, input: VehicleAttachmentImportInput) =>
      request<VehicleSetAttachment>(`/vehicle-sets/${encodeURIComponent(setId)}/attachments/import-url`, {
        method: "POST",
        body: JSON.stringify(input)
      }),
    importVehicleAttachmentFromUrl: (vehicleId: string, input: VehicleAttachmentImportInput) =>
      request<VehicleAttachment>(`/vehicles/${encodeURIComponent(vehicleId)}/attachments/import-url`, {
        method: "POST",
        body: JSON.stringify(input)
      }),
    inventoryNumberSchemes: () => request<InventoryNumberScheme[]>("/inventory-number-schemes"),
    createInventoryNumberScheme: (input: InventoryNumberSchemeCreateInput) =>
      request<InventoryNumberScheme>("/inventory-number-schemes", {
        method: "POST",
        body: JSON.stringify(input)
      }),
    updateInventoryNumberScheme: (category: string, input: InventoryNumberSchemeInput) =>
      request<InventoryNumberScheme>(`/inventory-number-schemes/${encodeURIComponent(category)}`, {
        method: "PUT",
        body: JSON.stringify(input)
      }),
    upsertVehicleExternalMapping: (vehicleId: string, input: VehicleExternalMappingInput) =>
      request<VehicleExternalMapping>(`/vehicles/${encodeURIComponent(vehicleId)}/external-mappings`, {
        method: "POST",
        body: JSON.stringify(input)
      }),
    articleSearch: (input: ArticleSearchInput, signal?: AbortSignal) =>
      request<ArticleSearchResponse>(
        "/article-search",
        {
          method: "POST",
          body: JSON.stringify(input),
          signal
        },
        { timeoutMs: 15000 }
      )
  };
}
