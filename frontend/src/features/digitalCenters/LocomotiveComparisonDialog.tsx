import { OperationalTableScroll } from "../../shared/ui/OperationalTableScroll";
import { useEffect, useRef, useState } from "react";
import { CheckCircle2, TriangleAlert, X } from "lucide-react";

import { useI18n, type Language } from "../../shared/i18n";
import { ImportReviewContext, ImportReviewStatus } from "../../shared/ImportReview";
import { AppCheckbox } from "../../shared/ui/AppCheckbox";
import { useModalDialogLayer } from "../../shared/ui/useModalDialogLayer";
import { ECoSStoredCVPanel } from "./ECoSStoredCVPanel";
import type {
  DigitalCenterWorkItem,
  DigitalCenterWriteConfirmation,
  DigitalCenterWriteField,
  DigitalCenterWriteOperation,
  DigitalCenterWritePreview
} from "./digitalCenterModel";
const reviewStates = { ok: "same", deviation: "changed", missing: "unclear", new: "new", conflict: "unclear" } as const;

export function LocomotiveComparisonDialog({
  item, canWrite, canAdopt, loading, preview, confirmation, error, onPreview, onConfirm,
  onCreateVehicle, onAssignVehicle, onClose, canReadCVs = false, onCVRead,
  preparingCVs = false, cvReadError = "", onCancelCVRead
}: {
  item: DigitalCenterWorkItem;
  canWrite: boolean;
  canAdopt: boolean;
  loading: boolean;
  preview: DigitalCenterWritePreview | null;
  confirmation: DigitalCenterWriteConfirmation | null;
  error: string;
  onPreview: (
    fields: DigitalCenterWriteField[], operation?: DigitalCenterWriteOperation
  ) => Promise<DigitalCenterWritePreview>;
  onConfirm: () => Promise<DigitalCenterWriteConfirmation>;
  onCreateVehicle: () => void;
  onAssignVehicle: () => void;
  onClose: () => void;
  canReadCVs?: boolean;
  onCVRead?: (item: DigitalCenterWorkItem) => void;
  preparingCVs?: boolean;
  cvReadError?: string;
  onCancelCVRead?: () => void;
}) {
  const { t, language } = useI18n();
  const [confirmed, setConfirmed] = useState(false);
  const [cvBusy, setCVBusy] = useState(false);
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const { anchorRef, layerRef, onKeyDown } = useModalDialogLayer(onClose, closeButtonRef);
  const rows = comparisonRows(item, t);
  const changedFields = rows.filter((row) => row.current !== row.desired).map((row) => row.field);
  const unassigned = item.vehicleId.trim() === "";
  const adoptable = unassigned && /^\d+$/.test(item.centerObjectId.trim());
  const missingInCenter = !unassigned && item.compareStatus === "missing" && item.stationStatus === "missing";
  const backup = item.center.cvRead?.source === "backup";
  const grantValid = Boolean(preview?.token.trim()) && validExpiry(preview?.expiresAt);
  const verified = confirmation?.result === "verified" && confirmation.applied && confirmation.verified;
	const resultTone = verified ? "verified" : confirmation?.result === "unknown" ? "warning" : "error";

  useEffect(() => setConfirmed(false), [preview?.token]);
  useEffect(() => {
    if (confirmation) closeButtonRef.current?.focus();
  }, [confirmation]);

  return (
    <>
      <span ref={anchorRef} aria-hidden="true" />
      <div ref={layerRef} className="digital-comparison-layer" role="dialog" aria-modal="true"
        aria-label={t("digitalCenters.dialog.label", { name: item.name })} onKeyDown={onKeyDown}>
        <section className="digital-comparison-dialog">
          <header><div><p className="eyebrow">{t("digitalCenters.dialog.eyebrow")}</p><h2>{item.name}</h2>
            <ImportReviewStatus state={reviewStates[item.compareStatus]} /></div>
            <button ref={closeButtonRef} type="button" className="digital-center-icon-button"
              aria-label={t("digitalCenters.dialog.closeComparison")} onClick={onClose}>
              <X size={19} aria-hidden="true" />
            </button></header>

          {!preview && <>
            <ImportReviewContext source={`${t("digitalCenters.dialog.station")}: ${item.center.name ?? item.name}`}
              target={`RailKeeper: ${item.railkeeper.name || item.name}`} effect={t("importReview.effect.compare")} />
            <ComparisonTable rows={rows} t={t} />
          </>}
          {!preview && canReadCVs && item.stationStatus !== "missing" && onCVRead &&
            <ECoSStoredCVPanel key={item.id} item={item} onChange={onCVRead} onBusy={setCVBusy}
              externalReading={preparingCVs} externalError={cvReadError} onCancelRead={onCancelCVRead} />}
          {preview && <WritePreview preview={preview} t={t} language={language} />}
          {error && <p className="digital-write-result error" role="alert"
            aria-label={t("digitalCenters.error.write")}>
            <TriangleAlert size={17} aria-hidden="true" />{error}
          </p>}
          {confirmation && <section className={`digital-write-result ${resultTone}`}>
            {verified ? <CheckCircle2 size={17} aria-hidden="true" /> :
              <TriangleAlert size={17} aria-hidden="true" />}
            <span><strong>{verified ? t("digitalCenters.write.verified") : resultLabel(confirmation, t)}</strong>
			  <small>{confirmation.message}</small>
			  {confirmation.verifiedValues && <small>{t("digitalCenters.write.actualValues", {
				name: confirmation.verifiedValues.name ?? "–",
				address: confirmation.verifiedValues.address ?? "–",
				protocol: confirmation.verifiedValues.protocol ?? "–"
			  })}</small>}
			  {confirmation.liveMonitor.wasRunning && !confirmation.liveMonitor.restarted &&
				<small className="digital-write-restart-warning">
				  {t("digitalCenters.write.liveRestartFailed")}
				</small>}
			</span>
		  </section>}

          {preview && !confirmation && <AppCheckbox className="digital-write-confirmation"
            label={t("digitalCenters.write.consent")} checked={confirmed}
            onChange={(event) => setConfirmed(event.target.checked)} />}

          <footer>
            {!preview && canAdopt && adoptable && <>
              <button type="button" className="digital-center-button digital-center-button-primary"
                disabled={cvBusy || preparingCVs || loading} onClick={onCreateVehicle}>
                {t("digitalCenters.assignment.create")}
              </button>
              <button type="button" className="digital-center-button"
                disabled={cvBusy || preparingCVs || loading} onClick={onAssignVehicle}>
                {t("digitalCenters.assignment.open")}
              </button>
            </>}
            {!preview && missingInCenter && <button type="button"
              className="digital-center-button digital-center-button-primary"
              disabled={!canWrite || loading}
              onClick={() => void onPreview(["name", "address", "protocol"], "create")
                .catch(() => undefined)}>
              {t("digitalCenters.write.createInEcos")}
            </button>}
            {!preview && !backup && !unassigned && !missingInCenter && <button type="button" className="digital-center-button"
              disabled={!canWrite || loading || cvBusy || preparingCVs || changedFields.length === 0}
              onClick={() => void onPreview(changedFields).catch(() => undefined)}>
              {t("digitalCenters.write.createPreview")}
            </button>}
            {preview && !confirmation && <button type="button" className="digital-center-button"
              disabled={!confirmed || !grantValid || loading}
              title={!grantValid ? t("digitalCenters.write.grantInvalid") : undefined}
              onClick={() => void onConfirm().catch(() => undefined)}>
			  {loading ? t("digitalCenters.write.inProgress") : t("digitalCenters.write.confirm")}</button>}
            <button type="button" className="digital-center-button" onClick={onClose}>
              {t("digitalCenters.common.close")}</button>
          </footer>
          {!canWrite && !backup && <p className="digital-write-unavailable">
            {t("digitalCenters.write.unsupported")}
          </p>}
          {canWrite && unassigned && <p className="digital-write-unavailable">
            {t("digitalCenters.write.unassigned")}
          </p>}
          {canWrite && missingInCenter && <p className="digital-write-unavailable">
            {t("digitalCenters.write.missingInEcos")}
          </p>}
        </section>
      </div>
    </>
  );
}

type ComparisonRow = {
  label: string;
  field: DigitalCenterWriteField;
  current: string | number;
  desired: string | number;
};

function ComparisonTable({ rows, t }: { rows: ComparisonRow[]; t: Translate }) {
  return <OperationalTableScroll label={t("digitalCenters.dialog.field")}><table><thead><tr><th>{t("digitalCenters.dialog.field")}</th>
    <th>{t("digitalCenters.dialog.station")}</th><th>RailKeeper</th></tr></thead>
    <tbody>{rows.map((row) => <tr key={row.field}><th>{row.label}</th>
      <td title={String(row.current)}>{row.current}</td>
      <td title={String(row.desired)}>{row.desired}</td></tr>)}</tbody></table></OperationalTableScroll>;
}

function WritePreview({ preview, t, language }: {
  preview: DigitalCenterWritePreview; t: Translate; language: Language;
}) {
  return <section className="digital-write-preview" aria-label={t("digitalCenters.write.preview")}>
    <p><strong>{t("digitalCenters.write.direction")}</strong>
      <span>{t("digitalCenters.write.directionValue")}</span></p>
    <OperationalTableScroll label={t("digitalCenters.dialog.field")}><table><thead><tr><th>{t("digitalCenters.dialog.field")}</th>
      <th>{t("digitalCenters.write.current")}</th><th>{t("digitalCenters.write.desired")}</th></tr></thead>
      <tbody>{preview.changes.map((change) => <tr key={change.field}>
        <th>{fieldLabel(change.field, t)}</th><td>{change.current || "–"}</td><td>{change.desired}</td>
      </tr>)}</tbody></table></OperationalTableScroll>
    <small>{t("digitalCenters.write.grantUntil", { value: formatDateTime(preview.expiresAt, language) })}</small>
  </section>;
}

function comparisonRows(item: DigitalCenterWorkItem, t: Translate): ComparisonRow[] {
  return [
    { label: t("digitalCenters.field.name"), field: "name", current: item.center.name ?? "–",
      desired: item.railkeeper.name ?? "–" },
    { label: t("digitalCenters.field.address"), field: "address", current: item.center.decoderAddress ?? "–",
      desired: item.railkeeper.decoderAddress ?? "–" },
    { label: t("digitalCenters.field.protocol"), field: "protocol", current: item.center.protocol ?? "–",
      desired: item.railkeeper.protocol ?? "–" }
  ];
}

function validExpiry(value?: string) {
  if (!value) return false;
  const expiresAt = Date.parse(value);
  return Number.isFinite(expiresAt) && expiresAt > Date.now();
}

function fieldLabel(field: DigitalCenterWriteField, t: Translate) {
  return t(`digitalCenters.field.${field}`);
}

function resultLabel(confirmation: DigitalCenterWriteConfirmation, t: Translate) {
  if (confirmation.result === "verification_failed") return t("digitalCenters.write.verificationFailed");
  if (confirmation.result === "unknown") return t("digitalCenters.write.unknown");
  return t("digitalCenters.write.failed");
}

function formatDateTime(value: string, language: Language) {
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? value : parsed.toLocaleString(language === "de" ? "de-DE" : "en-GB");
}

type Translate = (key: string, values?: Record<string, string | number>) => string;
