import { useEffect, useState } from "react";
import { api, captureSessionGuard } from "./api";

export type ThemePreference = "dark" | "light" | "system";
export type ThemeMode = Exclude<ThemePreference, "system">;

export const themePreferenceKey = "railkeeper.theme";
export const themeOptions = {
  darkBackground: ["neutral", "warm", "cool", "oled", "slate", "forest"],
  lightBackground: ["neutral", "warm", "cool"],
  accent: ["green", "teal", "blue", "orange", "purple", "red", "gold"],
  style: ["classic", "glow", "vibrant", "compact", "contrast"]
} as const;

export const themeOptionKeys = {
  darkBackground: "railkeeper.settings.darkBackground",
  darkAccent: "railkeeper.settings.darkAccent",
  darkStyle: "railkeeper.settings.darkStyle",
  lightBackground: "railkeeper.settings.lightBackground",
  lightAccent: "railkeeper.settings.lightAccent",
  lightStyle: "railkeeper.settings.lightStyle"
} as const;

const choices = {
  [themePreferenceKey]: ["dark", "light", "system"],
  [themeOptionKeys.darkBackground]: themeOptions.darkBackground,
  [themeOptionKeys.darkAccent]: themeOptions.accent,
  [themeOptionKeys.darkStyle]: themeOptions.style,
  [themeOptionKeys.lightBackground]: themeOptions.lightBackground,
  [themeOptionKeys.lightAccent]: themeOptions.accent,
  [themeOptionKeys.lightStyle]: themeOptions.style
} as const;

type ThemeKey = keyof typeof choices;
const keys = Object.keys(choices) as ThemeKey[];
const defaults: Record<ThemeKey, string> = {
  [themePreferenceKey]: "dark",
  [themeOptionKeys.darkBackground]: "cool",
  [themeOptionKeys.darkAccent]: "green",
  [themeOptionKeys.darkStyle]: "vibrant",
  [themeOptionKeys.lightBackground]: "neutral",
  [themeOptionKeys.lightAccent]: "green",
  [themeOptionKeys.lightStyle]: "classic"
};
const themeChanged = "railkeeper:theme-changed";
const ownerKey = "railkeeper.theme.owner";
const themeCacheKey = (owner: string) => `railkeeper.theme.cache:${owner}`;
const editedAt = new Map<ThemeKey, number>();
let revision = 0;
let pendingSave = Promise.resolve();

function valid(key: ThemeKey, value: string | null | undefined): value is string {
  return typeof value === "string" && (choices[key] as readonly string[]).includes(value);
}

function profile(mode: ThemeMode) {
  const value = (key: ThemeKey) => {
    const stored = window.localStorage.getItem(key);
    return valid(key, stored) ? stored : defaults[key];
  };
  return {
    background: value(themeOptionKeys[`${mode}Background`]),
    accent: value(themeOptionKeys[`${mode}Accent`]),
    style: value(themeOptionKeys[`${mode}Style`])
  };
}

export function readThemePreference(): ThemePreference {
  const value = window.localStorage.getItem(themePreferenceKey);
  return value === "light" || value === "system" ? value : "dark";
}

function readAppearance() {
  const mode = readThemePreference();
  const resolvedMode: ThemeMode = mode === "system"
    ? window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light"
    : mode;
  return { mode, resolvedMode, dark: profile("dark"), light: profile("light") };
}

export function refreshTheme() {
  const state = readAppearance();
  const active = state[state.resolvedMode];
  Object.assign(document.documentElement.dataset, {
    theme: state.resolvedMode,
    themePreference: state.mode,
    palette: active.background,
    accent: active.accent,
    style: active.style
  });
  window.dispatchEvent(new Event(themeChanged));
}

export function watchSystemTheme() {
  const system = window.matchMedia?.("(prefers-color-scheme: dark)");
  const sync = (event: StorageEvent) => {
    if (event.key === null || keys.some(key => key === event.key)) refreshTheme();
  };
  system?.addEventListener?.("change", refreshTheme);
  window.addEventListener("storage", sync);
  refreshTheme();
  return () => {
    system?.removeEventListener?.("change", refreshTheme);
    window.removeEventListener("storage", sync);
  };
}

export function useAppearance() {
  const [appearance, setAppearance] = useState(readAppearance);
  useEffect(() => {
    const sync = () => setAppearance(readAppearance());
    window.addEventListener(themeChanged, sync);
    sync();
    return () => window.removeEventListener(themeChanged, sync);
  }, []);
  return appearance;
}

function cacheProfile(owner: string) {
  const values = Object.fromEntries(keys.map(key => [key, window.localStorage.getItem(key)]));
  window.localStorage.setItem(themeCacheKey(owner), JSON.stringify(values));
}

export function beginThemeProfile(owner: string) {
  const previous = window.localStorage.getItem(ownerKey);
  if (previous !== owner) {
    if (previous) {
      cacheProfile(previous);
      let cached: Record<string, string> | undefined;
      try {
        cached = JSON.parse(window.localStorage.getItem(themeCacheKey(owner)) || "null") || undefined;
      } catch {
        window.localStorage.removeItem(themeCacheKey(owner));
      }
      for (const key of keys) {
        const value = cached?.[key];
        if (valid(key, value)) window.localStorage.setItem(key, value);
        else window.localStorage.removeItem(key);
      }
    }
    window.localStorage.setItem(ownerKey, owner);
    refreshTheme();
  }
  const atStart = revision;
  return (settings: Record<string, string>) => {
    if (window.localStorage.getItem(ownerKey) !== owner) return;
    for (const key of keys) {
      const value = settings[key];
      if ((editedAt.get(key) || 0) <= atStart && valid(key, value)) window.localStorage.setItem(key, value);
    }
    cacheProfile(owner);
    refreshTheme();
  };
}

export function applyThemeSetting(key: ThemeKey, value: string) {
  if (!valid(key, value)) return false;
  window.localStorage.setItem(key, value);
  editedAt.set(key, ++revision);
  const owner = window.localStorage.getItem(ownerKey);
  if (owner) cacheProfile(owner);
  refreshTheme();
  return true;
}

export function saveThemeSetting(key: ThemeKey, value: string) {
  const isCurrentSession = captureSessionGuard();
  const next = pendingSave.then(async () => {
    if (isCurrentSession()) await api.updateProfileSettings({ [key]: value });
  });
  pendingSave = next.catch(() => undefined);
  return next;
}
