---
title: RailKeeper installieren
description: RailKeeper installieren.
audience: admin
status: development
reviewedVersion: main
lastReviewed: 2026-11-01
---

# RailKeeper installieren

Wähle zuerst, wo dein Bestand liegen soll: auf einem Windows-PC oder auf einem eigenen Server. RailKeeper benötigt keinen Cloud-Dienst. Auf dem eigenen Server greifst du über den Browser auf die Anwendung zu.

## Windows-Setup

1. Wähle in den [GitHub-Releases](https://github.com/ichwars/RailKeeper/releases) den gewünschten
   Kanal und lade das Windows-x64-Setup aus dem zugehörigen Release.
   [Download prüfen und Signaturstatus](../reference/code-signing-policy).
2. Starte das Setup und wähle **Standardbrowser** oder **RailKeeper-Fenster mit Microsoft WebView2**.
   Das Setup installiert RailKeeper für dein Windows-Konto. Die Browserwahl benötigt keine
   WebView2-Runtime. Beim eigenen Fenster zeigt der Assistent die Datenschutzhinweise und bietet
   eine fehlende Runtime zum Download an.
3. Öffne **RailKeeper** im Startmenü. Lege beim ersten Aufruf deinen Admin an. Es gibt kein
   Standardpasswort. Prüfe unter **Einstellungen > Allgemein > Speichernutzung** den aktiven Pfad.

Der Standard ist `%LOCALAPPDATA%\RailKeeper\data`. Das Programm liegt getrennt unter
`%LOCALAPPDATA%\Programs\RailKeeper`. Ein bewusst gesetztes `RAILKEEPER_DATA_DIR` muss
für das Setup ein absoluter Pfad außerhalb der Programm- und Profilordner sein.
Das RailKeeper-Fenster schließt über **X** oder **Alt+F4**. Beim Browserstart stoppt **Strg+C** in
der Serverkonsole die Anwendung. Dieselbe Setup-Version lässt sich erneut starten, um den
Startmodus zu ändern.

### Vom ZIP wechseln

Beende das ZIP-Programm und sichere die Daten. Das Setup verwendet den bestehenden Standardbestand.
Das Setup zeigt den Zielordner und ob dort bereits eine Datenbank liegt. Es schlägt ZIP-Datenordner
neben der Setup-Datei sowie in Downloads, Dokumente und Desktop vor. Wähle einen Vorschlag oder
durchsuche die Ordner manuell. Für Daten neben der alten EXE wähle deren `data`-Ordner. Die vorhandene
Quelle bleibt als Sicherung erhalten. Bei zwei unterschiedlichen Beständen zeigt das Setup beide
Pfade und stoppt die Übernahme. Lass das Feld bei einem erneuten Versuch leer, um den bisherigen
Standardbestand zu verwenden. Richte bei Bedarf einen separaten absoluten Datenpfad ein.

Releases vor Einführung des Setups enthalten weiterhin das ZIP. Entpacke ein solches ZIP vollständig
und starte `Start RailKeeper.exe` oder bei älteren Ausgaben `start-railkeeper.bat`.
[Updates, Datenpfade und Wiederherstellung](system-operations).

## Docker: auf deinem eigenen Rechner oder Server

Voraussetzung sind Git und Docker Compose. Die [Compose-Datei](https://github.com/ichwars/RailKeeper/blob/main/docker-compose.yml) bindet den Dienst zunächst nur an den eigenen Rechner.

Docker-Builds unterstützen AMD64 und ARM64, auch Raspberry Pi mit einem 64-Bit-ARM-Betriebssystem.
32-Bit-ARM wird nicht unterstützt. Docker wählt die Architektur automatisch; entferne auf ARM64
ein gesetztes `platform: linux/amd64`. Ab v0.1.22 enthalten die stabilen Images sowohl unter
`latest` als auch unter versionierten Release-Tags ARM64. Ältere Release-Tags bleiben unverändert.

```sh
git clone https://github.com/ichwars/RailKeeper.git
cd RailKeeper
docker compose pull
docker compose up -d
```

Öffne auf diesem Rechner `http://localhost:8080` und richte den Admin ein. Dauerhafte Daten liegen im Volume `railkeeper_data`, im Container unter `/data`. Lösche dieses Volume nicht beim Austausch der Anwendung.

## Zugriff von anderen Geräten

Für das Heimnetz oder einen Reverse Proxy muss der Betreiber die Erreichbarkeit ausdrücklich konfigurieren. Verwende für Netzwerkzugriff HTTPS und die passende öffentliche URL. Sichere Cookies benötigen HTTPS; bei einem bewusst nur lokalen HTTP-Test muss die Cookie-Einstellung dazu passen. Deaktiviere keine Anmeldung oder Rollenprüfung, um ein Verbindungsproblem zu umgehen.

| Einstellung | Bedeutung |
| --- | --- |
| `RAILKEEPER_DATA_DIR` | Dauerhafter Datenordner; kein austauschbarer Programmordner |
| `RAILKEEPER_PUBLIC_URL` | Adresse, unter der Benutzer RailKeeper erreichen, auch für Rücksetzlinks |
| `RAILKEEPER_COOKIE_SECURE` | Standard `auto`: sichere Cookies bei konfigurierter öffentlicher HTTPS-URL; `true`/`false` bleiben explizite Vorgaben |
| `RAILKEEPER_LOGIN_PARALLEL` | Aktive Passwortprüfungen, Standard 2, Bereich 1–4; je Vorgang bis 256 MiB einplanen |
| `RAILKEEPER_LOGIN_QUEUE` | Begrenzte Warteplätze, Standard 8, Bereich 0–64 |
| `RAILKEEPER_LOGIN_WAIT_MS` | Maximale Wartezeit, Standard 1000 ms, Bereich 0–2000; 0 weist sofort ab |
| `RAILKEEPER_LOGIN_MEMORY_MB` | Budget aktiver Passwortarbeit, Standard 512 MiB, Bereich 256–1024; mindestens Parallelität × 256, zuzüglich Prozess-/GC-Reserve |
| `RAILKEEPER_TRUSTED_PROXY_CIDRS` | Nur die eigenen vertrauenswürdigen Proxy-Netze |
| `RAILKEEPER_DIGITAL_CENTER_TARGETS` | Optionale Beschränkung auf bestimmte Digitalzentralen |
| `RAILKEEPER_SETUP_REQUIRE_CODE` | Auf `true` setzen, wenn eine lokal gebundene Windows-Standalone-Instanz über eine lokale Weiterleitung erreichbar ist |

Die vollständige Konfiguration mit TLS, Uploadgrenzen, SMTP, OCR und Druckern steht im [Betriebshandbuch](https://github.com/ichwars/RailKeeper/blob/main/docs/production-runbook.md). Danach: [erstes Fahrzeug](../guide/quick-start) und [Sicherung](backup-restore).

## Ziele für Digitalzentralen

Mit `RAILKEEPER_DIGITAL_CENTER_TARGETS` kannst du Zentralenverbindungen optional einschränken.
Wenn du die Einstellung nutzt, trage durch Kommas getrennte Werte im Format
`protokoll=private-IP:port` in die Compose-Datei `.env` oder in die Umgebung des RailKeeper-Prozesses ein.
Erstelle den Container neu oder starte RailKeeper neu, um Änderungen zu übernehmen.

```dotenv
RAILKEEPER_DIGITAL_CENTER_TARGETS=z21=192.168.10.21:21105,cs3=192.168.10.22:80,ecos=192.168.10.23:15471,ecos=192.168.10.23:80
```

Verwende `z21` für Z21 und Intellibox 3 und setze private IPv6-Adressen in eckige Klammern.
Nimm den ECoS-Port 80 in die Liste auf, wenn du Webfunktionen für Bilder oder gespeicherte Daten
nutzt. Bei gesetzter Liste müssen alle aufgelösten IP-Adressen eines Hostnamens für das jeweilige
Protokoll und den Port eingetragen sein. Ungültige Einträge verhindern den Start.

Bei fehlendem oder leerem Wert gilt das Standardverhalten. Vorhandene Zentralen funktionieren weiter,
und neue richtest du unter [Digitalzentralen](digital-centers) ein. Die Prüfungen für private
Netzwerkadressen und Protokolle gelten in beiden Fällen.

## Erststart im Browser prüfen

<GuideFigure name="installation-first-admin" alt="Ersteinrichtung einer tatsächlich leeren lokalen Installation." caption="Die echte leere Demo verlangt ein eigenes erstes Administratorkonto. Sie zeigt den Browserablauf, keine Windows-Installation oder Docker-Inbetriebnahme." />

Bei Windows Standalone mit reiner Loopback-Bindung und ohne konfigurierte externe URL
oder Proxy öffnest du die lokale RailKeeper-Adresse und legst den ersten Admin ohne Code an.
Das geht im RailKeeper-Fenster oder im Standardbrowser. Wenn du eine lokal gebundene Instanz
über eine lokale Weiterleitung erreichbar machst, setze vorher `RAILKEEPER_SETUP_REQUIRE_CODE=true`.

Bei Netzwerk- oder Proxyzugriff liest du den Einmalcode aus `setup-code.txt` im lokalen
Datenordner des Servers. Für Docker nutze `docker compose cp railkeeper:/data/setup-code.txt - | tar -xOf -`.
Unter Windows Standalone ist der Datenordner standardmäßig `%LOCALAPPDATA%\RailKeeper\data`.
Ein ausdrücklich konfigurierter Ordner hat Vorrang. Der Code erscheint nicht in der öffentlichen
Status-API, in Backups oder Diagnoseexporten.

Trage einen Benutzernamen, eine gültige E-Mail-Adresse und ein Passwort mit mindestens zwölf
Zeichen samt Wiederholung ein. Gib den Code ein, wenn das Formular ihn verlangt. Der Code
wird nur bei erfolgreicher Einrichtung verbraucht. Bereits eingerichtete Installationen behalten ihre Anmeldung.
Prüfe danach die Anmeldung und unter **Einstellungen > Allgemein > Speichernutzung** den Datenpfad.

[Konten und Zwei-Faktor-Anmeldung einrichten](account-security-example) · [SMTP und Rücksetzlinks](smtp-password-reset) · [Update-Schrittfolge](system-operations).

## Anmeldeverfügbarkeit und Browserbelege

Nach vollständiger Anmeldung erhält der Browser einen zufälligen, HttpOnly-geschützten
Beleg für ein eigenes Anmeldebudget (höchstens 30 Tage, zehn Browser pro Konto).
Passwort und gegebenenfalls Zwei-Faktor-Code bleiben bei jeder Anmeldung erforderlich.
Unbekannte Browser teilen das bisherige Kontobudget von zehn Versuchen in fünf Minuten.
Ein unbekannter Angreifer kann das eigene Budget eines bekannten Browsers nicht verbrauchen.
IP-Limit und globale Kapazitätsgrenzen gelten weiterhin, auch bei gemeinsamer NAT-Adresse.

Unter **Einstellungen → Authentifizierung → Benutzerverwaltung → Anmeldung freigeben** kann
ein angemeldeter Administrator die Kontobudgets zurücksetzen und Browserbelege widerrufen.
Die Aktion wird protokolliert; Passwort, Zwei-Faktor-Schutz und bestehende Sitzungen bleiben
erhalten. Konto-, Passwort-, Rollen- und Zwei-Faktor-Änderungen widerrufen die Belege ebenfalls.
App-Backups enthalten diese lokalen Authentifizierungsdaten nicht. Neue Browser und
andauernde Überlast bleiben durch die vorhandenen Limits begrenzt.
