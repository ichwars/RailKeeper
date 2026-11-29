export const articleSearchSettingKey = "railkeeper.articleSearchEnabled";
export const articleSearchSourcesSettingKey = "railkeeper.articleSearchSources";
export const sparePartLookupSettingKey = "railkeeper.externalSparePartLookups";
export const articleSearchSourceIds = ["web", "manufacturer", "catalogs", "dealers", "wiki"];
export const defaultArticleSearchSources = ["manufacturer", "catalogs", "dealers", "web"];

const legacyArticleSearchSources = ["web", "manufacturer", "dealers", "wiki"];
const previousArticleSearchSources = ["manufacturer", "dealers", "web"];
const lookupPreferenceEvent = "railkeeper-article-search-preferences";
let lookupStorageFailed = false;

export function articleSearchEnabled() {
  return window.localStorage.getItem(articleSearchSettingKey) !== "false";
}

export function sparePartLookupEnabled() {
  try {
    return !lookupStorageFailed && window.localStorage.getItem(sparePartLookupSettingKey) === "true";
  } catch {
    return false;
  }
}

export function externalSparePartLookupsAllowed() {
  try {
    return sparePartLookupEnabled() && articleSearchEnabled();
  } catch {
    return false;
  }
}

export function notifyArticleSearchPreferences() {
  window.dispatchEvent(new Event(lookupPreferenceEvent));
}

export function saveSparePartLookupPreference(allowed: boolean) {
  try {
    if (allowed) window.localStorage.setItem(sparePartLookupSettingKey, "true");
    else window.localStorage.removeItem(sparePartLookupSettingKey);
    lookupStorageFailed = false;
  } catch {
    lookupStorageFailed = true;
  }
  notifyArticleSearchPreferences();
  return !lookupStorageFailed;
}

export function observeSparePartLookupPreferences(onChange: () => void) {
  const onStorage = ({ key }: StorageEvent) => {
    if (key === null || key === sparePartLookupSettingKey || key === articleSearchSettingKey) onChange();
  };
  window.addEventListener(lookupPreferenceEvent, onChange);
  window.addEventListener("storage", onStorage);
  return () => {
    window.removeEventListener(lookupPreferenceEvent, onChange);
    window.removeEventListener("storage", onStorage);
  };
}

function isLegacyArticleSearchDefault(sources: string[]) {
  return (
    sources.length === legacyArticleSearchSources.length &&
    legacyArticleSearchSources.every((source) => sources.includes(source))
  ) || (
    sources.length === previousArticleSearchSources.length &&
    previousArticleSearchSources.every((source) => sources.includes(source))
  );
}

export function articleSearchSources() {
  try {
    const stored = JSON.parse(window.localStorage.getItem(articleSearchSourcesSettingKey) || "[]") as string[];
    const allowed = new Set(articleSearchSourceIds);
    const sources = stored.filter((source) => allowed.has(source));
    if (isLegacyArticleSearchDefault(sources)) {
      window.localStorage.setItem(articleSearchSourcesSettingKey, JSON.stringify(defaultArticleSearchSources));
      return defaultArticleSearchSources;
    }
    return sources.length > 0 ? sources : defaultArticleSearchSources;
  } catch {
    return defaultArticleSearchSources;
  }
}

export const readArticleSearchSources = articleSearchSources;
