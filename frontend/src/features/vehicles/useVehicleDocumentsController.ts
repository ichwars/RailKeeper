import { useEffect, useRef, useState } from "react";

import { observeAction } from "../../shared/asyncAction";
import { api, captureSessionGuard, type ArticleSearchDocument, type Vehicle, type VehicleSet, type VehicleSetAttachment, type VehicleAttachmentImportInput } from "../../shared/api";
import { categoryForWebDocument, uniqueWebDocuments, webDocumentKey } from "./vehicleDocuments";
import { vehicleToForm } from "./vehicleTransforms";
import {
  articleSearchEnabled,
  articleSearchSources,
  hasArticleSearchCriteria,
  sanitizeArticleSearchResponse,
  vehicleFieldsForSearch
} from "./vehicleViewModel";

type Translate = (key: string, values?: Record<string, string | number>) => string;

type UseVehicleDocumentsControllerOptions = {
  selected: Vehicle | null;
  set?: VehicleSet;
  setAttachments?: VehicleSetAttachment[];
  importSetAttachment?: (attachment: VehicleSetAttachment) => void;
  setSaving: (saving: boolean) => void;
  onMessage: (message: string) => void;
  refreshSelectedVehicle?: (vehicleId?: string) => Promise<void>;
  t: Translate;
};

export function useVehicleDocumentsController({
  selected, set, setAttachments, importSetAttachment,
  setSaving,
  onMessage,
  refreshSelectedVehicle,
  t
}: UseVehicleDocumentsControllerOptions) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [ran, setRan] = useState(false);
  const [documents, setDocuments] = useState<ArticleSearchDocument[]>([]);
  const [selectedDocuments, setSelectedDocuments] = useState<Record<string, boolean>>({});

  const targetId = set?.id ?? selected?.id;
  const scope = useRef({ generation: 0 });
  const importing = useRef(false);
  useEffect(() => {
    const token = scope.current;
    return () => { token.generation++; };
  }, [targetId]);

  const captureScope = () => {
    const token = scope.current;
    const generation = token.generation;
    const validSession = captureSessionGuard();
    return () => generation === token.generation && validSession();
  };

  const reset = () => {
    setLoading(false);
    setError("");
    setRan(false);
    setDocuments([]);
    setSelectedDocuments({});
  };

  const search = async () => {
    if (!targetId) return;
    if (!articleSearchEnabled()) {
      setError("Die Artikeldaten-Websuche ist in den Einstellungen deaktiviert.");
      setRan(true);
      return;
    }
    const searchForm = selected ? vehicleToForm(selected) : set;
    if (!searchForm || !hasArticleSearchCriteria(searchForm)) {
      setError(t("vehicles.articleSearch.missingInput"));
      setRan(true);
      return;
    }
    const isCurrent = captureScope();
    setLoading(true);
    setError("");
    setRan(true);
    setDocuments([]);
    setSelectedDocuments({});
    try {
      const response = sanitizeArticleSearchResponse(await api.articleSearch({
        manufacturer: searchForm.manufacturer,
        articleNumber: searchForm.articleNumber,
        name: searchForm.name,
        gauge: searchForm.gauge,
        searchSources: articleSearchSources(),
        fields: vehicleFieldsForSearch(searchForm)
      }));
      if (isCurrent()) setDocuments(uniqueWebDocuments(response.results.flatMap((result) => result.documents || [])));
    } catch (searchError) {
      if (isCurrent()) setError(searchError instanceof Error ? searchError.message : String(searchError));
    } finally {
      if (isCurrent()) setLoading(false);
    }
  };

  const importDocuments = (requestedDocuments: ArticleSearchDocument[]) => {
    if (!targetId || importing.current) return;
    const existing = (setAttachments ?? selected?.attachments ?? []).map(attachment => attachment.description || "");
    const importable = requestedDocuments.filter(document => document.url && !existing.some(note => note.includes(document.url)));
    if (!importable.length) return;
    const isCurrent = captureScope();
    importing.current = true;
    setSaving(true);
    onMessage("");
    observeAction((async () => {
      try {
        for (const document of importable) {
          if (!isCurrent()) return;
          const input: VehicleAttachmentImportInput = {
            url: document.url,
            title: document.title || t("vehicles.uploads.webDocument"),
            description: `Quelle: ${document.source || document.url}\n${document.url}`,
            category: categoryForWebDocument(document),
            maintenanceId: ""
          };
          if (set) {
            const attachment = await api.importVehicleSetAttachmentFromUrl(targetId, input);
            if (isCurrent()) importSetAttachment?.(attachment);
          } else {
            await api.importVehicleAttachmentFromUrl(targetId, input);
          }
        }
        if (!isCurrent()) return;
        if (!set) await refreshSelectedVehicle?.(targetId);
        if (!isCurrent()) return;
        setSelectedDocuments({});
        onMessage(t(importable.length === 1 ? "vehicles.uploads.webDocumentImported"
          : "vehicles.uploads.webDocumentsImported", { count: importable.length }));
      } catch (reason) {
        if (isCurrent()) onMessage(reason instanceof Error ? reason.message : String(reason));
      } finally {
        importing.current = false;
        if (isCurrent()) setSaving(false);
      }
    })());
  };

  const toggle = (document: ArticleSearchDocument, index: number, checked: boolean) => {
    const key = webDocumentKey(document, index);
    setSelectedDocuments((current) => {
      const next = { ...current };
      if (checked) next[key] = true;
      else delete next[key];
      return next;
    });
  };

  const toggleAll = (checked: boolean) => {
    if (!checked) {
      setSelectedDocuments({});
      return;
    }
    const existingDescriptions = new Set(
      (setAttachments ?? selected?.attachments ?? []).map((attachment) => attachment.description || "")
    );
    setSelectedDocuments(Object.fromEntries(documents.flatMap((document, index) => {
      const alreadyImported = document.url && Array.from(existingDescriptions)
        .some((description) => description.includes(document.url));
      if (!document.url || alreadyImported) return [];
      return [[webDocumentKey(document, index), true]];
    })));
  };

  const importSelected = () => {
    importDocuments(documents.filter(
      (document, index) => selectedDocuments[webDocumentKey(document, index)]
    ));
  };

  return {
    state: { loading, error, ran, documents, selectedDocuments },
    commands: {
      reset,
      search,
      importOne: (document: ArticleSearchDocument) => importDocuments([document]),
      importSelected,
      toggle,
      toggleAll
    }
  };
}
