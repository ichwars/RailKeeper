# Anwenderpilot / User pilot

## Deutsch

Der [Anwenderpilot](https://github.com/ichwars/RailKeeper/issues/444) prüft, welche Aufgaben
fünf Personen über 14 tatsächliche Nutzungstage selbstständig ausführen können. Mindestens zwei
Personen steigen neu ein. Die Gruppe deckt auch Decoderarbeit und Vereinsbetrieb ab. Dem Pilot
liegt ein veröffentlichter oder eindeutig identifizierter Build zugrunde. Jede Person hält Build,
Betriebssystem, Installationsweg und Browser fest. Für erste Versuche genügt ein getrennter
Testbestand mit Beispieldaten.

1. Unter Windows das ZIP entpacken und starten. Vom Start bis zum ersten eigenen Fahrzeug mit Bild
   die Zeit messen. Bei einem Abbruch den letzten erreichten Schritt festhalten. Nach einem
   Neustart das Fahrzeug und sein Bild erneut öffnen. Das Zehn-Minuten-Ziel gilt für den Erstversuch.
2. Fahrzeugbestand und Sets bearbeiten, Zubehör buchen sowie Decoder und CVs anhand dokumentierter
   Beispieldaten prüfen. Einem Fahrzeug eine Bewertung, eine Wartung und ein Dokument hinzufügen.
3. Einen Fahrtag anlegen, Fahrzeuge zuordnen und einen Adresskonflikt erkennen und lösen. Mit der
   passenden Rolle den Bericht öffnen. Berechtigungen bei der Weitergabe einer Liste beachten.
4. Zwei Sitzungen denselben Datensatz bearbeiten lassen. Konfliktmeldung und Datenerhalt prüfen.
   Ein App-Backup in eine getrennte Testinstanz importieren und den Bestand erneut öffnen.
5. Pro zugewiesener Aufgabe Ergebnis, Hilfebedarf und ersten Blocker erfassen. Ziel sind mindestens
   90 % ohne Entwicklereingriff. Ausgelassene Aufgaben, Abbrüche und nur technisch simulierte Fälle
   getrennt ausweisen. In öffentlichen Berichten ausschließlich Beispieldaten verwenden.

Die [unabhängige Build- und Restore-Abnahme](independent-qualification.md) prüft den Betrieb.
Die [Vereinsrunde](https://github.com/ichwars/RailKeeper/issues/376) sammelt freiwillige öffentliche
Rückmeldungen. Die beiden Ergebnisse ergänzen den Anwenderpilot.

### Hilfe und Feedback erproben

Für [#451](https://github.com/ichwars/RailKeeper/issues/451) startet der Versuch an einem
ungespeicherten Fahrzeugentwurf. Die Person soll herausfinden, wann eine Inventarnummer leer
bleiben darf, und anschließend den Meldeweg für Fehler sowie den Einstieg für Ideen finden.
Die Eingaben sollen beim Öffnen, Wechseln und Schließen der Hilfe erhalten bleiben. Erfasst werden
Sprache, Beispielwert, gefundener nächster Schritt und benötigte Unterstützung. Danach lassen sich
Feldhilfe und Suche für Decoder/CV, Importvorschau und Ausstellung priorisieren.

Der klickbare deutsche Entwurf wurde am 4. Dezember 2026 in Chromium ohne Netzwerk
mit einer synthetischen Inventarnummer geprüft. Feldhilfe, Vorschauen für Fehler und Ideen,
Schließen per Esc und Fokusrückgabe funktionierten. Der Eingabewert blieb bei allen Wechseln
erhalten. Sprache, Auffindbarkeit und nächster Schritt werden mit Teilnehmenden erprobt.

## English

The [user pilot](https://github.com/ichwars/RailKeeper/issues/444) checks what five people can do
independently over 14 actual days of use. At least two participants are new to RailKeeper. The
team also covers decoder workflows and club operations. Use a published or explicitly identified
build. Record the build, operating system, installation path and browser for each participant.
Start with a separate collection using sample data.

1. On Windows, extract the ZIP and start RailKeeper. Time the first attempt through creating an
   original vehicle with a photo. If the attempt stops, record the last step. Reopen the vehicle
   and photo after a restart. The first-attempt target is ten minutes.
2. Edit vehicles and sets, book accessory stock, and review decoders and CVs using documented
   sample data. Add a valuation, a maintenance entry and a document to a vehicle.
3. Set up a running day, assign vehicles and resolve an address conflict. Open the report using
   the appropriate role. Check permissions when sharing a list.
4. Use two sessions to edit the same record. Check conflict feedback and data preservation.
   Import an app backup into a separate test installation and reopen the collection.
5. For each assigned task, record the result, help needed and first blocker. The target is at
   least 90% completed without developer intervention. Record skipped tasks, abandoned attempts
   and simulated cases separately. Use sample data in public reports.

The [independent build and restore exercise](independent-qualification.md) covers operation.
The [club trial](https://github.com/ichwars/RailKeeper/issues/376) collects voluntary public feedback.
Both complement the structured user pilot.

### Test Help & Feedback

For [#451](https://github.com/ichwars/RailKeeper/issues/451), start with an unsaved vehicle draft.
Ask the participant to determine when the inventory number can be left blank and to find both the
bug reporting and idea entry points. Opening, switching and closing help should preserve their
inputs. Record language, sample value, next step and help needed. Use the results to prioritize
field help and search for decoders/CVs, import previews and exhibitions.

The German interactive prototype was checked in Chromium offline on 4 December 2026 with
a synthetic inventory number. Field help, both feedback previews, Escape, and focus return
worked. The entry was preserved throughout. Participant testing covers language, discoverability,
and identification of the next step.
