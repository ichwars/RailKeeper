import { useRef, type Dispatch, type ReactNode, type SetStateAction } from "react";
import {
  ArrowUpDown,
  ChevronDown,
  ChevronUp,
  Circle,
  CircleOff,
  Cpu,
  Eye,
  Image,
  ImageOff,
  PackageSearch,
  Pencil,
  Printer,
  QrCode,
  Trash2,
  Upload,
  Wrench
} from "lucide-react";

import { attachmentAccept, imageAccept } from "./vehicleFiles";
import type { MasterDataEntry, Vehicle } from "../../shared/api";
import { masterDataOptions } from "../../shared/masterDataOptions";
import { TableRowActions, TableRowMenuItem } from "../../shared/ui/TableRowActions";
import { optionValue, type ModalTab, type SortDirection, type SortKey } from "./vehicleViewModel";

type Translator = (key: string, values?: Record<string, string | number>) => string;

type VehicleInventoryRenderersOptions = {
  sort: { key: SortKey; direction: SortDirection };
  toggleSort: (key: SortKey) => void;
  openDetail: (vehicle: Vehicle) => void;
  openEdit: (vehicle: Vehicle, tab?: ModalTab) => void;
  quickUpload?: (vehicle: Vehicle, kind: "image" | "attachment", files: File[]) => void;
  openQr: (vehicle: Vehicle) => void;
  printVehicle: (vehicle: Vehicle) => void;
  setDeleteCandidate: Dispatch<SetStateAction<Vehicle | null>>;
  t: Translator;
};

type VehicleQuickMenuProps = {
  vehicle: Vehicle;
  openDetail: (vehicle: Vehicle) => void;
  openEdit: (vehicle: Vehicle, tab?: ModalTab) => void;
  quickUpload?: (vehicle: Vehicle, kind: "image" | "attachment", files: File[]) => void;
  openQr: (vehicle: Vehicle) => void;
  printVehicle: (vehicle: Vehicle) => void;
  setDeleteCandidate: Dispatch<SetStateAction<Vehicle | null>>;
  t: Translator;
};

function VehicleQuickMenu({
  vehicle,
  openDetail,
  openEdit,
  quickUpload,
  openQr,
  printVehicle,
  setDeleteCandidate,
  t
}: VehicleQuickMenuProps) {
  const picker = useRef<HTMLInputElement>(null);
  const uploadKind = useRef<"image" | "attachment">("image");
  const pick = (kind: "image" | "attachment") => {
    if (!picker.current) return;
    uploadKind.current = kind;
    picker.current.accept = kind === "image" ? imageAccept : attachmentAccept;
    picker.current.click();
  };
  return (
    <>
      {quickUpload && <input ref={picker} hidden type="file" multiple onChange={event => {
        const files = Array.from(event.currentTarget.files ?? []);
        event.currentTarget.value = "";
        if (files.length) quickUpload(vehicle, uploadKind.current, files);
      }} />}
      <TableRowActions label={t("vehicles.quickMenu")} menu>
        <div className="table-actions" role="presentation">
          <TableRowMenuItem icon={Eye} onClick={() => openDetail(vehicle)}>{t("vehicles.view")}</TableRowMenuItem>
          <TableRowMenuItem icon={Pencil} onClick={() => openEdit(vehicle)}>{t("vehicles.edit")}</TableRowMenuItem>
          <span className="table-menu-separator" role="separator" />
          <TableRowMenuItem icon={QrCode} onClick={() => openQr(vehicle)}>QR-Code</TableRowMenuItem>
          <TableRowMenuItem icon={Printer} onClick={() => printVehicle(vehicle)}>{t("overview.print")}</TableRowMenuItem>
          {quickUpload && <>
            <TableRowMenuItem icon={Image} onClick={() => pick("image")}>
              {t("vehicles.quickImages")}
            </TableRowMenuItem>
            <TableRowMenuItem icon={Upload} onClick={() => pick("attachment")}>
              {t("vehicles.quickAttachments")}
            </TableRowMenuItem>
          </>}
          <TableRowMenuItem icon={Upload} onClick={() => openEdit(vehicle, "uploads")}>Uploads</TableRowMenuItem>
          <TableRowMenuItem icon={Wrench} onClick={() => openEdit(vehicle, "maintenance")}>
            {t("vehicles.maintenance")}
          </TableRowMenuItem>
          <TableRowMenuItem icon={PackageSearch} onClick={() => openEdit(vehicle, "spareParts")}>
            {t("vehicles.tab.spareParts")}
          </TableRowMenuItem>
          <span className="table-menu-separator" role="separator" />
          <TableRowMenuItem icon={Trash2} danger onClick={() => setDeleteCandidate(vehicle)}>
            {t("vehicles.delete")}
          </TableRowMenuItem>
        </div>
      </TableRowActions>
    </>
  );
}

export function createVehicleFilterDefinitions({
  vehicleCount,
  counts,
  t
}: {
  vehicleCount: number;
  counts: {
    all: number;
    digital: number;
    analog: number;
    withImages: number;
    withoutImages: number;
    maintenanceDue: number;
    withoutMaintenance: number;
  };
  t: Translator;
}) {
  return {
    inventoryFilters: [
      { key: "all" as const, label: t("vehicles.filter.all"), count: counts.all },
      { key: "digital" as const, label: t("vehicles.filter.digital"), count: counts.digital, icon: <Cpu size={15} aria-hidden="true" /> },
      { key: "analog" as const, label: t("vehicles.filter.analog"), count: counts.analog, icon: <Circle size={15} aria-hidden="true" /> },
      { key: "withImages" as const, label: t("vehicles.filter.withImages"), count: counts.withImages, icon: <Image size={15} aria-hidden="true" /> },
      { key: "withoutImages" as const, label: t("vehicles.filter.withoutImages"), count: counts.withoutImages, icon: <ImageOff size={15} aria-hidden="true" /> }
    ],
    maintenanceFilters: [
      { key: "all" as const, label: t("vehicles.filter.all"), count: vehicleCount },
      { key: "due" as const, label: t("vehicles.filter.maintenanceDue"), count: counts.maintenanceDue, icon: <Wrench size={15} aria-hidden="true" /> },
      { key: "none" as const, label: t("vehicles.filter.withoutMaintenance"), count: counts.withoutMaintenance, icon: <CircleOff size={15} aria-hidden="true" /> }
    ]
  };
}

export function createVehicleInventoryRenderers({
  sort,
  toggleSort,
  openDetail,
  openEdit,
  quickUpload,
  openQr,
  printVehicle,
  setDeleteCandidate,
  t
}: VehicleInventoryRenderersOptions) {
  const sortHeader = (key: SortKey) => (
    <button
      type="button"
      className={`sort-button ${sort.key === key ? "active" : ""}`}
      onClick={() => toggleSort(key)}
      title={t("common.sort", { label: t(`vehicle.field.${key}`) })}
    >
      {t(`vehicle.field.${key}`)}
      {sort.key === key
        ? sort.direction === "asc"
          ? <ChevronUp size={14} />
          : <ChevronDown size={14} />
        : <ArrowUpDown size={13} />}
    </button>
  );

  const vehicleQuickMenu = (vehicle: Vehicle) => (
    <VehicleQuickMenu
      vehicle={vehicle}
      openDetail={openDetail}
      quickUpload={quickUpload}
      openEdit={openEdit}
      openQr={openQr}
      printVehicle={printVehicle}
      setDeleteCandidate={setDeleteCandidate}
      t={t}
    />
  );

  const selectOptions = (
    items: MasterDataEntry[],
    currentValue: string,
    emptyLabel = "Keine Auswahl"
  ): ReactNode => (
    <>
      <option value="">{emptyLabel}</option>
      {masterDataOptions(items, [currentValue], optionValue).map((option) => (
        <option key={option.id} value={option.value} disabled={!option.active}>
          {option.label}{option.active ? "" : ` (${t("common.inactive")})`}
        </option>
      ))}
    </>
  );

  return { sortHeader, vehicleQuickMenu, selectOptions };
}
