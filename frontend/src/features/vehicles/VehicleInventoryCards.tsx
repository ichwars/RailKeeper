import { Copy, Eye, Layers3, Pencil, Trash2 } from "lucide-react";
import type { ReactNode } from "react";
import type { Vehicle } from "../../shared/api";
import { useI18n } from "../../shared/i18n";
import type { VehicleInventoryGroup } from "./vehicleSetGroups";
import { previewImageUrl, primaryImage } from "./vehicleTransforms";

export function VehicleInventoryCards({
  groups, onOpenDetail, onOpenEdit, onDelete, onOpenSet, onEditSet, onDuplicateSet, renderQuickMenu
}: {
  groups: readonly VehicleInventoryGroup[];
  onOpenDetail: (vehicle: Vehicle) => void;
  onOpenEdit: (vehicle: Vehicle) => void;
  onDelete: (vehicle: Vehicle) => void;
  onOpenSet: (setId: string) => void;
  onEditSet?: (setId: string) => void;
  onDuplicateSet?: (setId: string) => void;
  renderQuickMenu: (vehicle: Vehicle) => ReactNode;
}) {
  const { t } = useI18n();
  return (
    <div className="inventory-card-grid">
      {groups.map((group) => {
        if (group.kind === "set") {
          const imageUrl = previewImageUrl(group.set.mainImage);
          return (
            <article key={group.id} className="inventory-card inventory-set-card">
              <div className="inventory-card-media">
                {imageUrl ? (
                  <img loading="lazy" src={imageUrl} alt="" />
                ) : (
                  <span className="image-placeholder">{t("exhibition.noPreview")}</span>
                )}
                <div className="inventory-set-card-head">
                  <span className="vehicle-type-badge set"><Layers3 size={15} />{t("vehicles.set.type")}</span>
                  <span className="inventory-card-gauge">{group.set.gauge || "-"}</span>
                </div>
              </div>
              <div className="inventory-card-body">
                <div className="inventory-card-title">
                  <div>
                    <strong>{group.set.inventoryNumber}</strong>
                    <span>{group.set.manufacturer || "-"}</span>
                  </div>
                </div>
                <h3>{group.set.name}</h3>
                <dl>
                  <div><dt>{t("importExport.review.article")}</dt>
                    <dd>{group.set.articleNumber || "-"}</dd></div>
                  <div><dt>{t("vehicles.set.members")}</dt>
                    <dd>{t("vehicles.set.visibleOfTotal", {
                      visible: group.visibleMemberCount,
                      total: group.totalMemberCount
                    })}</dd></div>
                </dl>
                <div className="inventory-card-actions">
                  <button type="button" className="icon-button" onClick={() => onOpenSet(group.id)}
                    aria-label={t("vehicles.set.viewTitle")}><Eye size={16} /></button>
                  {onEditSet && <button type="button" className="icon-button" onClick={() => onEditSet(group.id)}
                    aria-label={`${t("vehicles.set.type")} ${t("common.edit")}`}><Pencil size={16} /></button>}
                  {onDuplicateSet && <button type="button" className="icon-button" onClick={() => onDuplicateSet(group.id)}
                    aria-label={`${t("vehicles.set.type")} ${t("common.duplicate")}`}><Copy size={16} /></button>}
                </div>
              </div>
            </article>
          );
        }
        const vehicle = group.vehicle;
        const image = primaryImage(vehicle.images);
        return (
          <article key={vehicle.id} className="inventory-card">
            <button type="button" className="inventory-card-media" onClick={() => onOpenDetail(vehicle)} aria-label={`${vehicle.inventoryNumber} ${t("vehicles.view")}`}>
              {image ? (
                <img loading="lazy" src={previewImageUrl(image)} alt="" />
              ) : (
                <span className="image-placeholder">{t("exhibition.noPreview")}</span>
              )}
            </button>
            <div className="inventory-card-body">
              <div className="inventory-card-title">
                <div>
                  <strong>{vehicle.inventoryNumber}</strong>
                  <span>{vehicle.manufacturer || "-"}</span>
                </div>
                <span className="inventory-card-gauge">{vehicle.gauge || "-"}</span>
              </div>
              <h3>{vehicle.name}</h3>
              <dl>
                <div>
                  <dt>{t("importExport.review.article")}</dt>
                  <dd>{vehicle.articleNumber || "-"}</dd>
                </div>
                <div>
                  <dt>Epoche</dt>
                  <dd>{vehicle.epoch || "-"}</dd>
                </div>
                <div>
                  <dt>Kategorie</dt>
                  <dd>{vehicle.category || "-"}</dd>
                </div>
              </dl>
              <div className="inventory-card-actions">
                <button type="button" className="icon-button" onClick={() => onOpenDetail(vehicle)} aria-label={t("exhibition.view")} title={t("exhibition.view")}>
                  <Eye size={16} />
                </button>
                <button type="button" className="icon-button" onClick={() => onOpenEdit(vehicle)} aria-label={t("vehicles.edit")} title={t("vehicles.edit")}>
                  <Pencil size={16} />
                </button>
                <button type="button" className="icon-button danger" onClick={() => onDelete(vehicle)} aria-label={t("vehicles.delete")} title={t("vehicles.delete")}>
                  <Trash2 size={16} />
                </button>
                {renderQuickMenu(vehicle)}
              </div>
            </div>
          </article>
        );
      })}
    </div>
  );
}
