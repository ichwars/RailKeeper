import { Download, ExternalLink, Eye, FileText, Save, Trash2, Upload } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { api, captureSessionGuard, type VehicleSet, type VehicleSetAttachment } from "../../shared/api";
import { observeAction } from "../../shared/asyncAction";
import { useI18n } from "../../shared/i18n";
import { AppChoiceInput } from "../../shared/ui/AppChoiceInput";
import { AppSelect } from "../../shared/ui/AppSelect";
import { AttachmentPreviewDialog } from "./VehicleAttachmentPreview";
import { VehicleAttachmentDropZone } from "./VehicleAttachmentDropZone";
import { MediaDialog, VehicleMediaUploadDialog } from "./VehicleMediaDialogs";
import { VehicleWebDocuments } from "./VehicleWebDocuments";
import { useVehicleDocumentsController } from "./useVehicleDocumentsController";
import { useVehicleUploads } from "./useVehicleUploads";
import { attachmentAccept, attachmentCategories } from "./vehicleFiles";
import { formatFileSize } from "./vehicleFormat";

function SetAttachmentRow({ item, selected, onSelect, readonly, busy, onPreview, onSave, onDelete }: {
  item: VehicleSetAttachment;
  selected: boolean;
  onSelect: () => void;
  readonly: boolean;
  busy: boolean;
  onPreview: () => void;
  onSave: (category: string, description: string) => void;
  onDelete: () => void;
}) {
  const { t } = useI18n();
  const [category, setCategory] = useState(item.category ?? "");
  const [description, setDescription] = useState(item.description ?? "");
  const url = api.vehicleSetAttachmentDownloadUrl(item.vehicleSetId, item.id);

  return <article className="attachment-row">
    <div className="attachment-icon">
      <AppChoiceInput type="checkbox" checked={selected} disabled={busy} onChange={onSelect}
        aria-label={t("vehicles.bulkChoose", { name: item.originalName })} />
      <FileText size={18} aria-hidden="true" />
    </div>
    <div className="attachment-main">
      <strong>{item.originalName}</strong>
      <span>{item.category || t("vehicles.uploads.noCategory")} · {formatFileSize(item.sizeBytes)}</span>
      {readonly && item.description && <span>{item.description}</span>}
    </div>
    {!readonly && <div className="attachment-edit-row">
      <AppSelect value={category} onChange={event => setCategory(event.target.value)} disabled={busy}
        aria-label={t("vehicles.uploads.category")}>
        <option value="">{t("vehicles.uploads.noCategory")}</option>
        {attachmentCategories.map(value => <option key={value} value={value}>{value}</option>)}
      </AppSelect>
      <input value={description} onChange={event => setDescription(event.target.value)} disabled={busy}
        aria-label={t("vehicles.uploads.note")} placeholder={t("vehicles.uploads.note")} />
    </div>}
    <div className="attachment-actions">
      <button type="button" className="icon-button" onClick={onPreview}
        aria-label={t("vehicles.uploads.previewTitle", { name: item.originalName })}
        title={t("vehicles.uploads.preview")}><Eye size={16} /></button>
      <a className="icon-button" href={url} aria-label={t("vehicles.uploads.downloadAttachment")}
        title={t("vehicles.uploads.downloadAttachment")}><Download size={16} /></a>
      <a className="icon-button" href={`${url}?inline=true`} target="_blank" rel="noreferrer"
        aria-label={t("vehicles.uploads.openAttachment")} title={t("vehicles.uploads.openAttachment")}>
        <ExternalLink size={16} />
      </a>
      {!readonly && <>
        <button type="button" className="icon-button" onClick={() => onSave(category, description)}
          disabled={busy || (category === (item.category ?? "") && description === (item.description ?? ""))}
          aria-label={t("common.save")} title={t("common.save")}><Save size={16} /></button>
        <button type="button" className="icon-button danger" disabled={busy} onClick={onDelete}
          aria-label={t("vehicles.uploads.deleteAttachmentAria")} title={t("vehicles.uploads.deleteAttachmentAria")}>
          <Trash2 size={16} />
        </button>
      </>}
    </div>
  </article>;
}

export function VehicleSetAttachments({ setId, vehicleSet, readonly = false }: {
  setId: string; vehicleSet?: VehicleSet; readonly?: boolean;
}) {
  const { t } = useI18n();
  const [items, setItems] = useState<VehicleSetAttachment[]>([]);
  const [selected, setSelected] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [writing, setWriting] = useState(false);
  const [importing, setImporting] = useState(false);
  const [importMessage, setImportMessage] = useState("");
  const [deletion, setDeletion] = useState<VehicleSetAttachment[] | null>(null);
  const [uploading, setUploading] = useState(false);
  const [uploadMessage, setUploadMessage] = useState("");
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [dragging, setDragging] = useState(false);
  const [category, setCategory] = useState("");
  const [description, setDescription] = useState("");
  const [preview, setPreview] = useState<VehicleSetAttachment | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const active = useRef(false);
  const working = useRef(false);

  const busy = loading || writing || importing || uploading;
  const documents = useVehicleDocumentsController({
    selected: null, set: vehicleSet, setAttachments: items,
    importSetAttachment: item => setItems(current => [...current, item]),
    setSaving: setImporting, onMessage: setImportMessage, t
  });

  useEffect(() => {
    const controller = new AbortController();
    const currentSession = captureSessionGuard();
    setLoading(true);
    setError("");
    observeAction(api.vehicleSetAttachments(setId, controller.signal).then(
      entries => { if (!controller.signal.aborted && currentSession()) setItems(entries); },
      reason => { if (!controller.signal.aborted && currentSession()) setError(String(reason)); }
    ).finally(() => { if (!controller.signal.aborted && currentSession()) setLoading(false); }));
    return () => controller.abort();
  }, [setId, refresh]);

  useEffect(() => {
    active.current = true;
    return () => { active.current = false; };
  }, []);

  const run = (task: (isCurrent: () => boolean) => Promise<void>) => {
    if (readonly || busy || working.current) return;
    working.current = true;
    setWriting(true);
    setError("");
    const currentSession = captureSessionGuard();
    const isCurrent = () => active.current && currentSession();
    observeAction(task(isCurrent).catch((reason: unknown) => {
      if (isCurrent()) setError(reason instanceof Error ? reason.message : String(reason));
    }).finally(() => {
      working.current = false;
      if (isCurrent()) setWriting(false);
    }));
  };

  const reload = async (targetId: string) => {
    const currentSession = captureSessionGuard();
    const entries = await api.vehicleSetAttachments(targetId);
    if (active.current && currentSession()) setItems(entries);
  };
  const upload = useVehicleUploads({
    selected: vehicleSet ?? null, readonly, saving: busy, setSaving: setUploading,
    onMessage: setUploadMessage, onStatus: setUploadMessage,
    refreshSaved: reload, reload, uploadAttachment: api.uploadVehicleSetAttachment
  });
  const prepareUpload = (files: File[]) => upload.commands.prepare("attachment", files, { category, description });

  const chosen = items.filter(item => selected.includes(item.id));
  const canArchive = chosen.length > 0 && chosen.length <= 100
    && chosen.reduce((sum, item) => sum + item.sizeBytes, 0) <= 256 * 1024 * 1024;
  const confirmDeletion = () => {
    if (!deletion || busy) return;
    run(async isCurrent => {
      for (const item of deletion) {
        if (!isCurrent()) return;
        await api.deleteVehicleSetAttachment(setId, item.id, item.revision);
        if (isCurrent()) {
          setItems(current => current.filter(entry => entry.id !== item.id));
          setSelected(current => current.filter(id => id !== item.id));
        }
      }
    });
    setDeletion(null);
  };

  return <section className="upload-section vehicle-set-attachments" aria-label={t("vehicles.uploads.attachmentsTitle")}>
    <div className="upload-head">
      <div>
        <h3>{t("vehicles.uploads.attachmentsTitle")}</h3>
        <p>{t("vehicles.set.attachments.help")}</p>
      </div>
      {!readonly && <>
        <input ref={inputRef} type="file" multiple accept={attachmentAccept} className="visually-hidden"
          tabIndex={-1} aria-hidden="true" disabled={busy}
          onChange={event => {
            const files = Array.from(event.currentTarget.files ?? []);
            event.currentTarget.value = "";
            prepareUpload(files);
          }} />
        <button type="button" className="primary-button" disabled={busy} onClick={() => inputRef.current?.click()}>
          <Upload size={16} aria-hidden="true" />{t("vehicles.uploads.attachmentUpload")}
        </button>
      </>}
    </div>
    {!readonly && <VehicleAttachmentDropZone category={category} description={description}
      disabled={busy} dragging={dragging} onCategoryChange={setCategory} onDescriptionChange={setDescription}
      onDrag={event => {
        event.preventDefault();
        if (event.type !== "dragleave") setDragging(!busy);
        else if (!(event.relatedTarget instanceof Node) || !event.currentTarget.contains(event.relatedTarget)) setDragging(false);
      }}
      onDrop={event => {
        event.preventDefault();
        setDragging(false);
        prepareUpload(Array.from(event.dataTransfer.files));
      }} />}
    {!readonly && vehicleSet && <VehicleWebDocuments attachments={items}
      downloadAttachment={id => api.vehicleSetAttachmentDownloadUrl(setId, id)}
      disabled={loading} saving={busy} documentSearchLoading={documents.state.loading}
      documentSearchError={documents.state.error} documentSearchRan={documents.state.ran}
      foundDocuments={documents.state.documents} selectedDocuments={documents.state.selectedDocuments}
      onSearchDocuments={() => observeAction(documents.commands.search())}
      onImportDocument={documents.commands.importOne} onImportSelectedDocuments={documents.commands.importSelected}
      onToggleDocument={documents.commands.toggle} onToggleAllDocuments={documents.commands.toggleAll} />}
    {importMessage && <p className="form-message" role="status">{importMessage}</p>}
    {uploadMessage && <p className="form-message" role="status">{uploadMessage}</p>}
    {error && <div role="alert" className="form-message">
      {error} <button type="button" className="secondary-button" disabled={busy}
        onClick={() => setRefresh(current => current + 1)}>{t("common.refresh")}</button>
    </div>}
    {loading && <p role="status">{t("vehicles.set.loading")}</p>}
    {!loading && !error && !items.length && <p className="empty-state compact">{t("vehicles.uploads.attachmentsEmpty")}</p>}
    {chosen.length > 0 && <div className="table-actions attachment-bulk-actions">
      {canArchive
        ? <a className="secondary-button" href={api.vehicleSetAttachmentArchiveUrl(setId, chosen.map(item => item.id))}>
          {t("vehicles.set.attachments.archive", { count: chosen.length })}
        </a>
        : <span role="status">{t("vehicles.set.attachments.archiveLimit")}</span>}
      {!readonly && <button type="button" className="danger-button" disabled={busy}
        onClick={() => setDeletion(chosen)}>{t("vehicles.delete")}</button>}
    </div>}
    <div className="attachment-list">
      {items.map(item => <SetAttachmentRow key={`${item.id}:${item.revision ?? item.updatedAt}`} item={item}
        readonly={readonly} busy={busy} selected={selected.includes(item.id)}
        onSelect={() => setSelected(current => current.includes(item.id)
          ? current.filter(id => id !== item.id) : [...current, item.id])}
        onPreview={() => setPreview(item)}
        onSave={(nextCategory, nextDescription) => run(async isCurrent => {
          const updated = await api.updateVehicleSetAttachment(setId, item.id, {
            category: nextCategory, description: nextDescription, maintenanceId: "", expectedRevision: item.revision
          });
          if (isCurrent()) setItems(current => current.map(entry => entry.id === updated.id ? updated : entry));
        })}
        onDelete={() => setDeletion([item])} />)}
    </div>
    {upload.batch && <VehicleMediaUploadDialog batch={upload.batch} scope="set"
      onClose={upload.commands.close} onSkip={upload.commands.skip}
      onConfirm={() => observeAction(upload.commands.confirm())} />}
    {deletion && <MediaDialog title={t("vehicles.mediaDelete.title")} busy={busy} onClose={() => setDeletion(null)} actions={<>
      <button type="button" className="secondary-button" onClick={() => setDeletion(null)}>{t("common.cancel")}</button>
      <button type="button" className="danger-button" disabled={busy} onClick={confirmDeletion}>{t("vehicles.delete")}</button>
    </>}>
      <p><strong>{vehicleSet?.name}</strong></p>
      <p>{t("vehicles.set.uploads.independent")}</p>
      <ul className="vehicle-media-upload-items">
        {deletion.map(item => <li key={item.id}>{item.originalName}</li>)}
      </ul>
    </MediaDialog>}
    {preview && <AttachmentPreviewDialog attachment={preview}
      downloadUrl={api.vehicleSetAttachmentDownloadUrl(setId, preview.id)} onClose={() => setPreview(null)} />}
  </section>;
}
