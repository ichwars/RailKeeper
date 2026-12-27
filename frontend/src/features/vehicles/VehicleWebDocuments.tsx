import { Download, ExternalLink, Search } from "lucide-react";
import type { ArticleSearchDocument, VehicleAttachment } from "../../shared/api";
import { useI18n } from "../../shared/i18n";
import { AppChoiceInput } from "../../shared/ui/AppChoiceInput";
import { OperationalTableScroll } from "../../shared/ui/OperationalTableScroll";
import { webDocumentKey } from "./vehicleDocuments";

export function VehicleWebDocuments({
  attachments, downloadAttachment, disabled, saving, documentSearchLoading, documentSearchError,
  documentSearchRan, foundDocuments, selectedDocuments, onSearchDocuments, onImportDocument,
  onImportSelectedDocuments, onToggleDocument, onToggleAllDocuments
}: {
  attachments: ReadonlyArray<Pick<VehicleAttachment, "id" | "description">>;
  downloadAttachment: (id: string) => string;
  disabled: boolean;
  saving: boolean;
  documentSearchLoading: boolean;
  documentSearchError: string;
  documentSearchRan: boolean;
  foundDocuments: ArticleSearchDocument[];
  selectedDocuments: Record<string, boolean>;
  onSearchDocuments: () => void;
  onImportDocument: (document: ArticleSearchDocument) => void;
  onImportSelectedDocuments: () => void;
  onToggleDocument: (document: ArticleSearchDocument, index: number, checked: boolean) => void;
  onToggleAllDocuments: (checked: boolean) => void;
}) {
  const { t } = useI18n();
  const importedAttachmentForDocument = (document: ArticleSearchDocument) => attachments.find((attachment) => Boolean(document.url) && (attachment.description || "").includes(document.url));
  const selectableDocuments = foundDocuments.filter((document) => document.url && !importedAttachmentForDocument(document));
  const selectedDocumentCount = foundDocuments.filter((document, index) => document.url && !importedAttachmentForDocument(document) && selectedDocuments[webDocumentKey(document, index)]).length;
  const allDocumentsSelected = selectableDocuments.length > 0 && selectedDocumentCount === selectableDocuments.length;

  return (
    <section className="web-document-section">
      <div className="upload-head compact">
        <div>
          <h3>{t("vehicles.uploads.webDocumentsTitle")}</h3>
          <p>{t("vehicles.uploads.webDocumentsHelp")}</p>
        </div>
        <button type="button" className="secondary-button" onClick={onSearchDocuments} disabled={disabled || documentSearchLoading}>
          <Search size={15} aria-hidden="true" />
          {documentSearchLoading ? t("vehicles.uploads.webDocumentsSearching") : t("vehicles.uploads.webDocumentsSearch")}
        </button>
        {foundDocuments.length > 0 && (
          <button type="button" className="primary-button" onClick={onImportSelectedDocuments} disabled={disabled || saving || selectedDocumentCount === 0}>
            {t("vehicles.uploads.webDocumentsImportSelected", { count: selectedDocumentCount })}
          </button>
        )}
      </div>
      {documentSearchError && <p className="form-message">{documentSearchError}</p>}
      {documentSearchRan && !documentSearchLoading && foundDocuments.length === 0 && <p className="empty-state compact">{t("vehicles.uploads.webDocumentsEmpty")}</p>}
      {foundDocuments.length > 0 && <p className="source-note compact">{t("vehicles.uploads.webDocumentsFound", { count: foundDocuments.length })} · {t("vehicles.uploads.webDocumentsSelected", { count: selectedDocumentCount })}</p>}
      {foundDocuments.length > 0 && (
        <OperationalTableScroll className="compact-table web-document-table" label={t("vehicles.uploads.webDocumentsTitle")} pinActions>
          <table>
            <thead>
              <tr>
                <th className="select-column">
                  <AppChoiceInput
                    type="checkbox"
                    checked={allDocumentsSelected}
                    onChange={(event) => onToggleAllDocuments(event.target.checked)}
                    disabled={disabled || saving || selectableDocuments.length === 0}
                    aria-label={t("vehicles.uploads.webDocumentsSelectAll")}
                  />
                </th>
                <th>{t("vehicles.uploads.webDocument")}</th>
                <th>{t("vehicles.spareParts.kind")}</th>
                <th>{t("vehicles.articleSearch.source")}</th>
                <th>{t("vehicles.actions")}</th>
              </tr>
            </thead>
            <tbody>
              {foundDocuments.map((document, index) => {
                const importedAttachment = importedAttachmentForDocument(document);
                const downloadUrl = importedAttachment ? downloadAttachment(importedAttachment.id) : "";
                const documentKey = webDocumentKey(document, index);
                const canSelectDocument = Boolean(document.url) && !importedAttachment;
                return (
                  <tr key={`${document.url}-${index}`}>
                    <td className="select-column">
                      <AppChoiceInput
                        type="checkbox"
                        checked={Boolean(selectedDocuments[documentKey]) && canSelectDocument}
                        onChange={(event) => onToggleDocument(document, index, event.target.checked)}
                        disabled={disabled || saving || !canSelectDocument}
                        aria-label={t("vehicles.uploads.webDocumentSelect", { title: document.title || t("vehicles.uploads.webDocument") })}
                      />
                    </td>
                    <td><a href={document.url} target="_blank" rel="noreferrer"><ExternalLink size={14} /> {document.title}</a></td>
                    <td>{document.kind || "-"}</td>
                    <td>{document.source || "-"}</td>
                    <td>
                      {importedAttachment ? (
                        <div className="table-actions">
                          <a className="secondary-button" href={downloadUrl}>
                            <Download size={15} aria-hidden="true" />
                            {t("vehicles.uploads.webDocumentDownload")}
                          </a>
                          <a className="icon-button" href={`${downloadUrl}?inline=true`} target="_blank" rel="noreferrer" aria-label={t("vehicles.uploads.webDocumentOpen")} title={t("vehicles.uploads.webDocumentOpen")}>
                            <ExternalLink size={15} />
                          </a>
                        </div>
                      ) : (
                        <button type="button" className="secondary-button" onClick={() => onImportDocument(document)} disabled={disabled || saving}>
                          {t("vehicles.uploads.webDocumentImport")}
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </OperationalTableScroll>
      )}
    </section>
  );
}
