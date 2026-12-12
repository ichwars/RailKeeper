---
title: Signaturrichtlinie für Windows
description: Richtlinie zur Freigabe, Signierung und Prüfung von RailKeeper für Windows.
audience: reference
status: development
reviewedVersion: main
lastReviewed: 2026-12-12
---

# Signaturrichtlinie für Windows

> **Aktueller Stand.** Die Code-Signierung ist ausgesetzt. Die Windows-Downloads
> von RailKeeper sind unsigniert. Der jeweilige Release nennt den Status seines Downloads.

## Download prüfen

Das Windows-Setup stammt aus dem geprüften Release-Tag. Der Windows-Build erzeugt
`checksums.txt` und eine GitHub-Build-Attestierung für die endgültige Setup-EXE.
Vergleiche vor dem Start SHA-256 und prüfe bei Bedarf den Quellstand.
[Prüfbefehle](../administration/system-operations) · [GitHub-Releases](https://github.com/ichwars/RailKeeper/releases)

Windows kann bei einem unsignierten Download oder beim Start warnen. Smart App Control oder
die Richtlinie eines verwalteten Geräts kann die Ausführung sperren. Die Prüfnachweise
erlauben die Prüfung von Inhalt und Herkunft. Windows wendet seine eigene Ausführungsrichtlinie an.
[Microsoft zu SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)

## Datenschutzhinweise zu externen Verbindungen

### Startart unter Windows

Das Windows-Setup bietet den **Standardbrowser** oder ein **RailKeeper-Fenster mit WebView2**.
Der Browserpfad verwendet den eingestellten Browser. Im eigenen Fenster verwendet RailKeeper
die Microsoft Edge WebView2 Evergreen Runtime. Der Setup-Assistent zeigt die Hinweise vor
der Nutzung des Fensters oder einem ausdrücklich gewählten Microsoft-Download. Bei einer
neuen Textfassung sind die Hinweise erneut zu bestätigen. Beide Startarten verwenden
denselben lokalen Datenordner.

Bei älteren ZIP-Releases zeigt `Start RailKeeper.exe` den offline lesbaren Hinweis beim
ersten Start. Die Textdateien liegen auch im ZIP.
[Windows-Installation und ZIP-Wechsel](../administration/deployment-configuration)

### Welche Verbindungen entstehen?

- **WebView2, Diagnosedaten und SmartScreen.** `Start RailKeeper.exe` verwendet die Microsoft Edge WebView2 Evergreen Runtime für das Programmfenster. Das Setup bietet
  bei Bedarf die Installation von Microsoft an. Microsoft erhebt erforderliche Diagnosedaten,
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
  Wenn du einen Download auswählst, lädt der Browser die passende Datei direkt von GitHub.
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

Beende RailKeeper über **X** im RailKeeper-Fenster oder **Strg+C** in der Serverkonsole.
Öffne **Einstellungen > Apps > Installierte Apps > RailKeeper > Deinstallieren**. Das Setup
entfernt Programmdateien, Verknüpfungen und das eigene WebView2-Profil. Der Standardbestand
unter `%LOCALAPPDATA%\RailKeeper\data` bleibt standardmäßig erhalten. Die interaktive
Deinstallation bietet bei eindeutiger Zuordnung an, diesen Ordner zu löschen, und zeigt
den Pfad an. Lege Sicherungen, die du behalten willst, außerhalb dieses Ordners ab.

Wenn vorhanden, fragt der Assistent separat nach den WebView2-Profilen früherer ZIP-Versionen
mit ihrer Datenschutzbestätigung und den vom Setup angelegten Wiederherstellungskopien.
Manuell im Wiederherstellungsordner abgelegte Dateien, abweichende Datenordner und die
gemeinsam genutzte Microsoft-WebView2-Runtime bleiben erhalten. Für ein
älteres, entpacktes ZIP gilt der Pfad unter **Einstellungen > Allgemein > Speichernutzung**.
Dort kannst du nach dem Beenden und Sichern den entpackten Programmordner selbst entfernen.
