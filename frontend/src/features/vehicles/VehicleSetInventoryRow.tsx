import { TableRowActions, TableRowMenuItem } from "../../shared/ui/TableRowActions";
import { AppChoiceInput } from "../../shared/ui/AppChoiceInput";
import { useEffect, useRef } from "react";
import { ChevronDown, ChevronUp, Copy, Eye, ImageOff, Pencil } from "lucide-react";

import { useI18n } from "../../shared/i18n";
import type { VehicleInventorySetGroup } from "./vehicleSetGroups";
import type { VehicleTableColumn } from "./vehicleTableColumns";

type VehicleSetInventoryRowProps = {
	group: VehicleInventorySetGroup;
	compactActions?: boolean;
	windowRow?: { key: string; index: number };
	columns: readonly VehicleTableColumn[];
	collapsed: boolean;
	selectedVehicleIDs: ReadonlySet<string>;
	onToggleCollapsed: () => void;
	onToggleSelection: (vehicleIDs: string[]) => void;
	onOpen: (setId: string) => void;
	onEdit?: (setId: string) => void;
	onDuplicate?: (setId: string) => void;
};

const sharedSetColumns = new Set<VehicleTableColumn>([
	"manufacturer", "articleNumber", "name", "gauge", "epoch", "railwayCompany", "category", "gattung",
	"ean", "productionPeriod", "listPrice", "acquisitionType", "acquiredFrom", "purchasePrice", "purchaseDate",
	"storageLocation", "condition", "packaging"
]);

export function VehicleSetInventoryRow({
	group,
	compactActions = false,
	windowRow,
	columns,
	collapsed,
	selectedVehicleIDs,
	onToggleCollapsed,
	onToggleSelection,
	onOpen,
	onEdit,
	onDuplicate
}: VehicleSetInventoryRowProps) {
	const { t } = useI18n();
	const checkboxRef = useRef<HTMLInputElement | null>(null);
	const memberIDs = group.members.map((member) => member.id);
	const selectedCount = memberIDs.filter((id) => selectedVehicleIDs.has(id)).length;
	const setPreviewImage = group.set.mainImage;

	useEffect(() => {
		if (checkboxRef.current) {
			checkboxRef.current.indeterminate = selectedCount > 0 && selectedCount < memberIDs.length;
		}
	}, [memberIDs.length, selectedCount]);

	const cell = (column: VehicleTableColumn) => {
		if (column === "type" || column === "image") {
			return (
				<div className="vehicle-set-type-cell">
					{setPreviewImage
						? <img loading="lazy" className="inventory-thumb" src={setPreviewImage.thumbnailUrl || setPreviewImage.url} alt="" />
						: <div className="image-placeholder inventory-image-placeholder"
							aria-label={t("exhibition.noPreview")} title={t("exhibition.noPreview")}>
							<ImageOff size={18} strokeWidth={1.7} aria-hidden="true" />
						</div>}
				</div>
			);
		}
		if (column === "inventoryNumber") return <strong>{group.set.inventoryNumber}</strong>;
		if (column === "name") {
			return (
				<div className="vehicle-set-name-cell">
					<button type="button" className="inventory-name-link" onClick={() => onOpen(group.id)}>{group.set.name}</button>
					<small>{t("vehicles.set.memberCount", { count: group.totalMemberCount })}
						{group.visibleMemberCount !== group.totalMemberCount
							? ` · ${t("vehicles.set.visibleCount", { count: group.visibleMemberCount })}` : ""}</small>
					{(group.set.purchaseDate || group.set.purchasePrice) && (
						<small>{[group.set.purchaseDate, group.set.purchasePrice].filter(Boolean).join(" · ")}</small>
					)}
				</div>
			);
		}
		if (column === "category" || column === "gattung") {
			const values = [...new Set(group.members.map((member) => member[column]).filter(Boolean))];
			if (values.length > 1) return t("vehicles.set.mixed");
			return values[0] || "–";
		}
		if (sharedSetColumns.has(column)) {
			const setValue = (group.set as unknown as Record<string, unknown>)[column];
			const memberValue = (group.members[0] as unknown as Record<string, unknown> | undefined)?.[column];
			const value = setValue ?? memberValue;
			return typeof value === "string" || typeof value === "number" ? String(value) || "–" : "–";
		}
		return null;
	};

	const actions = [{ label: t("exhibition.view"), icon: Eye, run: () => onOpen(group.id) }];
	if (onEdit) actions.push({ label: t("common.edit"), icon: Pencil, run: () => onEdit(group.id) });
	if (onDuplicate) actions.push({ label: t("common.duplicate"), icon: Copy, run: () => onDuplicate(group.id) });

	const controls = (
		<div className="table-actions" role={compactActions ? "presentation" : undefined}>
			{actions.map(({ label, icon: Icon, run }) => compactActions
				? <TableRowMenuItem key={label} icon={Icon} onClick={run}>{label}</TableRowMenuItem>
				: <button key={label} type="button" className="icon-button" onClick={run} aria-label={label}>
					<Icon size={16} aria-hidden="true" />
				</button>)}
		</div>
	);

	return (
		<tr className="vehicle-set-inventory-row" data-inventory-row={windowRow?.key} aria-rowindex={windowRow?.index}>
			<td className="select-cell">
				<label className="table-select-field" title={t("vehicles.report.selectVehicle")}>
					<AppChoiceInput ref={checkboxRef} type="checkbox" checked={memberIDs.length > 0 && selectedCount === memberIDs.length}
						onChange={() => onToggleSelection(memberIDs)}
						aria-label={`${group.set.inventoryNumber} ${t("vehicles.report.selectVehicle")}`} />
				</label>
				<button type="button" className="icon-button vehicle-set-hierarchy-toggle" onClick={onToggleCollapsed}
					aria-expanded={!collapsed} aria-label={collapsed ? t("vehicles.set.expand") : t("vehicles.set.collapse")}>
					{collapsed ? <ChevronDown size={15} /> : <ChevronUp size={15} />}
				</button>
			</td>
			{columns.map((column) => (
				<td key={column} className={`vehicle-column-${column}`}>{cell(column)}</td>
			))}
			<td className="table-fill-cell" aria-hidden="true" />
			<td className="actions-cell">
				{compactActions ? <TableRowActions label={t("vehicles.quickMenu")} menu>{controls}</TableRowActions> : controls}
			</td>
		</tr>
	);
}
