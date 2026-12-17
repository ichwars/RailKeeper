---
title: Bestand exportieren
description: Bestand exportieren.
audience: user
status: development
reviewedVersion: main
lastReviewed: 2026-10-23
---

# Bestand exportieren

**Ziel:** Eine überprüfbare Bestandsdatei für Tabellen oder eine andere RailKeeper-Installation erzeugen. Admin, Editor und Viewer dürfen exportieren. Reine Messe-Konten sind auf Ausstellungslisten beschränkt.


<GuideFigure name="import-export" alt="Exportprofile bestimmen Datenbereich und Dateiformat." caption="Exportprofile bestimmen Datenbereich und Dateiformat. Künstliche Demodaten, keine Werkseinstellungen. Anklicken für die volle Größe." />

## Einen Export erstellen

1. Öffne **Import/Export > Profil anlegen** und wähle die Richtung **Export**.
2. Wähle den benötigten Bereich und das Format. Ein CSV-Profil enthält genau **Fahrzeuge** oder **Zubehör**. Ausstellungslisten und mehrere Bereiche benötigen **JSON**.
3. Wähle **Neuer Export** und das Profil; alternativ starte über das aktive Profil.
4. Prüfe Bereiche und Format und wähle **Export ausführen**.
5. Lade das Ergebnis über **Datei herunterladen** herunter.

Lade benötigte Dateien innerhalb von 30 Tagen herunter. RailKeeper entfernt ältere Exportaufträge und
ihre Dateien automatisch. Ein Admin kann Exportdateien auch vorher löschen. Der angezeigte Speicherort
liegt auf dem RailKeeper-Server.

## Welches Format passt?

| Zweck | Format |
| --- | --- |
| Fahrzeug- oder Zubehörfelder im Tabellenprogramm prüfen | CSV |
| Mehrere Bereiche mit Beziehungen in eine andere Installation übertragen | RailKeeper-JSON |
| Fahrzeugsets mit individuellen Mitgliedern übertragen | CSV mit Set-Spalten oder RailKeeper-JSON |
| Lesbare Liste drucken oder als PDF speichern | Report im Fahrzeugbestand beziehungsweise in der Ausstellung |
| Bestand samt Medien wiederherstellen | [Anwendungssicherung](../../administration/backup-restore) |

Eine Suche oder Auswahl im Fahrzeugbestand wird nicht automatisch zur Auswahl eines Transferauftrags. Prüfe den Umfang im Exportdialog.

## Grenzen beachten

- Eine Exportdatei darf höchstens 25 MiB groß sein. Der Export verarbeitet bis zu 20.000 Datensätze
  einschließlich untergeordneter Einträge.
- Pro Konto sind bis zu 40 gespeicherte Aufträge und 250 MiB Exportdateien möglich. Für die gesamte
  Installation gelten 400 Aufträge und 1 GiB. Ein Konto kann einen Export gleichzeitig ausführen,
  installationsweit können zwei laufen. Laufende Exporte reservieren Platz für die Ausgabedatei.
- Unter Linux, macOS und Windows prüft RailKeeper vor dem Export zusätzlich den freien Speicherplatz.
- Pro rollierendem 60-Sekunden-Fenster kann ein Konto fünf Exportaufträge anlegen und drei
  ausführen. Für die gesamte Installation gelten 30 neue Aufträge und zwölf Ausführungen.
  Ein neu angelegter Wiederholungsauftrag zählt zum Anlegebudget.

Ein Exportpaket ist keine vollständige Sicherung. Fahrzeugmedien, CV-Datensätze, Funktionen, Wartungen und lokale Anmeldedaten gehören nicht in den Fahrzeugtransfer. Die aktuelle JSON-Paketstruktur wird serverseitig versioniert und beim [Import](file-import) geprüft; ändere Kennungen, Paketversionen oder Prüfsummen nicht von Hand.

Behandle Exportdateien als private Bestandsdaten. Preise, Lagerorte und Notizen können darin enthalten sein.
