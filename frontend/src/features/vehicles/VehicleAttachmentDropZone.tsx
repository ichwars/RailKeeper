import type { DragEvent } from "react";
import { useI18n } from "../../shared/i18n";
import { AppSelect } from "../../shared/ui/AppSelect";
import { attachmentCategories } from "./vehicleFiles";

export function VehicleAttachmentDropZone({ dragging, disabled, category, description, onDrag, onDrop,
  onCategoryChange, onDescriptionChange }: {
  dragging: boolean;
  disabled: boolean;
  category: string;
  description: string;
  onDrag: (event: DragEvent<HTMLElement>) => void;
  onDrop: (event: DragEvent<HTMLElement>) => void;
  onCategoryChange: (value: string) => void;
  onDescriptionChange: (value: string) => void;
}) {
  const { t } = useI18n();
  return (
    <section
      className={`attachment-upload-zone ${dragging ? "active" : ""}`}
      onDragEnter={onDrag}
      onDragOver={onDrag}
      onDragLeave={onDrag}
      onDrop={onDrop}
      aria-label={t("vehicles.uploads.dropAria")}
    >
      <div>
        <strong>{t("vehicles.uploads.dropTitle")}</strong>
        <span>{t("vehicles.uploads.dropHelp")}</span>
      </div>
      <div className="attachment-upload-fields">
        <AppSelect aria-label={t("vehicles.uploads.category")} value={category} onChange={(event) => onCategoryChange(event.target.value)} disabled={disabled}>
          <option value="">{t("vehicles.uploads.autoCategory")}</option>
          {attachmentCategories.map((category) => (
            <option key={category} value={category}>{category}</option>
          ))}
        </AppSelect>
        <input
          value={description}
          onChange={(event) => onDescriptionChange(event.target.value)}
          disabled={disabled}
          aria-label={t("vehicles.uploads.notePlaceholder")}
          placeholder={t("vehicles.uploads.notePlaceholder")}
        />
      </div>
    </section>
  );
}
