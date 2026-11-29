import { useEffect, useEffectEvent, useRef, useState, useSyncExternalStore } from "react";

import {
  api,
  type ArticleSearchSparePart,
  type Vehicle,
  type VehicleAttachment,
  type VehicleSparePart,
  type VehicleSparePartInput
} from "../../shared/api";
import {
  externalSparePartLookupsAllowed, observeSparePartLookupPreferences
} from "../../shared/articleSearch/articleSearchPreferences";
import {
  sparePartResultKey,
  strictCleanSparePartDescription,
  type SparePartSortDirection,
  type SparePartSortKey
} from "./VehicleSparePartsTab";
import type { AttachmentEditState } from "./vehicleTransforms";
import {
  sparePartImportKey,
  sparePartLookupCandidates,
  sparePartLookupMode,
  sparePartSearchSourcesForLookup,
  visibleSparePartUrl
} from "./vehicleSpareParts";
import {
  articleSearchSources,
  emptySparePartForm
} from "./vehicleViewModel";
import {
  buildSparePartImportPlan, requestSparePartLookup, searchLinkedSparePartStatuses, searchStoredSpareParts
} from "./vehicleSparePartSearch";

type Translate = (key: string, values?: Record<string, string | number>) => string;

type UseVehicleSparePartsControllerOptions = {
  selected: Vehicle | null;
  active: boolean;
  attachmentEdits: AttachmentEditState;
  setSaving: (saving: boolean) => void;
  onMessage: (message: string) => void;
  onOpenSpareParts: () => void;
  refreshSelectedVehicle: (vehicleId?: string) => Promise<void>;
  t: Translate;
};

export function useVehicleSparePartsController({
  selected,
  active,
  attachmentEdits,
  setSaving,
  onMessage,
  onOpenSpareParts,
  refreshSelectedVehicle,
  t
}: UseVehicleSparePartsControllerOptions) {
  const [form, setForm] = useState<VehicleSparePartInput>(emptySparePartForm);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [searchLoading, setSearchLoading] = useState(false);
  const [searchError, setSearchError] = useState("");
  const [searchRan, setSearchRan] = useState(false);
  const [foundParts, setFoundParts] = useState<ArticleSearchSparePart[]>([]);
  const [selectedFoundParts, setSelectedFoundParts] = useState<Record<string, boolean>>({});
  const [sort, setSort] = useState<{ key: SparePartSortKey; direction: SparePartSortDirection }>({
    key: "articleNumber",
    direction: "asc"
  });
  const [lookupLoadingId, setLookupLoadingId] = useState("");
  const [lookupErrors, setLookupErrors] = useState<Record<string, string>>({});
  const [lookupResults, setLookupResults] = useState<Record<string, ArticleSearchSparePart[]>>({});
  const [statusLoading, setStatusLoading] = useState<Record<string, boolean>>({});
  const [statuses, setStatuses] = useState<Record<string, ArticleSearchSparePart>>({});
  const [importAllLoading, setImportAllLoading] = useState(false);
  const statusCheckKeyRef = useRef("");

  const lookupScope = useRef<AbortController | null>(null);
  const lookupsAllowed = useSyncExternalStore(observeSparePartLookupPreferences, externalSparePartLookupsAllowed);

  function startLookup() {
    if (!externalSparePartLookupsAllowed()) return null;
    lookupScope.current ??= new AbortController();
    return lookupScope.current.signal;
  }

  useEffect(() => {
    const cancelLookups = () => {
      lookupScope.current?.abort();
      lookupScope.current = null;
    };
    const unsubscribe = observeSparePartLookupPreferences(() => {
      if (externalSparePartLookupsAllowed()) return;
      cancelLookups();
      statusCheckKeyRef.current = "";
      setStatusLoading({});
      setStatuses({});
      setLookupLoadingId("");
      setSearchLoading(false);
      setImportAllLoading(false);
    });
    return () => {
      unsubscribe();
      cancelLookups();
      statusCheckKeyRef.current = "";
    };
  }, []);

  const updateForm = (patch: Partial<VehicleSparePartInput>) => {
    setForm((current) => ({ ...current, ...patch }));
  };

  const resetForm = () => {
    setForm(emptySparePartForm);
    setEditingId(null);
  };

  const resetSearch = () => {
    setSearchLoading(false);
    setSearchError("");
    setSearchRan(false);
    setFoundParts([]);
    setSelectedFoundParts({});
  };

  const resetDetail = () => {
    resetForm();
    resetSearch();
    setStatusLoading({});
    setStatuses({});
    setImportAllLoading(false);
    statusCheckKeyRef.current = "";
  };

  const edit = (part: VehicleSparePart) => {
    setForm({
      articleNumber: part.articleNumber || "",
      description: part.description || "",
      price: part.price || "",
      url: part.url?.startsWith("/api/v1/vehicles/") ? "" : part.url || ""
    });
    setEditingId(part.id);
    window.setTimeout(() => {
      const editor = document.getElementById("vehicle-spare-parts-editor") as HTMLDetailsElement | null;
      const prefersReducedMotion = typeof window.matchMedia === "function"
        && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      editor?.scrollIntoView({
        behavior: prefersReducedMotion ? "auto" : "smooth",
        block: "start"
      });
      if (editor) editor.open = true;
      document.getElementById("vehicle-spare-part-article-number")?.focus({ preventScroll: true });
    }, 0);
  };

  const save = () => {
    if (!selected) return;
    const payload: VehicleSparePartInput = {
      articleNumber: form.articleNumber?.trim() || "",
      description: form.description?.trim() || "",
      price: form.price?.trim() || "",
      url: form.url?.trim() || ""
    };
    if (!payload.articleNumber && !payload.description && !payload.url) {
      onMessage(t("vehicles.spareParts.incomplete"));
      return;
    }
    setSaving(true);
    onMessage("");
    const action = editingId
      ? api.updateVehicleSparePart(selected.id, editingId, payload)
      : api.createVehicleSparePart(selected.id, payload);
    action
      .then(() => refreshSelectedVehicle(selected.id))
      .then(resetForm)
      .catch((error: Error) => onMessage(error.message))
      .finally(() => setSaving(false));
  };

  const remove = (part: VehicleSparePart) => {
    if (!selected) return;
    setSaving(true);
    onMessage("");
    api.deleteVehicleSparePart(selected.id, part.id)
      .then(() => refreshSelectedVehicle(selected.id))
      .catch((error: Error) => onMessage(error.message))
      .finally(() => setSaving(false));
  };

  const toggleFound = (key: string, checked: boolean) => {
    setSelectedFoundParts((current) => ({ ...current, [key]: checked }));
  };

  const toggleAllFound = (checked: boolean) => {
    setSelectedFoundParts(Object.fromEntries(
      foundParts.map((part, index) => [sparePartResultKey(part, index), checked])
    ));
  };

  const toggleSort = (key: SparePartSortKey) => {
    setSort((current) => ({
      key,
      direction: current.key === key && current.direction === "asc" ? "desc" : "asc"
    }));
  };

  const selectedInputs = () => foundParts
    .filter((part, index) => selectedFoundParts[sparePartResultKey(part, index)])
    .map((part) => ({
      articleNumber: part.articleNumber || "",
      description: strictCleanSparePartDescription(part.description) || part.description || "",
      price: part.price || "",
      url: part.url || ""
    }));

  const refreshStatuses = useEffectEvent((vehicle: Vehicle, parts: VehicleSparePart[]) => {
    const signal = startLookup();
    if (!signal) return;
    setStatusLoading(current => ({
      ...current,
      ...Object.fromEntries(parts.map(part => [part.id, true]))
    }));
    searchLinkedSparePartStatuses(vehicle, parts, signal)
      .then(next => {
        if (!signal.aborted) setStatuses(current => ({ ...current, ...next }));
      })
      .catch(() => undefined)
      .finally(() => {
        if (!signal.aborted) setStatusLoading(current => {
          const next = { ...current };
          parts.forEach(part => delete next[part.id]);
          return next;
        });
      });
  });

  useEffect(() => {
    if (!lookupsAllowed || !active || !selected) return;
    const linkedParts = (selected.spareParts || []).filter(part => visibleSparePartUrl(part));
    if (linkedParts.length === 0) return;
    const statusKey = `${selected.id}|${selected.articleNumber}|${selected.manufacturer}|${linkedParts
      .map(part => `${part.id}:${part.articleNumber}:${part.url}`).join("|")}`;
    if (statusCheckKeyRef.current === statusKey) return;
    statusCheckKeyRef.current = statusKey;
    refreshStatuses(selected, linkedParts);
  }, [active, selected, lookupsAllowed]);

  const searchSingle = async (part: VehicleSparePart) => {
    if (!selected || !part.articleNumber?.trim()) return;
    const signal = startLookup();
    if (!signal) {
      setLookupErrors((current) => ({ ...current, [part.id]: t("vehicles.spareParts.searchDisabledSettings") }));
      setLookupResults((current) => ({ ...current, [part.id]: [] }));
      return;
    }
    setLookupLoadingId(part.id);
    setLookupErrors((current) => ({ ...current, [part.id]: "" }));
    setLookupResults((current) => ({ ...current, [part.id]: [] }));
    try {
      const response = await requestSparePartLookup({
        manufacturer: selected.manufacturer,
        articleNumber: part.articleNumber || "",
        name: "",
        gauge: "",
        searchSources: sparePartSearchSourcesForLookup(),
        fields: {
          manufacturer: selected.manufacturer || "",
          articleNumber: part.articleNumber || "",
          vehicleArticleNumber: selected.articleNumber || "",
          sparePartLookup: sparePartLookupMode(selected)
        }
      }, signal);
      setLookupResults((current) => ({ ...current, [part.id]: sparePartLookupCandidates(part, response) }));
    } catch (error) {
      if (!signal.aborted) setLookupErrors((current) => ({
        ...current,
        [part.id]: error instanceof Error ? error.message : String(error)
      }));
    } finally {
      if (!signal.aborted) setLookupLoadingId("");
    }
  };

  const applyLookup = (part: VehicleSparePart, result: ArticleSearchSparePart) => {
    if (!selected) return;
    setSaving(true);
    onMessage("");
    const pricedResult = result.price
      ? result
      : (lookupResults[part.id] || []).find((candidate) => candidate.price) || result;
    api.updateVehicleSparePart(selected.id, part.id, {
      articleNumber: part.articleNumber || "",
      description: part.description || "",
      price: result.price || pricedResult.price || part.price || "",
      url: pricedResult.url || result.url || part.url || ""
    })
      .then(() => {
        setLookupResults((current) => {
          const next = { ...current };
          delete next[part.id];
          return next;
        });
        setLookupErrors((current) => {
          const next = { ...current };
          delete next[part.id];
          return next;
        });
        return refreshSelectedVehicle(selected.id);
      })
      .catch((error: Error) => onMessage(error.message))
      .finally(() => setSaving(false));
  };

  const importAll = async () => {
    if (!selected) return;
    const lookupMode = sparePartLookupMode(selected);
    if (!lookupMode || !selected.articleNumber?.trim()) return;
    const signal = startLookup();
    if (!signal) {
      onMessage(t("vehicles.spareParts.searchDisabledSettings"));
      return;
    }
    setImportAllLoading(true);
    onMessage("");
    try {
      const response = await requestSparePartLookup({
        manufacturer: selected.manufacturer,
        articleNumber: selected.articleNumber || "",
        name: "",
        gauge: "",
        searchSources: sparePartSearchSourcesForLookup(),
        fields: {
          manufacturer: selected.manufacturer || "",
          articleNumber: selected.articleNumber || "",
          vehicleArticleNumber: selected.articleNumber || "",
          sparePartLookup: lookupMode
        }
      }, signal);
      const { creates, updates } = buildSparePartImportPlan(selected, response);
      if (creates.size === 0 && updates.size === 0) {
        onMessage(t("vehicles.spareParts.importAllNone"));
        return;
      }
      for (const update of updates.values()) {
        await api.updateVehicleSparePart(selected.id, update.id, update.input);
      }
      for (const part of creates.values()) {
        await api.createVehicleSparePart(selected.id, part);
      }
      await refreshSelectedVehicle(selected.id);
      onMessage(t("vehicles.spareParts.importAllDone", { count: creates.size + updates.size }));
    } catch (error) {
      if (!signal.aborted) onMessage(error instanceof Error ? error.message : String(error));
    } finally {
      if (!signal.aborted) setImportAllLoading(false);
    }
  };

  const extractAttachment = async (attachment: VehicleAttachment) => {
    if (!selected) return;
    const attachmentEdit = attachmentEdits[attachment.id] || { description: "", category: "", maintenanceId: "" };
    setSaving(true);
    onMessage("");
    setSearchError("");
    try {
      await api.updateVehicleAttachment(selected.id, attachment.id, attachmentEdit);
      const localParts = await api.vehicleSparePartSuggestions(selected.id, attachment.id);
      const candidates = localParts.filter((part) => Boolean(
        part.articleNumber || strictCleanSparePartDescription(part.description) || part.url
      ));
      const existingKeys = new Set((selected.spareParts || []).map((part) => sparePartImportKey(part)));
      const importableParts: VehicleSparePartInput[] = [];
      for (const part of candidates) {
        const input: VehicleSparePartInput = {
          articleNumber: part.articleNumber?.trim() || "",
          description: strictCleanSparePartDescription(part.description) || part.description || "",
          price: part.price?.trim() || "",
          url: part.url?.trim().startsWith("/api/v1/vehicles/") ? "" : part.url?.trim() || ""
        };
        if (!input.articleNumber && !input.description && !input.url) continue;
        const key = sparePartImportKey(input);
        if (existingKeys.has(key)) continue;
        existingKeys.add(key);
        importableParts.push(input);
      }
      if (importableParts.length > 0) {
        for (const part of importableParts) {
          await api.createVehicleSparePart(selected.id, part);
        }
        setFoundParts([]);
        setSearchRan(false);
        setSelectedFoundParts({});
        onMessage(t("vehicles.uploads.extractSparePartsDone", { count: importableParts.length }));
      } else {
        setFoundParts(candidates);
        setSearchRan(true);
        setSelectedFoundParts({});
        onMessage(t("vehicles.uploads.extractSparePartsEmpty"));
      }
      await refreshSelectedVehicle(selected.id);
      onOpenSpareParts();
    } catch (error) {
      onMessage(error instanceof Error ? error.message : String(error));
    } finally {
      setSaving(false);
    }
  };

  const runSearch = async () => {
    if (!selected) return;
    const storedParts = (selected.spareParts || []).filter((part) => part.articleNumber?.trim());
    if (storedParts.length === 0) {
      setSearchError(t("vehicles.spareParts.searchDisabledEmpty"));
      setSearchRan(true);
      return;
    }
    const signal = startLookup();
    if (!signal) {
      setSearchError(t("vehicles.spareParts.searchDisabledSettings"));
      setSearchRan(true);
      return;
    }
    setSearchLoading(true);
    setSearchError("");
    setSearchRan(true);
    setFoundParts([]);
    setSelectedFoundParts({});
    const configuredSources = articleSearchSources().filter((source) => source === "manufacturer" || source === "catalogs");
    const searchSources = configuredSources.length > 0 ? configuredSources : ["manufacturer", "catalogs"];
    try {
      const { parts, failedSearches } = await searchStoredSpareParts(selected, storedParts, searchSources, signal);
      setFoundParts(parts);
      setSelectedFoundParts({});
      if (failedSearches > 0 && parts.length === 0) setSearchError(t("vehicles.spareParts.searchFailed"));
      else if (failedSearches > 0) {
        setSearchError(t("vehicles.spareParts.searchPartialFailed", { count: failedSearches }));
      }
    } catch (error) {
      if (!signal.aborted) setSearchError(error instanceof Error ? error.message : String(error));
    } finally {
      if (!signal.aborted) setSearchLoading(false);
    }
  };

  const canImportAll = Boolean(selected && sparePartLookupMode(selected) && selected.articleNumber?.trim());
  const importAllTitle = !selected
    ? t("vehicles.spareParts.importAllNoVehicle")
    : !sparePartLookupMode(selected)
      ? t("vehicles.spareParts.importAllUnsupported")
      : !selected.articleNumber?.trim()
        ? t("vehicles.spareParts.importAllMissingArticle")
        : t("vehicles.spareParts.importAllTitle");

  return {
    state: {
      form,
      editingId,
      searchLoading,
      searchError,
      searchRan,
      foundParts,
      selectedFoundParts,
      sort,
      lookupLoadingId,
      lookupErrors,
      lookupResults,
      statusLoading,
      statuses,
      importAllLoading,
      canImportAll,
      importAllTitle
    },
    commands: {
      updateForm,
      resetForm,
      resetSearch,
      resetDetail,
      edit,
      save,
      remove,
      toggleFound,
      toggleAllFound,
      toggleSort,
      selectedInputs,
      clearSelectedFound: () => setSelectedFoundParts({}),
      searchSingle,
      applyLookup,
      importAll,
      extractAttachment,
      runSearch
    }
  };
}
