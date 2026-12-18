import { Shield, X } from "lucide-react";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../shared/i18n";
import { useModalDialogLayer } from "../../shared/ui/useModalDialogLayer";
import type { SettingsAuthController } from "./useSettingsAuth";

type Props = {
  controller: Pick<SettingsAuthController, "twoFactorStatus" | "twoFactorCode" | "setTwoFactorCode" |
    "twoFactorPassword" | "setTwoFactorPassword" | "twoFactorSaving" | "twoFactorMessage" |
    "setupTwoFactor" | "enableTwoFactor" | "disableTwoFactor">;
  mode: "setup" | "disable";
  onCancel: () => void;
  onComplete: () => void;
};

export function SettingsTwoFactorDialog({ controller, mode, onCancel, onComplete }: Props) {
  const { t } = useI18n();
  const {
    twoFactorStatus, twoFactorCode, setTwoFactorCode, twoFactorPassword, setTwoFactorPassword,
    twoFactorSaving, twoFactorMessage, setupTwoFactor, enableTwoFactor, disableTwoFactor
  } = controller;
  const [qrCode, setQrCode] = useState("");
  const passwordRef = useRef<HTMLInputElement>(null);
  const codeRef = useRef<HTMLInputElement>(null);
  const { anchorRef, layerRef, onKeyDown } = useModalDialogLayer(() => {
    if (!twoFactorSaving) onCancel();
  }, passwordRef);
  const isSetup = mode === "setup";
  const secret = isSetup ? twoFactorStatus?.secret : undefined;
  const provisioningURL = secret ? twoFactorStatus?.otpauthUrl : undefined;
  const requiresCode = !isSetup || Boolean(secret);
  const title = t(isSetup ? "settings.auth.twoFactorDialogTitle" : "settings.auth.twoFactorDisableDialogTitle");
  const ready = !twoFactorSaving && Boolean(isSetup ? twoFactorPassword : twoFactorPassword.trim()) &&
    (!requiresCode || Boolean(twoFactorCode.trim()));

  useEffect(() => {
    if (!provisioningURL) return;
    let active = true;
    import("qrcode")
      .then(({ default: qr }) => qr.toDataURL(provisioningURL, {
        width: 220, margin: 2, color: { dark: "#0b1114", light: "#ffffff" }
      }))
      .then((dataUrl) => { if (active) setQrCode(dataUrl); })
      .catch(() => { if (active) setQrCode(""); });
    return () => { active = false; };
  }, [provisioningURL]);

  useEffect(() => {
    if (secret) codeRef.current?.focus();
  }, [secret]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!ready) return;
    if (!isSetup) disableTwoFactor(onComplete);
    else if (secret) enableTwoFactor(onComplete);
    else setupTwoFactor((status) => { if (status.enabled) onComplete(); });
  }

  return <><span ref={anchorRef} hidden />{createPortal(
    <div ref={layerRef} className="modal-layer two-factor-dialog-layer" role="dialog" aria-modal="true"
      aria-label={title} onKeyDown={onKeyDown}>
      <form className="vehicle-modal compact-modal two-factor-dialog" onSubmit={submit} aria-busy={twoFactorSaving}>
        <header className="modal-head">
          <div>
            <h2>{title}</h2>
            <p>{t(isSetup
              ? (secret ? "settings.auth.twoFactorDialogSubtitle" : "settings.auth.twoFactorVerifyPassword")
              : "settings.auth.twoFactorDisableDialogSubtitle")}</p>
          </div>
          <button type="button" className="icon-button" disabled={twoFactorSaving} onClick={onCancel}
            aria-label={t("vehicles.cancel")} title={t("vehicles.cancel")}>
            <X size={18} />
          </button>
        </header>
        <div className="modal-body two-factor-dialog-body">
          {secret && <>
            <div className="two-factor-qr-panel">
              {qrCode ? <img src={qrCode} alt={t("settings.auth.twoFactorQrAlt")} />
                : <div className="two-factor-qr-placeholder">{t("settings.auth.twoFactorQrLoading")}</div>}
              <small>{t("settings.auth.twoFactorQrHelp")}</small>
            </div>
            <label>
              {t("settings.auth.twoFactorSecret")}
              <input value={secret} readOnly />
            </label>
          </>}
          {requiresCode && <label>
            {t("settings.auth.twoFactorCode")}
            <input ref={codeRef} value={twoFactorCode} inputMode="numeric" autoComplete="one-time-code" required
              onChange={(event) => setTwoFactorCode(event.target.value)} />
          </label>}
          <label>
            {t(isSetup ? "settings.password.current" : "auth.password")}
            <input ref={passwordRef} type="password" value={twoFactorPassword} autoComplete="current-password" required
              onChange={(event) => setTwoFactorPassword(event.target.value)} />
          </label>
          {twoFactorMessage && <p className="form-message" role="status">{twoFactorMessage}</p>}
        </div>
        <footer className="modal-actions">
          <button type="button" className="secondary-button" disabled={twoFactorSaving} onClick={onCancel}>
            {t("vehicles.cancel")}
          </button>
          <button type="submit" className={isSetup ? "primary-button" : "secondary-button danger"} disabled={!ready}>
            {isSetup ? <Shield size={16} /> : <X size={16} />}
            {t(twoFactorSaving ? "vehicles.saving" : isSetup
              ? (secret ? "settings.auth.twoFactorEnable" : "settings.auth.twoFactorSetup") : "settings.auth.twoFactorDisable")}
          </button>
        </footer>
      </form>
    </div>, document.body)}</>;
}
