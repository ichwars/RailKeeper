---
title: Darstellung
description: Designmodus wählen und helle sowie dunkle Varianten getrennt konfigurieren.
audience: user
status: stable
reviewedVersion: 0.3.4
lastReviewed: 2026-12-28
---

# Darstellung

Öffne **Einstellungen > Darstellung**. Wähle **System**, **Hell** oder **Dunkel** und prüfe die Lesbarkeit in der gewünschten Variante. Du kannst die Varianten für hell und dunkel getrennt einstellen.

<GuideFigure name="appearance" alt="Heller und dunkler Modus lassen sich getrennt anpassen." caption="Heller und dunkler Modus lassen sich getrennt anpassen. Künstliche Demodaten in v0.3.0. Anklicken für die volle Größe." />

Unter **Einstellungen > Darstellung** werden Farbmodus sowie helle und dunkle Variante von
RailKeeper gesteuert. Jede Änderung wirkt sofort. Eine getrennte Speichern-Schaltfläche gibt es
nicht.

## Designmodus

| Modus | Verhalten |
| --- | --- |
| **System** | Folgt der Hell-/Dunkel-Vorgabe des Betriebssystems oder Browsers. |
| **Hell** | Verwendet dauerhaft die konfigurierte helle Variante. |
| **Dunkel** | Verwendet dauerhaft die konfigurierte dunkle Variante. |

Die Design-Schaltfläche am unteren Ende der Seitenleiste stellt dieselbe Moduswahl als Schnellzugriff
bereit. Jeder Klick wechselt von Dunkel zu Hell, von Hell zu System und von System zu Dunkel.

Ein reines Messe-Konto kann diesen Schnellzugriff verwenden, obwohl es die Einstellungen nicht
öffnen darf. Die Auswahl wirkt in diesem Browser, die Messe-Rolle darf sie aber nicht in das
geschützte Profil schreiben.

## Helle und dunkle Varianten konfigurieren

RailKeeper speichert getrennte Einstellungen für beide Farbmodi. Eine Änderung der hellen Variante
verändert die dunkle Variante nicht und umgekehrt.

| Option | Helle Variante | Dunkle Variante | Wirkung |
| --- | --- | --- | --- |
| Hintergrund | Neutral, Warm, Kühl | Neutral, Warm, Kühl, OLED Schwarz, Schieferblau, Waldgrün | Ändert Grund-, Panel- und Eingabeflächen. |
| Akzent | Grün, Türkis, Blau, Orange, Lila, Rot, Gold | Grün, Türkis, Blau, Orange, Lila, Rot, Gold | Ändert interaktive und hervorgehobene Farben. |
| Stil | Klassisch, Leuchtend, Lebendig, Kompakt, Kontrast | Klassisch, Leuchtend, Lebendig, Kompakt, Kontrast | Ändert Kartenschatten, Abstände in Einstellungskarten oder den Kontrast von Trennlinien und Sekundärtext. |

Bei ausgewähltem **System** verwendet RailKeeper automatisch die konfigurierte helle Variante, wenn
das System helle Farben anfordert, und die konfigurierte dunkle Variante bei dunkler Vorgabe. Beide
Varianten bleiben deshalb sinnvoll, auch wenn weder Hell noch Dunkel erzwungen wird.

**OLED Schwarz** steht nur für den dunklen Hintergrund bereit und verwendet eine schwarze
Grundfläche sowie sehr dunkle Panels. **Kompakt** verkleinert derzeit hauptsächlich die Abstände
innerhalb der Einstellungskarten; es ist keine globale Tabellendichte. **Kontrast** verstärkt Trennlinien
und zurückgenommene Texte, ersetzt aber nicht Browser-Zoom oder Bedienungshilfen des Betriebssystems.

## Speicherung und Benutzerbezug

Der gewählte Modus und alle sechs Variantenoptionen werden im Browser sowie im Profil des aktuellen
Benutzers gespeichert. RailKeeper lädt die Optionen beim Start der angemeldeten Anwendung und
wendet sie auf Seiten, Dialoge und Bedienelemente an.

**Darstellung gespeichert** bestätigt die Profiländerung. Bei einem Verbindungsfehler
zeigt der aktuelle Browser die lokale Auswahl weiter an. Wähle die Option nach
wiederhergestellter Verbindung erneut, um sie auch im Profil zu speichern.

Anwendungssicherung und Wiederherstellung schließen Benutzer-Profileinstellungen absichtlich aus.
Darstellungsvorgaben gehören daher nicht zur Anwendungssicherung.

## Fehlerbehebung

| Symptom | Prüfen |
| --- | --- |
| Systemmodus wechselt unerwartet | Farbmodus des Betriebssystems oder Browsers prüfen. Der Systemmodus folgt diesem Signal. |
| Hintergrund oder Akzent scheinen wirkungslos | Prüfen, ob die Anwendung gerade die bearbeitete helle oder dunkle Variante verwendet. |
| Ein anderer Browser zeigt ein früheres Design | Einstellungen mit demselben Benutzer öffnen und neu laden. Nach einem Verbindungsfehler den Modus oder die Variante bei Bedarf erneut wählen. |
| Kompakt verdichtet die Bestandstabellen nicht | Derzeit verkleinert der Stil hauptsächlich Abstände innerhalb der Einstellungskarten. |
| Kontrast reicht weiterhin nicht aus | Kontrast-Stil mit Browser-Zoom und Bedienungshilfen des Betriebssystems kombinieren. |
