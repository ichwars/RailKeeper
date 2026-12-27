import { Palette } from "lucide-react";
import { useRef, useState } from "react";

import { captureSessionGuard } from "../../shared/api";
import { observeAction } from "../../shared/asyncAction";
import { useI18n } from "../../shared/i18n";
import {
  applyThemeSetting, saveThemeSetting, themeOptionKeys, themeOptions, themePreferenceKey, useAppearance,
  type ThemeMode
} from "../../shared/theme";
import { AppSelect } from "../../shared/ui/AppSelect";

const fields = ["background", "accent", "style"] as const;
const modeChoices = ["dark", "light", "system"] as const;
const optionSets = (mode: ThemeMode) => ({
  background: themeOptions[`${mode}Background`],
  accent: themeOptions.accent,
  style: themeOptions.style
});

export function SettingsAppearanceTab() {
  const { t } = useI18n();
  const appearance = useAppearance();
  const changeID = useRef(0);
  const [feedback, setFeedback] = useState<"saved" | "error" | "">("");
  const change = (key: Parameters<typeof applyThemeSetting>[0], value: string) => {
    if (!applyThemeSetting(key, value)) return;
    const id = ++changeID.current;
    const isCurrentSession = captureSessionGuard();
    setFeedback("");
    observeAction(saveThemeSetting(key, value).then(
      () => { if (isCurrentSession() && id === changeID.current) setFeedback("saved"); },
      () => { if (isCurrentSession() && id === changeID.current) setFeedback("error"); }
    ));
  };

  return <section className="panel settings-card appearance-panel" aria-labelledby="appearance-heading">
    <div className="appearance-panel-title">
      <Palette size={18} aria-hidden="true" />
      <h2 id="appearance-heading">{t("settings.appearance.cardTitle")}</h2>
    </div>
    <div className="appearance-panel-body">
      <div className="appearance-mode-row">
        <span id="appearance-mode-label">{t("settings.appearance.mode")}</span>
        <div className="appearance-mode-choices" role="group" aria-labelledby="appearance-mode-label">
          {modeChoices.map(mode => <button key={mode} type="button" className="secondary-button"
            aria-pressed={appearance.mode === mode} onClick={() => change(themePreferenceKey, mode)}>
            {t(`settings.appearance.${mode}`)}
          </button>)}
        </div>
      </div>
      {(["dark", "light"] as const).map(mode => {
        const active = appearance.resolvedMode === mode;
        const label = t(`settings.appearance.${mode}Mode`);
        const keys = {
          background: themeOptionKeys[`${mode}Background`],
          accent: themeOptionKeys[`${mode}Accent`],
          style: themeOptionKeys[`${mode}Style`]
        };
        const items = optionSets(mode);
        return <section className="appearance-config-card" data-active={active}
          aria-labelledby={`appearance-${mode}-heading`} key={mode}>
          <h3 id={`appearance-${mode}-heading`}>{label}
            {active && <span className="settings-pill active">{t("settings.appearance.active")}</span>}
          </h3>
          <div className="appearance-config-grid">
            {fields.map(field => <label key={field}>
              {t(`settings.appearance.${field}`)}
              <AppSelect
                aria-label={`${label}: ${t(`settings.appearance.${field}`)}`}
                value={appearance[mode][field]}
                onChange={event => change(keys[field], event.target.value)}>
                {items[field].map(value => <option key={value} value={value}>
                  {t(`settings.appearance.option.${value}`)}
                </option>)}
              </AppSelect>
            </label>)}
          </div>
        </section>;
      })}
      <div className="appearance-panel-footer">
        <p>{t("settings.appearance.toggleHint")}</p>
        <span role={feedback === "error" ? "alert" : "status"}>
          {feedback && t(`settings.appearance.${feedback}`)}
        </span>
      </div>
    </div>
  </section>;
}
