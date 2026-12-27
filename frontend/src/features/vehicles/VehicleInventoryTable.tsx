import { OperationalTableScroll } from "../../shared/ui/OperationalTableScroll";
import { AppChoiceInput } from "../../shared/ui/AppChoiceInput";
import { useId, useLayoutEffect, useMemo, useRef, type CSSProperties, type ReactNode } from "react";
import { useExpandedInventoryRows, type ExpandedInventoryRows } from "./useExpandedInventoryRows";
import {
  ArrowUpDown,
  ChevronDown,
  ChevronUp,
  CircleOff,
  Eye,
  ImageOff,
  Pencil,
  Trash2
} from "lucide-react";

import type { Vehicle } from "../../shared/api";
import { useI18n } from "../../shared/i18n";
import {
  compactActionColumnWidth,
  tableColumnWidth,
  tableMinimumWidth,
  type TableColumnWidths
} from "../../shared/tableColumnLayout";
import { TableColumnResizeHandle } from "../../shared/ui/TableColumnResizeHandle";
import { previewImageUrl, primaryImage, vehicleExhibitionEligible } from "./vehicleTransforms";
import {
  sortableVehicleColumn,
  vehicleColumnLabel,
  vehicleColumnText,
  vehicleTableColumnWidthDefinitions,
  type VehicleTableColumn
} from "./vehicleTableColumns";
import type { SortDirection, SortKey } from "./vehicleViewModel";
import { groupVehicleInventory, type VehicleInventorySetGroup } from "./vehicleSetGroups";
import { VehicleInventoryWindow } from "./VehicleInventoryWindow";
import { VehicleSetInventoryRow } from "./VehicleSetInventoryRow";

type VehicleInventoryTableProps = {
  vehicles: Vehicle[];
  virtualized?: boolean;
  compactActions?: boolean;
  scrollKey?: string;
  columns: readonly VehicleTableColumn[];
  columnWidths?: TableColumnWidths<VehicleTableColumn>;
  columnWidthsLoading?: boolean;
  allVisibleSelected: boolean;
  selectedVehicleIDs: Set<string>;
  sort: { key: SortKey; direction: SortDirection };
  setExpansion?: ExpandedInventoryRows;
  onToggleSort: (key: SortKey) => void;
  onToggleSelection: (vehicleID: string) => void;
	onToggleSetSelection?: (vehicleIDs: string[]) => void;
  onToggleAllVisibleSelection: () => void;
  onOpenDetail: (vehicle: Vehicle) => void;
	onOpenSet?: (setID: string) => void;
	onEditSet?: (setID: string) => void;
	onDuplicateSet?: (setID: string) => void;
  onOpenEdit?: (vehicle: Vehicle) => void;
  onDelete?: (vehicle: Vehicle) => void;
  onToggleExhibition: (vehicle: Vehicle, exhibition: boolean) => void;
  onPreviewColumnWidth?: (column: VehicleTableColumn, width: number) => void;
  onCommitColumnWidth?: (column: VehicleTableColumn, width: number) => void;
  renderQuickMenu: (vehicle: Vehicle) => ReactNode;
};

type InventoryRow =
  | { key: string; kind: "set"; group: VehicleInventorySetGroup }
  | { key: string; kind: "vehicle"; vehicle: Vehicle; member?: "member" | "last" };

export function VehicleInventoryTable({
  vehicles,
  virtualized = false,
  compactActions = false,
  scrollKey,
  columns,
  columnWidths = {},
  columnWidthsLoading = false,
  allVisibleSelected,
  selectedVehicleIDs,
  sort,
  setExpansion,
  onToggleSort,
  onToggleSelection,
	onToggleSetSelection,
  onToggleAllVisibleSelection,
  onOpenDetail,
	onOpenSet,
	onEditSet,
	onDuplicateSet,
  onOpenEdit,
  onDelete,
  onToggleExhibition,
  onPreviewColumnWidth,
  onCommitColumnWidth,
  renderQuickMenu
}: VehicleInventoryTableProps) {
  const { language, t } = useI18n();
  const scrollHelpID = useId();
  const localExpansion = useExpandedInventoryRows();
  const [expandedSetIDs, setExpandedSetIDs] = setExpansion ?? localExpansion;
  const { key, direction } = sort;
  const groups = useMemo(() => groupVehicleInventory(vehicles, { key, direction }), [vehicles, key, direction]);
  const rows = useMemo(() => groups.flatMap<InventoryRow>(group => {
    if (group.kind === "single") return [{ key: `vehicle:${group.vehicle.id}`, kind: "vehicle", vehicle: group.vehicle }];
    const setRow: InventoryRow = { key: `set:${group.id}`, kind: "set", group };
    if (!expandedSetIDs.has(group.id)) return [setRow];
    return [setRow, ...group.members.map<InventoryRow>((vehicle, index) => ({
      key: `vehicle:${vehicle.id}`, kind: "vehicle", vehicle, member: index === group.members.length - 1 ? "last" : "member"
    }))];
  }), [groups, expandedSetIDs]);
  const rowKeys = useMemo(() => rows.map(row => row.key), [rows]);
  const columnLayout = { columns: [...columns], widths: columnWidths };
  const actionWidth = compactActions ? compactActionColumnWidth : 122;
  const minimumWidth = tableMinimumWidth(
    columnLayout,
    vehicleTableColumnWidthDefinitions,
    64 + actionWidth
  );

  const header = (column: VehicleTableColumn) => {
    const label = vehicleColumnLabel(column, t);
    if (!sortableVehicleColumn(column)) return label;
    return (
      <button
        type="button"
        className={`sort-button ${sort.key === column ? "active" : ""}`}
        onClick={() => onToggleSort(column)}
        title={t("common.sort", { label })}
      >
        {label}
        {sort.key === column
          ? sort.direction === "asc"
            ? <ChevronUp size={14} aria-hidden="true" />
            : <ChevronDown size={14} aria-hidden="true" />
          : <ArrowUpDown size={13} aria-hidden="true" />}
      </button>
    );
  };

	const cell = (vehicle: Vehicle, column: VehicleTableColumn, setMember = false) => {
		if (column === "type") {
			const image = primaryImage(vehicle.images);
			return (
				<div className="vehicle-member-type-cell">
					{image
						? <img loading="lazy" className="inventory-thumb" src={previewImageUrl(image)} alt="" />
						: <div className="image-placeholder inventory-image-placeholder"
							aria-label={t("exhibition.noPreview")} title={t("exhibition.noPreview")}>
							<ImageOff size={18} strokeWidth={1.7} aria-hidden="true" />
						</div>}
				</div>
			);
		}
		if (column === "inventoryNumber" && setMember) {
			return <span className="vehicle-member-inventory">
				<strong>{vehicle.inventoryNumber}</strong>
				{vehicle.vehicleNumber && <small>{vehicle.vehicleNumber}</small>}
			</span>;
		}
    if (column === "image") {
      const image = primaryImage(vehicle.images);
      return image
        ? <img loading="lazy" className="inventory-thumb" src={previewImageUrl(image)} alt="" />
        : <div className="image-placeholder inventory-image-placeholder"
          aria-label={t("exhibition.noPreview")} title={t("exhibition.noPreview")}>
          <ImageOff size={18} strokeWidth={1.7} aria-hidden="true" />
        </div>;
    }
    if (column === "name") {
      return (
        <button type="button" className="inventory-name-link" onClick={() => onOpenDetail(vehicle)}>
          {vehicleColumnText(vehicle, column, language, t)}
        </button>
      );
    }
    if (column === "exhibition") {
      if (!vehicle.exhibition && !vehicleExhibitionEligible(vehicle)) {
        return (
          <span
            className="inventory-exhibition-unavailable"
            aria-label={t("vehicles.exhibition.requiresDecoder")}
          >
            <CircleOff size={14} aria-hidden="true" />
            <span>{t("vehicles.exhibition.unavailable")}</span>
          </span>
        );
      }
      return (
        <label
          className={vehicle.exhibition ? "inventory-inline-switch active" : "inventory-inline-switch"}
          title={t("vehicles.exhibition.toggle")}
        >
          <input
            type="checkbox"
            checked={Boolean(vehicle.exhibition)}
            onChange={(event) => onToggleExhibition(vehicle, event.target.checked)}
            aria-label={t("vehicles.exhibition.toggle")}
          />
          <span aria-hidden="true" />
          <em>{vehicleColumnText(vehicle, column, language, t)}</em>
        </label>
      );
    }
    return vehicleColumnText(vehicle, column, language, t);
  };

  const vehicleRow = ({ key, vehicle, member }: Extract<InventoryRow, { kind: "vehicle" }>, rowIndex?: number) => (
    <tr
      key={key}
      data-inventory-row={rowIndex === undefined ? undefined : key}
      aria-rowindex={rowIndex}
      className={[
        selectedVehicleIDs.has(vehicle.id) ? "selected-row" : "",
        member ? "vehicle-set-child-row" : "",
        member === "last" ? "vehicle-set-child-row-last" : ""
      ].filter(Boolean).join(" ")}
    >
      <td className="select-cell">
        <label className="table-select-field" title={t("vehicles.report.selectVehicle")}>
          <AppChoiceInput
            type="checkbox"
            checked={selectedVehicleIDs.has(vehicle.id)}
            onChange={() => onToggleSelection(vehicle.id)}
            aria-label={`${vehicle.inventoryNumber} ${t("vehicles.report.selectVehicle")}`}
          />
        </label>
      </td>
			{columns.map((column) => (
				<td key={column} className={`vehicle-column-${column}`}>{cell(vehicle, column, member !== undefined)}</td>
			))}
      <td className="table-fill-cell" aria-hidden="true" />
      <td className="actions-cell">
        <div className="table-actions">
          {compactActions ? renderQuickMenu(vehicle) : <>
          <button type="button" className="icon-button" onClick={() => onOpenDetail(vehicle)} aria-label={t("exhibition.view")} title={t("exhibition.view")}>
            <Eye size={16} aria-hidden="true" />
          </button>
          {onOpenEdit ? (
            <button type="button" className="icon-button" onClick={() => onOpenEdit(vehicle)} aria-label={t("vehicles.edit")} title={t("vehicles.edit")}>
              <Pencil size={16} aria-hidden="true" />
            </button>
          ) : null}
          {onDelete ? (
            <button type="button" className="icon-button danger" onClick={() => onDelete(vehicle)} aria-label={t("vehicles.delete")} title={t("vehicles.delete")}>
              <Trash2 size={16} aria-hidden="true" />
            </button>
          ) : null}
          {renderQuickMenu(vehicle)}
          </>}
        </div>
      </td>
    </tr>
  );

  const renderRow = (row: InventoryRow, rowIndex?: number) => {
    if (row.kind === "vehicle") return vehicleRow(row, rowIndex);
    const { group } = row;
    return (
      <VehicleSetInventoryRow
        key={row.key}
        group={group}
        compactActions={compactActions}
        windowRow={rowIndex === undefined ? undefined : { key: row.key, index: rowIndex }}
        columns={columns}
        collapsed={!expandedSetIDs.has(group.id)}
        selectedVehicleIDs={selectedVehicleIDs}
        onToggleCollapsed={() => setExpandedSetIDs(current => {
          const next = new Set(current);
          if (next.has(group.id)) next.delete(group.id);
          else next.add(group.id);
          return next;
        })}
        onToggleSelection={ids => onToggleSetSelection?.(ids)}
        onOpen={id => onOpenSet?.(id)}
        onEdit={onEditSet}
        onDuplicate={onDuplicateSet}
      />
    );
  };

  const tableRef = useRef<HTMLTableElement>(null);
  useLayoutEffect(() => {
    const viewport = tableRef.current?.closest<HTMLElement>(".inventory-table-scroll-region");
    const workspace = viewport?.closest(".vehicle-inventory-workspace");
    const main = workspace?.closest("main");
    const pagination = workspace?.querySelector(".table-pagination");
    if (!viewport || !workspace || !main || !pagination) return;

    const update = () => {
      const tableBounds = viewport.getBoundingClientRect();
      // Measure from the start of the scrollable page so page scrolling does not change the limit.
      const tableTop = tableBounds.top - main.getBoundingClientRect().top + main.scrollTop;
      const afterTable = pagination.getBoundingClientRect().bottom - tableBounds.bottom;
      const bottomInset = Number.parseFloat(getComputedStyle(main).paddingBlockEnd) || 0;
      const available = main.clientHeight - tableTop - afterTable - bottomInset;
      viewport.style.setProperty("--operational-table-max-height", `${Math.max(128, Math.floor(available))}px`);
    };
    let frame = 0;
    const schedule = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(update);
    };
    const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(schedule);
    observer?.observe(main);
    observer?.observe(workspace);
    update();
    return () => {
      observer?.disconnect();
      cancelAnimationFrame(frame);
      viewport.style.removeProperty("--operational-table-max-height");
    };
  }, []);

  return (
    <>
      <p className="inventory-table-scroll-help" id={scrollHelpID}>{t("vehicles.table.scrollHelp")}</p>
    <OperationalTableScroll scrollKey={scrollKey} className="inventory-table-scroll-region"
      label={t("vehicles.table.scrollRegion")} description={scrollHelpID}>
      <table
        ref={tableRef}
        className={`inventory-table vehicle-inventory-table${compactActions ? " compact-row-actions" : ""}`}
        aria-rowcount={virtualized ? rows.length + 1 : undefined}
        style={{
          "--vehicle-data-column-count": Math.max(columns.length, 1),
          "--table-action-column-width": `${actionWidth}px`,
          "--vehicle-table-min-width": `${minimumWidth}px`
        } as CSSProperties}
      >
        <colgroup>
          <col className="select-cell" style={{ width: 64, minWidth: 64, maxWidth: 64 }} />
          {columns.map((column) => <col
            key={column}
            data-column={column}
            style={{ width: tableColumnWidth(
              columnLayout,
              column,
              vehicleTableColumnWidthDefinitions
            ) }}
          />)}
          <col className="table-fill-cell" style={{
            width: `max(0px, calc(100% - ${minimumWidth}px))`
          }} />
          <col className="actions-cell" style={{ width: actionWidth, minWidth: actionWidth, maxWidth: actionWidth }} />
        </colgroup>
        <thead>
          <tr aria-rowindex={virtualized ? 1 : undefined}>
            <th className="select-cell">
              <label className="table-select-field" title={t("vehicles.report.selectAll")}>
                <AppChoiceInput
                  type="checkbox"
                  checked={allVisibleSelected}
                  onChange={onToggleAllVisibleSelection}
                  aria-label={t("vehicles.report.selectAll")}
                  disabled={vehicles.length === 0}
                />
              </label>
            </th>
            {columns.map((column) => {
              const width = tableColumnWidth(
                columnLayout,
                column,
                vehicleTableColumnWidthDefinitions
              );
              const definition = vehicleTableColumnWidthDefinitions[column];
              const label = vehicleColumnLabel(column, t);
              return (
                <th key={column} className={`vehicle-column-${column}`}>
                  {header(column)}
                  {!columnWidthsLoading && onPreviewColumnWidth && onCommitColumnWidth
                    ? <TableColumnResizeHandle
                    label={t("common.resizeColumn", { label })}
                    width={width}
                    minWidth={definition.minWidth}
                    maxWidth={definition.maxWidth}
                    defaultWidth={definition.defaultWidth}
                    onPreview={(next) => onPreviewColumnWidth(column, next)}
                    onCommit={(next) => onCommitColumnWidth(column, next)}
                    /> : null}
                </th>
              );
            })}
            <th className="table-fill-cell" aria-hidden="true" />
            <th className="actions-cell"><span>{t("vehicles.actions")}</span></th>
          </tr>
        </thead>
        {virtualized ? (
          <VehicleInventoryWindow
            rowKeys={rowKeys}
            columnCount={columns.length + 3}
            renderRow={index => renderRow(rows[index], index + 2)}
          />
        ) : <tbody>{rows.map(row => renderRow(row))}</tbody>}
      </table>
    </OperationalTableScroll>
    </>
  );
}
