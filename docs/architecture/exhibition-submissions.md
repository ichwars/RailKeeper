# Ausstellungs-Fahrzeugmeldungen / Exhibition vehicle submissions

## Deutsch

Dieses Prüfszenario konkretisiert [#452](https://github.com/ichwars/RailKeeper/issues/452) und die
Adresskonflikte aus [#454](https://github.com/ichwars/RailKeeper/issues/454). Es verwendet einen
Fahrtag mit getrennten Beständen und dient der Abstimmung nach der [Vereinsrunde](https://github.com/ichwars/RailKeeper/issues/376).

Für die Beispielmeldung genügen die Bezeichnung des Fahrzeugs, ein für die Meldung bestimmter Anzeigename, die vorgesehenen Fahrtage sowie, bei digitalem Einsatz, Protokoll und Adresse. Die
Organisation ordnet die Meldung in der Vorschau einer Ausstellung und gegebenenfalls einem
Steuerungsbereich zu. Eine stabile, nur für Meldungen verwendete Kennung pro Eintrag ermöglicht,
eine erneut eingereichte Meldung als solche zu erkennen. RailKeeper soll in der Vorschau zeigen,
welche Felder übernommen würden. Die Beteiligten können optionale Betriebsangaben für die Weitergabe vereinbaren. Kaufpreis, Standort im privaten Bestand und private Kontaktdaten
gehören nicht in die Meldedatei.

| Fall | Zu klären |
| --- | --- |
| Neue Meldung mit vollständigen Angaben | Verkehrt das Fahrzeug an den gewählten Tagen und in welchem Bereich? |
| Wiederholte Meldung derselben Kennung | Fehlen Änderungen, kann die Vorschau sie als bereits vorhanden anzeigen. Bei Änderungen soll die Organisation den Unterschied prüfen und über die Übernahme entscheiden. |
| Vorläufige Meldung ohne Adresse | Als Entwurf erkennbar halten. Vor der Betriebsfreigabe klären, ob der Einsatz digital erfolgt und welche Angaben erforderlich sind. |
| Doppelte Adresse am selben Fahrtag und im selben Bereich | Beide Fahrzeuge und die betroffenen Fahrtage zeigen. Entwurf, Korrektur und Freigabe mit einem Veranstalter durchspielen. |

Der nächste Schritt ist die Bestätigung der Pflichtfelder und der Freigaberegeln mit einem
Veranstalter. Die bestehende Konfliktprüfung des Betriebsblatts ist im
[Handbuch](../site/de/guide/exhibition/lists-and-locking.md) beschrieben.

## English

This scenario elaborates [#452](https://github.com/ichwars/RailKeeper/issues/452) and
[#454](https://github.com/ichwars/RailKeeper/issues/454). It uses an event with separate collections
and provides a basis for a discussion after the [club trial](https://github.com/ichwars/RailKeeper/issues/376).

The example submission needs a vehicle name, a display name for the submitter, running days and,
for digital operation, a protocol and address. The organizer assigns the submission to an event
and, where applicable, a control area in the preview. A stable submission-specific entry ID lets
the organizer identify a repeated submission. The preview should show which fields would be
adopted. The discussion can identify optional operating details that may be shared. Keep purchase
prices, private storage locations and private contact data out of the submission file.

| Case | What to validate |
| --- | --- |
| New submission with complete data | Confirm running days and the control area. |
| Repeated submission with the same ID | Show unchanged submissions as already present. Let the organizer review and decide on changed values. |
| Provisional submission without an address | Keep the draft recognizable. Before operational approval, identify whether digital operation and an address are required. |
| Duplicate address on the same day and in the same control area | Show both vehicles and the affected days. Walk through drafting, correction and approval with an organizer. |

Confirm the required fields and approval rules with an organizer before implementation. The
[handbook](../site/guide/exhibition/lists-and-locking.md) explains the current operating-list conflict checks.
