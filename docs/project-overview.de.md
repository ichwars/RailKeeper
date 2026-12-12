<p align="center">
  <img src="../frontend/public/brand/railkeeper-mark.png" alt="RailKeeper" width="128">
</p>

<h1 align="center">RailKeeper</h1>

<p align="center">
  Deine Modellbahnsammlung an einem Ort. Lokal auf deinem Rechner oder Heimserver.
</p>

<p align="center">
  <a href="https://github.com/ichwars/RailKeeper/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/ichwars/RailKeeper?style=for-the-badge"></a>
  <a href="https://github.com/ichwars/RailKeeper/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/ichwars/RailKeeper/ci.yml?branch=main&style=for-the-badge"></a>
  <img alt="Docker" src="https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white">
  <a href="../LICENSE.md"><img alt="Lizenz" src="https://img.shields.io/badge/License-AGPL--3.0--only-7AC943?style=for-the-badge"></a>
  <a href="https://github.com/ichwars/RailKeeper/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/ichwars/RailKeeper/total?style=for-the-badge"></a>
</p>

<p align="center">
  <a href="project-overview.en.md">English</a> · <strong>Deutsch</strong> ·
  <a href="https://ichwars.github.io/RailKeeper/de/">Dokumentation</a>
</p>

<p align="center">
  <a href="https://github.com/ichwars/RailKeeper/releases/latest">Für Windows herunterladen</a> ·
  <a href="https://ichwars.github.io/RailKeeper/de/try#docker">Mit Docker starten</a> ·
  <a href="https://ichwars.github.io/RailKeeper/de/try#beispieldaten">Mit Beispieldaten ausprobieren</a>
</p>

## Überblick

RailKeeper bringt deine Modellbahnsammlung zusammen: Fahrzeuge, Bilder, Unterlagen,
Wartung und Decoderdaten an einem Ort. Du kannst mit einer einzelnen Lok anfangen oder
vorhandene Tabellen mit Vorschau importieren. Für die Bestandsverwaltung brauchst du keine Digitalzentrale.

- **Den Bestand wiederfinden:** Loks, Wagen und Sets durchsuchen und ihre Daten nachschlagen.
- **Unterlagen am Fahrzeug:** Bilder, Anleitungen und Beilagen beim passenden Modell ablegen.
- **Wartung im Blick:** Reinigung, Reparaturen und Umbauten mit ihrem Verlauf dokumentieren.

Der [Tester-Einstieg](https://ichwars.github.io/RailKeeper/de/try) führt vom Start bis zu
Beispielfahrzeugen und einem eigenen Fahrzeug mit Bild. Das
[Handbuch mit Bildern](https://ichwars.github.io/RailKeeper/de/guide/) hilft bei den nächsten Aufgaben.
RailKeeper ist kostenlos und quelloffen und läuft unter Windows oder mit Docker auf deinem Heimserver.

## Ansichten

| Fahrzeugbestand | Bilder und Unterlagen | Wartung |
| --- | --- | --- |
| ![Fahrzeugbestand mit synthetischen Beispielfahrzeugen](../docs/site/assets/screenshots/de/vehicles.png) | ![Bilder und Beilagen im Fahrzeugeditor](../docs/site/assets/screenshots/de/media.png) | ![Geplante Reinigung in der Fahrzeugwartung](../docs/site/assets/screenshots/de/maintenance.png) |

Die Aufnahmen zeigen eine getrennte Demo-Installation mit künstlichen Daten und den dokumentierten
Entwicklungsstand. Den Umfang des veröffentlichten Downloads findest du in den
[Release-Notizen](https://github.com/ichwars/RailKeeper/releases/latest).
Die [Abdeckungsübersicht](https://ichwars.github.io/RailKeeper/de/reference/coverage) hält
Prüfnachweise und bekannte Grenzen fest.

Teile deine Erfahrung in den [Discussions](https://github.com/ichwars/RailKeeper/discussions/categories/general).
RailKeeper hilft dir? Mit einem [Stern auf GitHub](https://github.com/ichwars/RailKeeper) unterstützt du das Projekt.

## Funktionsumfang

- Responsive Betriebsübersicht mit Bestand, Werten, Wartung, Datenqualität und Zentralenstatus in einer Ansicht
- Profilbasierter Import und Export für Fahrzeuge, Zubehör und Ausstellungslisten mit Vorschau,
  Konfliktlösung, persistenten Aufträgen, Transferverlauf und lokalen Dateien. Stammdaten verbleiben
  ausschließlich unter Einstellungen.
- Eigener Digitalzentralen-Arbeitsplatz mit konfigurierten Zentralen, Lokvergleich, Live-Status,
  Diagnose und Synchronisierung mit Vorschau vor jedem Schreibvorgang
- Persistenter Ausstellungsbetrieb mit Veranstaltungen, Teilnehmern, mehrtägiger Fahrzeugzuordnung,
  Bereitschaftsprüfung, Konfliktbehandlung, Bildern, Funktionstasten, Druck und Listensperre
- Lokaler Bestand mit SQLite, Uploads und JSON-Backups
- Fahrzeugdatensätze mit Modelldaten, technischen Feldern, Eigentumsangaben, Bildern, Anhängen, QR-Codes und übersichtlichen Leseansichten
- Artikelbestand mit generierten Inventarnummern, sortierbarer Auswahlspalte, Mengen- oder Einzelverfolgung, Lagerortbeständen, Reservierungen, Einbauten, Dokumenten und Nutzungshistorie
- Websuche nach Artikeldaten mit konfigurierbaren Quellen, Barcode-/EAN-Eingabe,
  ZXing-Kamerascanner, typisierten Gleis-Fachangaben und ausdrücklicher feldweiser Prüfung
- PDF-Berichtsdialog für Bestandsübersicht und Detaillisten mit auswählbaren Fahrzeugen, QR-Codes und Bildern
- Responsiver Bestandsablauf mit mobil optimierten Dialogen, Filtern und Kameraersatz für die Barcode-Eingabe
- Der kontrollierte ECoS-Lokabgleich liest Lokdaten, CV-Werte und statische Funktionstasten und
  schreibt Name, Adresse und Protokoll erst nach Vorschau und Bestätigung. Geschwindigkeit,
  Richtung, aktive Funktionszustände und ECoS-Anlagenobjektmanager werden nicht überwacht. Die CS3
  liest Name, Adresse und Protokoll ausschließlich in den Vergleichsbereich ein. Z21 und
  Intellibox 3 bleiben Verbindungs- und Diagnoseadapter.
- Decoder-Funktionszuordnung von F0 bis F31 mit Symbolbibliothek und gespeicherten SVG-/PNG-Grafiken
- Strukturierte CV-Werte, CV-Import und -Export, Decoderprofile, NMRA-CV8-Herstellerstammdaten und ESU-/LokProgrammer-Dateimetadaten
- Wartungen, Zustandshistorie und durchsuchbare Dokumentation je Fahrzeug
- Lokale Authentifizierung mit Ersteinrichtung, E-Mail-Adresse, Rollen, Sitzungen, Passwortänderung, tokenbasiertem Passwort-Reset und Audit-Log
- Benutzerspezifische Reihenfolge und Sichtbarkeit der Sidebar-Einträge
- Stammdatenverwaltung für Hersteller, Spurweiten, Epochen, Kategorien, Unterarten, Bahngesellschaften und Symbole
- Docker-Compose-Bereitstellung mit gehärtetem Laufzeitcontainer und persistentem `/data`-Volume
- Integrierte GitHub-Release-Prüfung mit Release-Notizen und benutzergesteuerter Aktualisierung

## Schnellstart

### Windows-Setup

Lade das Windows-x64-Setup aus dem [passenden Release](https://github.com/ichwars/RailKeeper/releases)
und prüfe die Datei. Wähle Standardbrowser oder RailKeeper-Fenster, dann starte RailKeeper
im Startmenü. Windows entfernt die Anwendung über **Installierte Apps** und behält den Bestand
standardmäßig. Bei älteren Releases findest du dort das ZIP.
[Setup und Datenübernahme](site/de/administration/deployment-configuration.md) ·
[Updates und Wiederherstellung](site/de/administration/system-operations.md).

### Windows Standalone (ohne Installation)

Lade das Windows-x64-ZIP aus einem Release herunter, entpacke es vollständig und öffne
`Start RailKeeper.exe` im Explorer. Bei Paketen mit WebView2 öffnet nur diese Datei das eigene
RailKeeper-Fenster. `RailKeeper.exe` ist der Server. Schließe das Fenster mit **X** oder
**Alt+F4**. Die Konsole startet minimiert und schließt sich, sobald RailKeeper beendet ist.
Falls die Microsoft Edge WebView2 Evergreen Runtime fehlt, kannst du sie installieren
oder `start-railkeeper.bat` im Terminal verwenden.
Der Batch-Starter öffnet den Standardbrowser und lässt sich mit **Strg+C** beenden.

Persistente Daten liegen standardmäßig außerhalb
des austauschbaren Programmordners unter `%LOCALAPPDATA%\RailKeeper\data`. Das ZIP enthält bewusst
keine Datenbank, Uploads, Backups oder einen Ordner `data`. Das Ersetzen des entpackten
Programmordners ersetzt deshalb nicht die aktiven Benutzerdaten.

Beim ersten Start nach einer älteren Portable- oder Standalone-Version kopiert RailKeeper einen
vorhandenen Ordner `data` neben `RailKeeper.exe` in den sicheren Pfad und lässt die Quelle
unverändert. Enthalten beide Pfade unterschiedliche Datenbanken oder sonstige persistente Dateien,
stoppt der Start auf einer lokalen Sicherheitsseite und verändert keine der beiden Kopien. Den
aktiven absoluten Datenpfad und eine beibehaltene Migrationsquelle sehen Administratoren unter
**Einstellungen > Allgemein**. Setze `RAILKEEPER_DATA_DIR` nur für einen ausdrücklich gewünschten
alternativen Datenpfad. Ein Pfad im Programmordner oder auf einem Wechseldatenträger kann weiterhin
verloren gehen, wenn dieser Speicherort gelöscht oder ersetzt wird. Externe Backups bleiben nötig.

Erkennt Windows Standalone unter **Einstellungen > Allgemein > Updates** ein neueres Release, nennt
die Schaltfläche die verfügbare Version und startet den Download des passenden GitHub-ZIP. RailKeeper
entpackt, installiert, ersetzt oder startet dabei nichts automatisch neu. Erstelle eine Sicherung,
beende RailKeeper, entpacke das heruntergeladene ZIP in einen neuen Programmordner und prüfe nach dem
Start den angezeigten Datenpfad sowie den Bestand. Fehlt ein vertrauenswürdiges passendes ZIP, nutze
stattdessen die verlinkte GitHub-Release-Seite.

### Docker Compose

Docker-Builds unterstützen `linux/amd64` und `linux/arm64`. Auf einem Raspberry Pi ist ein
64-Bit-ARM-Betriebssystem erforderlich; 32-Bit-ARM-Images werden nicht angeboten. Docker wählt
die passende Architektur automatisch. Entferne auf ARM64 daher ein gesetztes `platform: linux/amd64`.
Ab v0.1.22 enthalten die stabilen Images (`latest` und versionierte Release-Tags) auch ARM64.
Ältere Release-Tags werden nicht automatisch neu gebaut. `edge` folgt der Entwicklung auf `main`.

```bash
git clone https://github.com/ichwars/RailKeeper.git
cd RailKeeper
docker compose pull
docker compose up -d
```

Öffne:

```text
http://localhost:8080
```

Beim ersten Start öffnet RailKeeper die Einrichtung. Lege dort das erste Administratorkonto an.
RailKeeper enthält keine Standardzugangsdaten.

### Bestehende Docker-Installation aktualisieren

```bash
git pull
docker compose pull
docker compose up -d
```

SQLite-Datenbank, Uploads und lokale Dateien bleiben im Docker-Volume `railkeeper_data` erhalten.

Um statt `latest` ein bestimmtes Release festzulegen, trage Folgendes in `.env` ein:

```env
RAILKEEPER_IMAGE=ghcr.io/ichwars/railkeeper:v0.1.22
```

Wenn du bewusst den ausgecheckten Quellstand bauen möchtest, verwende:

```bash
docker compose up -d --build
```

### Optionale Umgebungsdatei

Kopiere `.env.example` nur dann nach `.env`, wenn du Betriebseinstellungen wie sichere Cookies,
Upload-Limits, Druckerkonfiguration oder den GitHub-Release-Endpunkt überschreiben möchtest.

Diese Containerpfade dürfen in Docker Compose nicht überschrieben werden:

```env
RAILKEEPER_DATA_DIR=/data
RAILKEEPER_MIGRATIONS_DIR=/app/migrations
RAILKEEPER_SEEDS_DIR=/app/seeds
RAILKEEPER_STATIC_DIR=/app/web
```

### Optionale Fehlerberichte direkt aus RailKeeper

Betreiber können das schwebende Formular **Fehler melden** aktivieren. Angemeldete Benutzer erstellen
damit direkt aus RailKeeper ein beschriftetes GitHub-Issue. Dafür ist ein Fine-grained Token
für das Issue-Repository erforderlich. Ein separates öffentliches Asset-Repository ermöglicht optional Screenshots. Schlägt
die Startprüfung fehl oder fehlt die Konfiguration, bleibt die Schaltfläche ein externer Link zu
GitHub Issues.

Nutzer können automatische Diagnosen abschalten; die Auswahl bleibt im Browser gespeichert.
Der Bericht enthält begrenzte Diagnosewerte zu RailKeeper-Laufzeit, Browser, Darstellung,
Navigation, Rollen, aktivierten Digitalzentralen-Typen und bereinigten Browserfehlern. Nicht erfasst
werden Bestandsdaten oder Bestandszahlen, Statistiken oder Verbindungsdetails zu verbundenen Geräten,
Zugangsdaten, Anfrageinhalte oder lokale Pfade. Screenshots sind optional, werden bereinigt und nur
nach ausdrücklicher Zustimmung öffentlich gespeichert.

Die vollständige Einrichtung und Datenschutzabgrenzung stehen im
[Leitfaden für Fehlerberichte](../docs/site/de/guide/settings/bug-reporting.md) und in den
[Bereitstellungshinweisen](../deploy/README.md#in-app-bug-reporting).

## Lokale Entwicklung

Backend:

```bash
cd backend
go test ./...
go run ./cmd/railkeeper
```

Frontend:

```bash
cd frontend
npm ci
npm run build
```

Die Produktionslaufzeit stellt das gebaute Frontend aus `frontend/dist` bereit.

Erstelle auf Windows das Setup mit dem für CI festgelegten Inno-Setup-Compiler:

```powershell
$compiler = (Get-Command ISCC.exe -ErrorAction Stop).Source
.\tools\build_windows_standalone.ps1 -SetupPayloadOnly
.\tools\build_windows_setup.ps1 -CompilerPath $compiler -PackageDir dist/windows-standalone/RailKeeper-Windows-Standalone
```

Die Skripte prüfen die Anwendungsdateien auf Benutzerdaten und erzeugen
`dist\windows-setup\RailKeeper-windows-x64-setup-v<version>.exe`. Für ein portables ZIP führe
nur `build_windows_standalone.ps1` ohne den Schalter aus.

Nützliche lokale Standardwerte:

```env
RAILKEEPER_ADDR=:8080
RAILKEEPER_DATA_DIR=./data
RAILKEEPER_MIGRATIONS_DIR=./backend/migrations
RAILKEEPER_SEEDS_DIR=./backend/seeds
RAILKEEPER_STATIC_DIR=./frontend/dist
RAILKEEPER_COOKIE_SECURE=false
RAILKEEPER_UPDATE_CHECK_URL=https://api.github.com/repos/ichwars/RailKeeper/releases/latest
```

Optionale SMTP-Einstellungen für Passwort-Reset-E-Mails lassen sich in der Admin-Oberfläche unter
`Einstellungen > Authentifizierung > SMTP für Passwort-Reset` konfigurieren. Die folgenden
Umgebungsvariablen bleiben als Vorgaben für die Bereitstellung verfügbar:

```env
RAILKEEPER_PUBLIC_URL=https://railkeeper.example.test
RAILKEEPER_SMTP_HOST=smtp.example.test
RAILKEEPER_SMTP_PORT=587
RAILKEEPER_SMTP_USER=railkeeper@example.test
RAILKEEPER_SMTP_PASSWORD=change-me
RAILKEEPER_SMTP_FROM=railkeeper@example.test
RAILKEEPER_SMTP_TLS=starttls
```

Passwort-Reset-E-Mails werden nur versendet, wenn `RAILKEEPER_PUBLIC_URL` oder die in der
Admin-Oberfläche gespeicherte öffentliche URL eine gültige HTTP(S)-Origin ist. RailKeeper leitet
versendete Reset-Links niemals aus dem `Host`-Header der Anfrage ab.

Ist SMTP nicht konfiguriert, gibt der Browser keine Passwort-Reset-Links zurück. Nur für die lokale
Wiederherstellung schreibt das Backend den Link in das Serverprotokoll.

### Optionale OCR-Erkennung für gescannte Ersatzteil-PDFs

RailKeeper liest textbasierte PDF-Ersatzteillisten direkt. Installiere für gescannte PDFs ohne
Textebene entweder `ocrmypdf` oder sowohl `pdftoppm` als auch `tesseract` auf dem Host und halte die
Werkzeuge in `PATH` verfügbar. Der OCR-Ersatz wird nur verwendet, wenn die integrierte
PDF-Texterkennung keinen verwertbaren Ersatzteiltext findet.

```env
RAILKEEPER_PDF_OCR=on
RAILKEEPER_PDF_OCR_MAX_PAGES=4
```

Setze `RAILKEEPER_PDF_OCR=off`, um den Ersatz ausdrücklich zu deaktivieren.

## Architektur

```text
backend/
  cmd/railkeeper/          Go-Einstiegspunkt
  internal/api/            HTTP-Routen, Middleware und Antwortabbildung
  internal/application/    Anwendungsfälle, Validierung, Backup und Transaktionen
  internal/infrastructure/ SQLite, Migrationen und Seed-Laden
  migrations/              SQLite-Schemamigrationen
  seeds/                   Stammdaten-Seed als JSON
frontend/
  src/app/                 Shell, Routing und globale Stile
  src/features/            Einrichtung, Auth, Fahrzeuge, Ausstellung, Import/Export, Digitalzentralen, Einstellungen
  src/shared/              API-Adapter, i18n und gemeinsame Frontend-Typen
openapi/
  railkeeper.yaml          API-Vertrag
deploy/
  README.md                Hinweise zur Bereitstellung
docs/
  architecture.md
  production-runbook.md
  roadmap.md
  security.md
```

## Sicherheit

RailKeeper ist für vertrauenswürdige, selbst gehostete Umgebungen vorgesehen. Die
Standardinstallation vermeidet dennoch die üblichen Fehler:

- kein Standard-Administratorkonto
- Argon2id-Passworthashing
- HTTP-only-Sitzungscookies
- SameSite-Cookies und CSRF-Schutz
- Rollenprüfungen für Viewer-, Editor-, Admin- und Messe-Abläufe
- Ratenbegrenzung für Einrichtung, Anmeldung und Sitzungen
- Passwort-Reset-Links per E-Mail, wenn SMTP konfiguriert ist
- Audit-Log für relevante Sicherheits- und Datenaktionen
- Upload-Größenbegrenzung und Sperre ausführbarer Anhänge
- Laufzeitdaten werden von Git ignoriert

Setze für HTTPS-Bereitstellungen:

```env
RAILKEEPER_COOKIE_SECURE=true
```

## Zähler und Badges

Die README enthält einen GitHub-Zähler für Release-Downloads. GitHub stellt weder einen
zuverlässigen öffentlichen README-Aufrufzähler noch einen allgemeinen Installationszähler für
selbst gehostete Docker-Bereitstellungen bereit. Dafür wären Drittanbietertracking,
Paketregistermetriken oder ausdrücklich aktivierte Telemetrie erforderlich. RailKeeper aktiviert
nichts davon.

## Lizenz

RailKeeper wird unter `AGPL-3.0-only` veröffentlicht. Siehe [LICENSE.md](../LICENSE.md).

RailKeeper ist eine lokale, selbst gehostete Anwendung. Die AGPL-3.0 hält Weiterentwicklungen offen
und verpflichtet Betreiber einer über ein Netzwerk bereitgestellten, veränderten Fassung, ihren
Nutzern den korrespondierenden Quellcode zugänglich zu machen. Damit schützt sie die dauerhafte
Offenheit des Projekts besser als die bisherige freizügige Lizenz. Die AGPL erlaubt kommerzielle
Nutzung. Bereits veröffentlichte Fassungen behalten die Lizenzbedingungen, unter denen sie
veröffentlicht wurden.

Die Softwarelizenz überträgt keine Rechte an Projektkennzeichen oder fremden Marken, Grafiken,
Dokumentationen oder Protokollrechten. Siehe [TRADEMARKS.md](../TRADEMARKS.md) und
[THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).

## Unterstützung

Freiwillige Zuwendungen helfen bei Entwicklungs- und Projektkosten. Sie begründen keinen Anspruch
auf kostenpflichtige Funktionen, Support, Reaktionszeiten oder besonderen Zugang.

- [GitHub Sponsors](https://github.com/sponsors/ichwars)
- [Ko-fi](https://ko-fi.com/ichwars)

Supportwege und Abgrenzungen stehen in [SUPPORT.md](../SUPPORT.md).
