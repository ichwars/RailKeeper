---
title: Was ist dokumentiert und geprüft?
description: Was ist dokumentiert und geprüft?
audience: reference
status: stable
reviewedVersion: 0.3.0
lastReviewed: 2026-11-20
---

# Was ist dokumentiert und geprüft?

Alle 25 Themen haben eine deutsche und eine englische Einstiegsseite. Das ist eine Inhaltsabdeckung,
keine Behauptung, dass jedes Gerät, jede Firmware oder jeder Sonderfall vollständig getestet wurde.

## So liest du den Prüfstand

| Nachweis | Aussage | Grenze |
| --- | --- | --- |
| Quellabgleich | Anleitung mit aktuellem Code beziehungsweise Betriebsregeln abgeglichen | Kein eigener Lauf jeder Variante |
| Demo-Oberfläche | Zusätzlich echte Screenshots aus einer isolierten Testinstallation | Künstliche Daten; keine angeschlossene Zentrale |
| Hardwareprüfung | Nur dort, wo ein Kapitel einen konkreten Gerätetest ausdrücklich nennt | Gilt für dieses Gerät und diesen Firmwarestand |

Alle **150 Handbuchbilder (75 je Sprache)** wurden am **20.11.2026** aus dem Anwendungsstand für
**v0.3.0**, Commit `b630d9f2a86c6118da21a98117462a68b926c755`, neu aufgenommen. Die getrennten lokalen
Demos verwenden ausschließlich künstliche Bestände. CV-Werte darin sind keine Werkseinstellungen.
Suchtreffer und Zentralenantworten sind nur in den ausdrücklich bezeichneten Bildern simuliert.
Die Versionsanzeige stammt vom tatsächlichen Release und wurde nicht ersetzt.
Die [Bildnachweise](https://github.com/ichwars/RailKeeper/blob/main/docs/screenshot-sources.json)
halten für jede Datei Sprache, Aufnahmezeit, Version, Commit, Abmessungen und SHA256 fest.
Seiten nennen ihren Versionsbezug und die redaktionelle Prüfung; das Git-Änderungsdatum steht separat.

## Themen und Nachweise

<CoverageTable />

## Welche praktischen Abläufe sind zusätzlich geprüft?

| Übung | Tatsächlicher Nachweis |
| --- | --- |
| [F0/F1/F3](../guide/vehicles/functions-walkthrough) | Echte lokale Übernahme, gemeinsames Speichern, Herkunft und Schutz manueller Angaben |
| [Wiederherstellung](../administration/restore-exercise) | Echter Export, Vorprüfung, Restore mit CVs/Funktionen/Bild/Wartung; lokale Anmeldung erhalten; ungültige Version gesperrt |
| [Such- und Ersatzteilübung](../guide/vehicles/search-walkthrough) | Suche mit ausdrücklich simulierten Antworten; echte lokale TXT-Extraktion |
| [Setpflege](../guide/vehicles/sets) und [Werkstatt](../guide/accessories/workshop-exercise) | Gemeinsame Setänderung, echte lokale Bestandsbuchungen und Wartungsabschluss |
| [Fahrtag](../guide/exhibition/practice) | Konfliktdialog, korrigierter Eintrag, gespeicherte Sperre und erzeugter Bericht |
| [Konten und Zwei-Faktor](../administration/account-security-example) | Getrenntes Viewer-Konto, Rollenprüfung, echte TOTP-Aktivierung und frische Anmeldung |

Alle Übungen verwenden künstliche Daten. QR-Code und Authenticator-Secret werden bereits bei der
Aufnahme verdeckt. Eine öffentlich herunterladbare echte Sicherung oder Anmeldedaten gibt es nicht.

## Was bleibt offen?

- CS3-Kompatibilitätsdaten sind über dokumentierte Antwortformen und Fixtures geprüft; eine eigene vollständige Hardwareabnahme ist nicht belegt.
- Z21 und Intellibox 3 bieten noch keinen gleichwertigen Lok-/CV-Import wie ECoS. Eine Anleitung erfindet diesen Funktionsumfang nicht.
- Die Decoderbibliothek enthält weiter gekennzeichnete Modell-, Firmware- und Quellenlücken. Ein Katalogeintrag bedeutet nicht, dass jede CV dieses Modells interpretiert werden kann.
- Die SMTP-Zustellung in ein getrenntes Testpostfach ist [separat geprüft](../administration/smtp-password-reset). Windows-/Docker-Migrationsabläufe, physische Kamera/Scanner sowie native Druck-/PDF-Dialoge sind durch diese Demo nicht abgenommen. Weitere Netzwerkausfälle und Restore-Konstellationen benötigen eigene Prüfungen.

## Wie halten wir das aktuell?

Die Themenliste und Prüfhinweise kommen aus [docs/coverage.json](https://github.com/ichwars/RailKeeper/blob/main/docs/coverage.json).
Die automatische Prüfung erfasst Routen, API-Bereiche, Übersetzungsschlüssel und Konfigurationsvariablen.
Sie prüft Sprachpaare, Metadaten, Bilddateien und die Zuordnung zu Handbuchthemen. Zusätzlich müssen
Laufzeitversion, stabile Dokumentationsversion, zweisprachige Changelogs, Release Notes und sämtliche
Bildnachweise zusammenpassen. Geänderte Bilddateien benötigen passende Prüfsummen und Aufnahmebelege.
Inhaltliche Richtigkeit und Hardwareverhalten bleiben eigene Prüfaufgaben.

Änderungen an einem Arbeitsablauf aktualisieren seine Anleitung und beide Sprachen im selben Pull Request. Unter `docs` prüft `npm run check` Tests, Zuordnungen und den Website-Build. [Eine Lücke melden](https://github.com/ichwars/RailKeeper/discussions/categories/q-a).

[Die Kompatibilitätstabelle](command-station-compatibility) nennt je Anschluss Funktionen, Belege und offene Geräteprüfungen. Z21 besitzt einen begrenzten Abgleich bekannter Adressen, Intellibox 3 weiterhin nur Test und Diagnose.
