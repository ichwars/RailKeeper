---
title: Signaturrichtlinie für Windows
description: Richtlinie zur Freigabe, Signierung und Prüfung von RailKeeper für Windows.
audience: reference
status: development
reviewedVersion: main
lastReviewed: 2026-12-04
---

# Signaturrichtlinie für Windows

> **Aktueller Stand.** Die veröffentlichten Windows-Pakete sind unsigniert. RailKeeper
> sieht die kostenlose Codesignierung über SignPath.io mit Zertifikat der SignPath Foundation vor.
> Voraussetzung sind die Aufnahme und die technische Freischaltung.

## Welche Dateien werden signiert?

Für die Signierung sind `RailKeeper.exe` und `Start RailKeeper.exe` im offiziellen
Windows-x64-Standalone-ZIP vorgesehen. Der Workflow **Windows Standalone Package** baut
beide aus dem geprüften Release-Tag des öffentlichen Repositories `ichwars/RailKeeper`
auf GitHub-gehosteten Runnern. Die Paketprüfung gleicht Produktname und Produktversion
mit dem Paket und dem Release-Tag ab.
[Quellcode](https://github.com/ichwars/RailKeeper) ·
[Windows-Build-Workflow](https://github.com/ichwars/RailKeeper/blob/main/.github/workflows/windows-standalone.yml)

## Wer prüft und gibt frei?

| Aufgabe | Zuständigkeit |
| --- | --- |
| Autor mit Commit-Recht | `@ichwars` ist der in `CODEOWNERS` benannte Maintainer. |
| Review | `@ichwars` prüft Beiträge. Beiträge von Personen ohne Commit-Recht benötigen vor der Übernahme ein Review durch ein zuständiges Teammitglied. |
| Manuelle Signaturfreigabe | `@ichwars` erteilt die Signaturfreigabe. Jede Signaturanfrage erfordert eine Freigabe für den konkreten Release-Build. |

Mehrfaktor-Authentifizierung ist für die beteiligten Konten auf GitHub und bei SignPath
verbindlich. Vor der ersten Signierung wird die Einrichtung bei SignPath geprüft.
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

`Start RailKeeper.exe` zeigt beim ersten Start die vollständigen Datenschutzhinweise
in einem nativen, offline lesbaren Dialog, bevor der RailKeeper-Server oder WebView2
startet. Der Text lässt sich scrollen und im Sprachauswahlfeld zwischen Deutsch und
Englisch umschalten. Dieselben Texte liegen als `PRIVACY-Windows.de.txt` und
`PRIVACY-Windows.en.txt` im ZIP. Die im Hinweis aufgeführten Webadressen dienen zum
Nachlesen. Die Anzeige des Hinweises ruft sie nicht ab. Beim direkten Browserstart
per `start-railkeeper.bat` kannst du die mitgelieferten Textdateien vor dem Start
lesen.

Im Dialog stehen drei gleich gestaltete Schaltflächen zur Wahl:
**Abbrechen**, **Im Standardbrowser starten** und **Im RailKeeper-Fenster starten**.
**Abbrechen**, **X** und **Esc** schließen den Dialog, bevor der Server oder WebView2
startet. Beide Startarten verwenden denselben Datenordner. Der Browserweg öffnet
die lokale RailKeeper-Adresse im eingestellten Windows-Standardbrowser, ohne eine
RailKeeper-eigene WebView2-Instanz zu starten. Für den Browser gelten dessen
Datenschutzeinstellungen. Fehlt die Runtime, bietet der Starter den Browserweg
und einen Link zum Microsoft-Download an.

Bei Wahl des RailKeeper-Fensters und verfügbarer Runtime speichert der Starter die
angezeigte Textfassung lokal pro Windows-Konto, außerhalb der Datenbank und des
Backups. Fehlt der Eintrag, ist er ungültig oder enthält er eine ältere Textfassung,
erscheint der Hinweis erneut. Browserwahl und Abbruch ändern den Eintrag nicht.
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
  WebView2 kann auch dann externe Verbindungen öffnen, wenn das Fenster RailKeeper über die
  lokale Serveradresse anzeigt. Die Browserwahl ändert keine Windows-Diagnose- oder SmartScreen-Einstellungen.
  [WebView2-Datenschutz](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/data-privacy) ·
  [Datenschutzerklärung von Microsoft](https://www.microsoft.com/de-de/privacy/privacystatement)
- **Updates und Downloads.** Beim Öffnen der Einstellungen liest die Anwendung die
  installierte Version lokal. Erst **Jetzt prüfen** ruft öffentliche Release-Daten von der
  konfigurierten Updatequelle ab. Standardmäßig sendet der Server einen HTTPS-GET
  ohne Request-Body an die GitHub-API. Bei aktivierter Beta-Option ruft er die Release-Liste ab.
  Wenn du einen Download auswählst, lädt der Browser das ZIP direkt von GitHub.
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
  ohne ausdrückliche Freigabe aus, auch nach einem Upgrade mit bereits aktiver allgemeiner
  Websuche. Die Freigabe erfolgt in der Ersteinrichtung oder unter
  **Einstellungen > Allgemein > Artikeldaten-Websuche** und gilt pro Browserprofil
  und RailKeeper-Adresse. Ausschalten sperrt neue automatische, einzelne und gebündelte
  Ersatzteilabfragen. Eine ausgeschaltete allgemeine Websuche sperrt sie ebenfalls.
  [Ersatzteilsuche und Einstellungen](../guide/vehicles/search-and-spares#ein-gespeichertes-ersatzteil-nachschlagen)
- **Freiwillige Fehlerberichte.** Sobald der Betreiber ein GitHub-Repository und ein Token
  für Fehlerberichte einrichtet, liest RailKeeper beim Serverstart die Repository-Metadaten
  und Labels per HTTPS von der GitHub-API unter `api.github.com`. Bei einem zusätzlich
  eingerichteten öffentlichen Screenshot-Repository liest der Server auch dessen Metadaten. Diese GET-Abfragen enthalten
  das konfigurierte Token im Autorisierungsheader und haben keinen Request-Body. Ohne diese
  Konfiguration entfällt der GitHub-Startcheck. Er gilt für beide Startarten.
  RailKeeper kann die Abfragen beim späteren
  Lesen des Funktionsstatus nach Ablauf des Zwischenergebnisses wiederholen.

  Erst beim Absenden des Formulars legt RailKeeper ein GitHub-Issue mit dem Berichtsinhalt an.
  Prüfe vorher die Vorschau. Diagnosedaten lassen sich abwählen. Einen freiwillig angehängten
  Screenshot speichert RailKeeper nach deiner Zustimmung im öffentlichen Screenshot-Repository.
  Die Anleitung erklärt die weiteren Felder und die Sichtbarkeit der Daten.
  [Fehlerberichte und übermittelte Daten](../guide/settings/bug-reporting) ·
  [Datenschutzerklärung von GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)

Die [Windows-Netzwerknachweise](https://github.com/ichwars/RailKeeper/issues/414) fassen
Socket-Stichproben, Browseranfragen und die HTTP/2-Diagnose von RailKeeper zusammen.
Die Angaben zu möglichen WebView2-Diagnosedaten stammen von Microsoft.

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
