---
title: Signaturrichtlinie für Windows
description: Entwurf zur Freigabe, Signierung und Prüfung von RailKeeper für Windows.
audience: reference
status: development
reviewedVersion: main
lastReviewed: 2026-11-29
---

# Signaturrichtlinie für Windows

> **Entwurf.** Die beschriebenen Signaturregeln sind zur Einführung vorgesehen.
> RailKeeper hat derzeit keine aktive Signierung über die SignPath Foundation.

## Welche Dateien werden signiert?

Für die Signierung sind `RailKeeper.exe` und `Start RailKeeper.exe` im offiziellen
Windows-x64-Standalone-ZIP vorgesehen. Der Workflow **Windows Standalone Package** baut
beide aus dem geprüften Release-Tag des öffentlichen Repositories `ichwars/RailKeeper`
auf GitHub-gehosteten Runnern. Die Paketprüfung gleicht Produktname und Produktversion
mit dem Paket und dem Release-Tag ab.
[Quellcode](https://github.com/ichwars/RailKeeper) ·
[Windows-Build-Workflow](https://github.com/ichwars/RailKeeper/blob/main/.github/workflows/windows-standalone.yml)

## Wer prüft und gibt frei?

| Aufgabe | Zuständigkeit im Entwurf |
| --- | --- |
| Autor mit Commit-Recht | `@ichwars` ist der in `CODEOWNERS` benannte Maintainer. |
| Review | `@ichwars` ist als Reviewer vorgesehen. Beiträge von Personen ohne Commit-Recht benötigen vor der Übernahme ein Review durch ein zuständiges Teammitglied. |
| Manuelle Signaturfreigabe | `@ichwars` ist als Freigabeperson vorgesehen. Jede Signaturanfrage erfordert eine Freigabe für den konkreten Release-Build. |

Vor der Aktivierung werden die Rollen bestätigt und Mehrfaktor-Authentifizierung für
die beteiligten Konten auf GitHub und beim Signaturdienst geprüft.
[Zuständigkeiten im Repository](https://github.com/ichwars/RailKeeper/blob/main/.github/CODEOWNERS) ·
[Bedingungen der SignPath Foundation](https://signpath.org/terms)

## Ablauf vom Build zum Download

1. Die Freigabeperson prüft Tag, Quell-Commit, erfolgreichen Build-Lauf und das dazugehörige
   Workflow-Artefakt und genehmigt die Signaturanfrage manuell.
2. Beide EXE-Dateien erhalten nach der letzten Ressourcenänderung Authenticode-Signaturen
   mit Zeitstempel. Die Signaturkonfiguration prüft den Produktnamen `RailKeeper` und
   dieselbe Produktversion für beide Dateien. Danach entstehen das ZIP, seine Prüfsumme
   und die Build-Attestierung.
3. Die Paketprüfung gleicht Version und erwarteten Herausgeber ab. Die zugehörigen Release-Notizen
   nennen den Herausgeber aus dem Zertifikat und verlinken die verfügbaren Nachweise.
   [GitHub-Releases](https://github.com/ichwars/RailKeeper/releases)

Nach Aufnahme und Aktivierung erscheint auf der Start- und Downloadseite der Hinweis
„Free code signing provided by SignPath.io, certificate by SignPath Foundation“.
[GitHub-Integration von SignPath](https://docs.signpath.io/trusted-build-systems/github)

## Einen signierten Download prüfen

Bei Releases, die ausdrücklich als signiert gekennzeichnet sind, vergleiche zuerst den
SHA-256-Wert des ZIPs mit `checksums.txt` des zugehörigen Releases. Entpacke das ZIP und
prüfe in PowerShell beide Signaturen. Erwartet werden jeweils der Status `Valid` und
der in den Release-Notizen genannte Herausgeber.

```powershell
Get-AuthenticodeSignature -LiteralPath '.\RailKeeper.exe', '.\Start RailKeeper.exe' |
  Select-Object Path, Status, @{Name='Herausgeber'; Expression={$_.SignerCertificate.Subject}}
```

Bei einer Abweichung lass die Datei geschlossen und nutze den privaten Meldeweg.
[Sicherheitsmeldungen](https://github.com/ichwars/RailKeeper/security/policy)

## Datenschutzhinweise zu externen Verbindungen

### Erster Start unter Windows

`Start RailKeeper.exe` zeigt den nativen Datenschutzhinweis, bevor WebView2 oder der
RailKeeper-Server startet. Du kannst **Im RailKeeper-Fenster starten**,
**Im Standardbrowser starten** oder **Abbrechen** wählen. **X** und **Escape** brechen
ebenfalls ab, ohne den Server zu starten. Der Browserweg nutzt denselben Datenordner
und kommt ohne RailKeepers WebView2-Fenster aus. Für den Standardbrowser gelten dessen
eigene Datenschutzeinstellungen. Wenn die Runtime fehlt, bietet der Starter den
Browserweg und einen Link zum Microsoft-Download an.

Bei Wahl des RailKeeper-Fensters und verfügbarer Runtime speichert der Starter die
angezeigte Textfassung lokal pro Windows-Konto, außerhalb der Datenbank und des Backups.
Der Hinweis erscheint erneut, wenn dieser Eintrag fehlt, ungültig ist oder eine ältere
Textfassung enthält. Browserwahl und Abbruch speichern keinen Eintrag. Microsofts
Datenschutzerklärung öffnet sich erst beim Klick auf den Link im Dialog.
[Windows-Start im Handbuch](../administration/deployment-configuration)

### Welche Verbindungen entstehen?

- **WebView2, Diagnosedaten und SmartScreen.** `Start RailKeeper.exe` verwendet die auf dem PC
  vorhandene Microsoft Edge WebView2 Evergreen Runtime für das Programmfenster. Die Runtime wird
  separat bereitgestellt und vom Starter nicht installiert. Microsoft erhebt erforderliche Diagnosedaten,
  auch wenn optionale Diagnosedaten in Windows ausgeschaltet sind. Optionale Diagnosedaten
  steuerst du unter **Einstellungen > Datenschutz und Sicherheit > Diagnose und Feedback** in Windows 11.
  Bei einem Absturz der Runtime können Absturzdaten an Microsoft gesendet werden.
  Microsoft Defender SmartScreen ist in WebView2 standardmäßig aktiv. SmartScreen erhebt
  Informationen und sendet sie zur Prüfung der Reputation von Webinhalten an Microsoft.
  Die Browserwahl ändert keine Windows-Diagnose- oder SmartScreen-Einstellungen.
  [WebView2-Datenschutz](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/data-privacy) ·
  [Datenschutzerklärung von Microsoft](https://www.microsoft.com/de-de/privacy/privacystatement)
- **Updates und Downloads.** Eine manuelle Updatesuche ruft öffentliche Release-Daten
  von GitHub oder von der konfigurierten Updatequelle ab. Sie sendet keine Sammlungsdaten.
  Der Browser lädt das ausgewählte ZIP direkt von GitHub.
  [Updates und Betrieb](../administration/system-operations) ·
  [Datenschutzerklärung von GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)
- **Artikelsuche.** Bei einer allgemeinen Artikelsuche verarbeitet RailKeeper die Suchangaben,
  etwa Hersteller, Artikelnummer oder EAN. Je nach gewählten Quellen gehen daraus
  abgeleitete Suchbegriffe an DuckDuckGo, und RailKeeper ruft externe Anbieter-, Ergebnis-
  oder Dokumentseiten ab. Die Artikelsuche kann im jeweiligen Browser deaktiviert werden.
  [Artikelsuche und Einstellungen](../guide/vehicles/search-and-spares) ·
  [Datenschutzerklärung von DuckDuckGo](https://duckduckgo.com/privacy)
- **Externe Ersatzteilabfragen.** Automatische Preis- und Verfügbarkeitsabfragen, Einzel- und
  Sammelsuchen können Hersteller und Artikelnummern an externe Quellen senden. Sie sind
  auch nach einem Upgrade standardmäßig aus. Die Freigabe erfolgt in der Ersteinrichtung
  oder unter **Einstellungen > Allgemein > Artikeldaten-Websuche** und gilt pro Browserprofil
  und RailKeeper-Adresse. Eine ausgeschaltete allgemeine Websuche sperrt sie ebenfalls.
  [Ersatzteilsuche und Einstellungen](../guide/vehicles/search-and-spares#ein-gespeichertes-ersatzteil-nachschlagen)
- **Freiwillige Fehlerberichte.** Richtet der Betreiber die GitHub-Anbindung ein, prüft
  der Server beim Start die konfigurierten GitHub-Berechtigungen. Beim Absenden wird der
  Berichtsinhalt übertragen und als GitHub-Issue angelegt. Prüfe die Vorschau vorher.
  Diagnosedaten lassen sich
  abwählen und Screenshots sind freiwillig. Für weitere Felder und die Sichtbarkeit der Daten
  gilt die Anleitung zum Meldeformular.
  [Fehlerberichte und übermittelte Daten](../guide/settings/bug-reporting) ·
  [Datenschutzerklärung von GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)

## RailKeeper entfernen

1. Prüfe unter **Einstellungen > Allgemein** den aktiven Datenordner. Wenn du deine Daten
   behalten möchtest, speichere ein Backup außerhalb des Programmordners.
2. Beende RailKeeper mit **X** im Programmfenster oder beim Browserstart mit
   **Strg+C** in der Konsole. Lösche dann den entpackten Programmordner. Liegt ein Datenordner
   darin, verschiebe oder sichere ihn vorher.
3. Der separate Datenordner liegt standardmäßig unter `%LOCALAPPDATA%\RailKeeper\data`.
   Lösche ihn oder den von dir gewählten Datenordner nur, wenn du die lokalen Daten entfernen möchtest.
   Unter `%LOCALAPPDATA%\RailKeeper\WebView2` liegen die Fensterprofile für RailKeeper.
   Lösche diesen Ordner nur, wenn du alle RailKeeper-Fensterprofile dieses Windows-Kontos
   entfernen möchtest. Lösche bei Bedarf auch die Datei
   `%LOCALAPPDATA%\RailKeeper\webview2-privacy-notice`, um den lokalen Hinweisstatus zu entfernen.
   Die gemeinsam genutzte Microsoft WebView2 Runtime kann installiert bleiben.
