# Änderungsprotokoll

[English](CHANGELOG.md)

Diese Datei dokumentiert alle wesentlichen Änderungen an RailKeeper.

## [0.3.5] - 2026-12-28

Dieses Release bündelt die Änderungen seit dem veröffentlichten v0.3.3. Der Tag v0.3.4
dokumentiert den ersten Release-Versuch, der bei der Windows-Qualifikation endete.

### Darstellung und Tabellen

- RailKeeper verwendet appweit dieselben Schriftgrößen, Zeilenhöhen und Abstände.
  Die Kennzahlen im Fahrzeugbestand setzen Zahlen und Beschriftungen klarer voneinander ab.
  Das RailKeeper-Symbol erscheint wieder im Browser-Tab. [#504]
- Unter **Einstellungen > Darstellung** lassen sich Hintergrund, Akzent und Stil für Hell und
  Dunkel getrennt festlegen. Der Systemmodus folgt dem Betriebssystem. Die Auswahl wirkt sofort
  auf Seiten, Dialoge und Bedienelemente und wird im Benutzerprofil gespeichert. [#504]
- Tabellen verwenden gemeinsame Kopfzeilen, Aktionsspalten und Seitensteuerungen. Im
  Fahrzeugbestand bleibt **Aktionen** beim horizontalen Scrollen rechts sichtbar. Der vertikale
  Scrollbalken erscheint bei Mausinteraktion oder Fokus unter dem Tabellenkopf, ohne die
  Tabellenbreite zu verändern. Paginierte Listen bieten je nach Ansicht 15, 30, 50 oder 100
  Einträge pro Seite. [#504]
- Das Drei-Punkte-Menü bei Sets und Einzelfahrzeugen unterstützt die Tastatur. Escape schließt
  das Menü und gibt den Fokus an die Schaltfläche zurück. [#504]
- Fahrzeug- und Setbilder füllen ihren Kartenbereich mit einem mittigen Ausschnitt. Die Bilder
  bleiben innerhalb der abgerundeten Rahmen. Karten nutzen einheitliche Breiten. In der Karten-
  und Tabellenansicht erscheint dasselbe Setbild. [#505]

### Fahrzeugsets und Sicherungen

- Gemeinsame Beilagen liegen unter **Set bearbeiten > Uploads** unterhalb des Setbilds. Dateien
  lassen sich hochladen, per Drag-and-drop ablegen, kategorisieren, beschriften, als Vorschau
  anzeigen und herunterladen. Mehrere Beilagen lassen sich als ZIP herunterladen oder nach
  Bestätigung gemeinsam löschen. Passende Web-Dokumente lassen sich als Set-Beilage übernehmen.
  [#503], [#504]
- Beim Löschen des letzten Fahrzeugs eines Sets weist der Bestätigungsdialog darauf hin, dass
  RailKeeper auch das Set und seine Beilagen entfernt. [#504]
- SQLite-Migration 0089 ergänzt die Tabelle für Set-Beilagen. Backupformat 30 sichert ihre
  Metadaten, Dateiinhalte und Set-Zuordnung. Kompatible ältere Sicherungen lassen sich weiterhin
  wiederherstellen. [#504]

### Abhängigkeiten und CI

- Der Windows-Bestandserhalt-Test berücksichtigt Backupformat 30 als unterstütztes Format.
  Die reguläre CI prüft die Bestandserhalt-Vergleiche bereits vor dem Release.
- Der Browsertest öffnet die schreibgeschützte Wertentwicklung über das aktuelle Kurzmenü.

- Lucide React wurde auf 1.96.0, Vite auf 8.4.6 und das Vite-Plug-in für React auf 6.4.0
  aktualisiert. [#506]
- Die GitHub-Action für den Go-Lintjob verwendet Version 10.0.0. Der geprüfte Go-Linter bleibt
  auf Version 2.14.0. [#507]
- Die getrennte Frontend-Lint-Umgebung verwendet typescript-eslint 8.77.0. [#508]

## [0.3.3] - 2026-12-22

### Anmeldung, Konten und Ersteinrichtung

- Anmeldungen verlangen JSON und weisen fremde Browser-Ursprünge ab. Lokaler Betrieb und Betrieb
  hinter einem vertrauenswürdigen Reverse Proxy bleiben möglich. [#489]
- Die TOTP-Einrichtung prüft das aktuelle Passwort vor der Ausgabe des Schlüssels und erneut vor der
  Aktivierung. Versuche werden begrenzt. Der Einrichtungscode für den ersten Admin erscheint als
  maskierte Eingabe. Die direkte lokale Windows-Ersteinrichtung bleibt ohne Code möglich. [#490],
  [#491]
- Neue Passwörter benötigen bei Ersteinrichtung, Kontoverwaltung, Änderung und Rücksetzung
  mindestens zwölf Unicode-Codepunkte. Bereits gespeicherte Passwörter funktionieren weiterhin.
  [#495]
- Per E-Mail verschickte Rücksetzlinks verwenden HTTPS. Die öffentliche Bestätigung bleibt
  einheitlich. Kontosuche, Link-Erstellung und Versand laufen in einer begrenzten
  Hintergrundwarteschlange mit Zeitlimit. Lokaler HTTP-Betrieb bleibt möglich. [#475], [#494]
- Je Konto bleibt ein gültiger, unbenutzter Rücksetzlink bis zur Nutzung oder zum Ablauf bestehen.
  Weitere Anfragen lösen in dieser Zeit keine zusätzliche E-Mail aus. SQLite behält höchstens einen
  Reset-Datensatz pro Konto und die jüngsten 1.000 Audit-Einträge zu Reset-Anfragen. [#478], [#492]

### Bestand, Messe und Dateiverarbeitung

- Reine Messe-Konten sehen im Funktionspicker nur aktive Symbole. Die Verwaltungsansicht ist für
  diese Konten gesperrt. [#493]
- Der Generator prüft Funktionssymbol-SVGs vor dem Parsen auf maximal 64 KiB und weist DTD-
  Deklarationen ab. [#477]
- QR-Vorschau und Druckansicht zeigen den Code als Bild. PNG- und SVG-Downloads bleiben verfügbar.
  [#488]
- Fahrzeugbilder, Set-Bilder und Anhänge aus wiederhergestellten Sicherungen werden mit serverseitig
  bestimmtem Dateityp ausgeliefert. Unsichere Formate werden als Downloads behandelt. Vorschauen
  bleiben auf geeignete Dateitypen begrenzt. HTML-Anhänge öffnen sich in einer isolierten Vorschau.
  [#486]
- Zubehörimporte sowie Schreibzugriffe für Fahrzeuganhänge, Stammdaten und Digitalzentralen prüfen
  die JSON-Größe vor dem Dekodieren. Für die meisten Anfragen gelten 64 KiB, für Funktionssymbol-
  Einträge 5 MiB. [#479]

### Backup, Export und Windows-Migration

- Der Backup-Export beschränkt Dateizugriffe auf das Upload-Verzeichnis und weist symbolische Links
  ab. [#474]
- SQLite-Migrationen und die Übernahme älterer Windows-Daten bleiben in ihren vorgesehenen
  Verzeichnissen. Verlinkte Skripte und umgeleitete Datei- oder Verzeichniszugriffe werden
  abgewiesen. Das gilt auch für das Staging und den Migrationsbeleg. [#476]
- Exportjobs haben Größen-, Bestands- und Parallelitätsgrenzen pro Konto und pro Installation. Ein
  Export umfasst bis zu 20.000 Datensätze und 25 MiB. RailKeeper prüft auf unterstützten Systemen
  den freien Speicherplatz und löscht abgelaufene Aufträge und Dateien nach 30 Tagen. [#480]
- Für das Anlegen und Ausführen von Exportjobs gelten zusätzlich persistente Limits pro Konto und
  Installation je rollierendem 60-Sekunden-Fenster. [#482]

### Digitalzentralen und externe Abrufe

- ECoS-TCP-Antworten und Live-Daten haben Grenzen für Zeilen, Anzahl und Gesamtgröße. RailKeeper
  schließt Verbindungen, die die Protokollgrenzen überschreiten. [#481]
- Artikel- und Medienabrufe prüfen das tatsächlich verwendete öffentliche HTTP(S)-Ziel. Umgebungs-
  Proxys bleiben für diese Abrufe deaktiviert und gemeinsam genutzte Adressbereiche sind gesperrt.
  Digitalzentralen verwenden validierte private Zieladressen und die zum jeweiligen Protokoll
  passenden Ports. [#483], [#484]
- Mit `RAILKEEPER_DIGITAL_CENTER_TARGETS` lassen sich Z21, Intellibox 3, ECoS und CS3 zusätzlich auf
  ausdrücklich freigegebene IP-Adressen und Ports begrenzen. Docker Compose reicht die Einstellung
  weiter. [#485]

### Laufzeit, Abhängigkeiten und CI

- Die Docker-Laufzeit verwendet ein minimales Image ohne Shell und einen unprivilegierten Benutzer.
  Das zwischenzeitlich aktualisierte Basisimage liefert in einer Buildstufe Zertifikate und
  Zeitzonendaten. Die native Prüfung deckt Linux AMD64 und ARM64 ab. [#469], [#487]
- Die Dokumentations-Build-Abhängigkeiten wurden aktualisiert. Repository-Checkouts in CI speichern
  Git-Anmeldedaten standardmäßig nicht weiter. [#474]
- Die Go-Abhängigkeiten für Kryptografie, Bildverarbeitung und Systemaufrufe wurden aktualisiert.
  Die Laufzeit-Kryptografiebibliothek erhielt ein weiteres Update. [#470], [#497]
- Frontend-Abhängigkeiten für Symbole, Typen, Compiler, Bundler und Browser-Simulation wurden
  aktualisiert. Die Größenänderungstests simulieren Pointer Capture, um Browser-Verhalten
  abzudecken. [#471], [#498]
- Die isolierten Frontend-Lint-Abhängigkeiten wurden in zwei Schritten aktualisiert. [#473], [#500]
- Die fest gepinnten Aktionen für Codeanalyse, Upload von Scan-Berichten und Veröffentlichung der
  Doku-Artefakte wurden aktualisiert. [#472], [#499]
- Der ungenutzte manuelle Sicherheitstest-Pilot einschließlich Workflow, Testumgebung, Skripten und
  Dokumentation wurde entfernt. Frühere lokale Testartefakte bleiben von Git und Docker-Builds
  ausgeschlossen. [#496]

## [0.3.2] - 2026-12-13

### Windows-Setup, Updates und Umstieg

- RailKeeper wird für Windows x64 als Setup-EXE für das aktuelle Windows-Konto installiert. Das
  Setup verwendet die offiziellen RailKeeper-Motive, legt einen Startmenüeintrag an und lässt
  zwischen Standardbrowser und einem eigenen RailKeeper-Fenster mit WebView2 wählen. Für WebView2
  gibt es einen vollständigen deutschen und englischen Datenschutzhinweis. Fehlt die Runtime,
  kann sie nach Zustimmung direkt von Microsoft installiert werden. [#467], [#430], [#433], [#435]
- Das Setup erkennt einen vorhandenen Bestand im Zielordner und schlägt gefundene Datenordner
  entpackter ZIP-Ausgaben vor. Ein alter Bestandsordner kann auch manuell gewählt werden. Updates
  behalten den Startmodus und den Bestand, sichern vorhandene Daten vor dem Wechsel und weisen
  ältere Installerversionen ab. Die Update-Anzeige unterscheidet Setup- und ZIP-Downloads. [#467]
- Die Windows-Deinstallation behält den Bestand standardmäßig. Daten im Standardordner, alte
  RailKeeper-WebView2-Profile und vom Setup angelegte Wiederherstellungskopien können getrennt
  gelöscht werden. Manuelle Sicherungen und die gemeinsam genutzte WebView2 Runtime bleiben
  erhalten. [#467]
- Das Schließen des RailKeeper-Fensters beendet den lokalen Server geordnet. Windows-Dialoge folgen
  der Anzeigesprache des Systems. Der Erststartdialog ist auch bei kleinem Arbeitsbereich
  bedienbar. [#429], [#430], [#459], [#438]

### Ersteinrichtung, Bestand und Hilfe

- Bei direkter lokaler Windows-Ersteinrichtung lässt sich der erste Admin ohne Einrichtungscode
  anlegen. Beim Zugriff aus dem Netzwerk oder über einen Proxy bleibt der Code erforderlich. [#434]
- Externe Ersatzteilabfragen sind standardmäßig deaktiviert und können in den Einstellungen
  separat freigegeben werden. Lokale Belege und Quellen bleiben nutzbar. [#432]
- Die mobile Navigation lässt sich mit Escape schließen und gibt den Fokus an die Menüschaltfläche
  zurück. Der Bestandsfilter „Keine fällige Wartung“ beschreibt seine Auswahl genauer. [#461]
- Die Dokumentation ergänzt überprüfte Beispiele zur SMTP-Passwortwiederherstellung, zu
  Fehlermeldungen, persönlichen Ansichten und Vereinsabläufen. Sie präzisiert außerdem die
  belegten Decoder-Quellen für ESU und Uhlenbrock. [#461], [#441], [#428]

### Sicherheit und Auslieferung

- Go 1.27.5, SQLite 1.64.0, age 1.4.0, Frontend-Bibliotheken und CI-Werkzeuge übernehmen die
  seit v0.3.0 integrierten Aktualisierungen. Das Alpine-Docker-Image verlangt gepatchte
  BusyBox- und SSL-Pakete. [#458], [#466]
- Die verschlüsselte Kontaktoption für Fehlermeldungen akzeptiert klassische und hybride
  age-Empfänger. Bereits konfigurierte Schlüssel bleiben verwendbar. Die direkte veraltete
  OpenPGP-Abhängigkeit entfällt. [#416], [#466]
- Die Release-Pipeline veröffentlicht das geprüfte Windows-Setup mit SHA-256 und Build-Attestierung.
  Die Authenticode-Signierung ist ausgesetzt. Die Docker-Images für Linux AMD64 und ARM64 enthalten
  Software-Stücklisten und Build-Herkunftsnachweise. Die CI prüft Upgrade und Restore eines
  App-Backups vom vorherigen Stable. [#467], [#423], [#421], [#422]

## [0.3.1-beta.1] - 2026-11-30

### Geändert

- Das Windows-ZIP startet RailKeeper über `Start RailKeeper.exe` im eigenen WebView2-Fenster.
  Der Starter zeigt beim ersten Start den vollständigen Datenschutzhinweis auf Deutsch oder
  Englisch. Der Standardbrowser bleibt als Alternative verfügbar, auch wenn WebView2 fehlt.
  Beim Schließen des Programmfensters beendet RailKeeper den lokalen Server kontrolliert.
- Die direkt auf demselben Windows-PC erreichbare Ersteinrichtung legt den ersten Administrator
  ohne Code an. Für Netzwerk- oder Proxyzugriffe gilt der Einrichtungscode weiterhin.
- Externe Ersatzteilabfragen sind standardmäßig ausgeschaltet und lassen sich in den
  Einstellungen gezielt aktivieren.
- Das Windows-ZIP enthält Versionsinformationen, Programmsymbol und Drittanbieter-Lizenzen.
  Die Release-Pipeline prüft das native Paket, seine SHA-256-Prüfsumme und Herkunft.
  Docker-Builds liefern Software-Stücklisten und Herkunftsnachweise.

### Geprüft

- Die CI prüft das Upgrade von der letzten stabilen Version und das Einspielen ihrer
  unveränderten RailKeeper-Sicherung. Der alte OpenPGP-Testgenerator wurde durch synthetische
  Testdateien ersetzt.

## [0.3.0] - 2026-11-20

- Zubehörsets mit Stücklisten, Fahrzeugbilder per Ziehen sortieren, direkte Mehrfachuploads im Schnellmenü sowie ZIP-Download und bestätigtes Löschen ausgewählter Unterlagen.

- Sicherungsformat 29 erhält den Setinhalt. Ältere Sicherungen bleiben einlesbar. Die Releaseprüfung gleicht Roadmap und Laufzeitversion ab.

## [0.2.0] - 2026-11-09

### Hinzugefügt

- Manuelle Fahrzeugbewertungen mit Stichtagen, Herkunft, Berichtigungen und erhaltenem Verlauf.
  Die Sammlungsauswertung trennt Währungen und weist fehlende Bewertungen ausdrücklich aus.
- Getrennte Decoderexemplare, Ein- und Ausbauten, CV-Arbeitsgruppen und archivierte Teilstände
  mit Originalquellen. Indizierte CVs behalten ihre vollständige Identität und Herkunft.
- Wiedererkannte Browser, Schutz vor wiederverwendeten Zwei-Faktor-Codes und gezielte
  Freigabe gesperrter Anmeldungen durch Administratoren.
- Persönliche Bestandsansichten, geführte Ersteinrichtung sowie zusätzliche Anleitungen
  für Decoder, Wertentwicklung, Datenerhalt und Betreiberübergabe.

### Geändert

- Die Digitalzentralen-Ansicht hält den letzten Lesestand bis zum erneuten Einlesen vor.
  Lesen, Vergleichen, Übernehmen und ausdrücklich bestätigte Geräteänderungen bleiben getrennt.
- Oberfläche, Schriftgrößen, lokale Schriften und eigene Steuerelemente folgen einheitlich
  dem bestehenden Design. Zubehör nutzt die Bestandsdarstellung; schmale Ansichten, Dialoge,
  Aktionsflächen und globale Navigation wurden überarbeitet.
- Fahrzeug-, Artikel-, Decoder-, Bewertungs-, Authentifizierungs- und Ausstellungslogik sind
  in kleinere Fachmodule mit geprüften Grenzen ausgelagert. Bestehende API-Verträge bleiben erhalten.
- App-Backups verwenden Formatversion 28. Kompatibilitätsprüfung und Wiederherstellung
  erhalten unterstützte ältere Sammlungsdaten; lokale Benutzer und Konfiguration bleiben getrennt.
- Go 1.27.3 ist für Modul, Analyse, CI und native Builds vereinheitlicht. Verbindliche Größen-,
  Architektur-, Abdeckungs-, Race-, Fuzz- und HTTP-Vertragsprüfungen sichern Änderungen ab.

### Behoben

- Fehlgeschlagene Speicher- und Importvorgänge erhalten Entwürfe und bieten erneutes Laden
  beziehungsweise Speichern an. Konflikte werden vor einer Übernahme sichtbar geprüft.
- Abmeldung nach Sitzungswiderruf, mobile Beschriftungen, Datei- und Zahlenfelder sowie
  überlagernde Aktionen und unpassende Popup-Geometrie wurden korrigiert.
- Bewertungsberechnungen behandeln unbekannte historische Werte nicht als null. Sets werden
  über ihre Fahrzeuge gezählt; Setpreise werden nicht zusätzlich zur Sammlung addiert.

### Sicherheit

- Anmeldung und Passwortprüfung sind zeitlich und mengenmäßig begrenzt; Rollen-, CSRF-,
  Cookie-, Upload- und private Dateizugriffsprüfungen wurden verstärkt.
- Abhängigkeiten und Buildwerkzeuge wurden aktualisiert und für Windows sowie Linux AMD64/ARM64
  geprüft. Bestehende Authentifizierungsdaten werden weder in Sammlungsbackups veröffentlicht
  noch beim Einspielen einer solchen Sicherung überschrieben.

## [0.1.22] - 2026-11-01

### Hinzugefügt

- Stabile Docker-Images für Linux AMD64 und ARM64 mit nativen Start-, SQLite-, Frontend- und
  Sicherheitsprüfungen vor Veröffentlichung gemeinsamer Tags. Raspberry Pi benötigt ein 64-Bit-ARM-OS.
- Gemeinsames Lesen, Vergleichen und Übernehmen von ECoS-Lokdaten, gespeicherten CVs und statischen
  Funktionstasten unter Erhalt von Entwürfen und unvollständigen Abgleichergebnissen.
- Hersteller-/Modellprofile der Decoderbibliothek, indizierte CVs, Dateiimporte, Funktionskennzeichen
  sowie prüfbare herstellerspezifische CV-Erklärungen und Vorschläge.
- Zuschnitt, Freistellung und ECoS-Export von Lokbildern sowie ausdrücklich bestätigte direkte
  Bildübertragung mit Vorschau und Prüfergebnis.
- Zweisprachige Handbuch-Anleitungen für Import, Bilder, Betrieb und Wiederherstellung.

### Geändert

- SQLite auf 1.61.1 mit passender libc 1.79.0 aktualisiert; Lucide, Vite und GitHub Actions erneuert.
- Laufzeitversion, Docker-Beispiele und stabile Dokumentationsmetadaten stehen auf v0.1.22.
- App-Backups verwenden Formatversion 24 mit Kompatibilitätsprüfung für ältere unterstützte
  Backups. Vor dem Update App-Daten und persistentes Volume sichern.

### Entfernt

- Anlagenarbeitsbereich, Modul-/Gleisplanung, Planungs-APIs und Planner-Rolle entfernt.
  Zubehörreservierungen und Einbauten in Fahrzeugen bleiben erhalten. Vorhandene Anlagenzuordnungen
  werden archiviert, Reservierungen freigegeben und Einbauten unter Erhalt des Eigentumsbestands
  ins Ursprungslager zurückgeführt.

### Sicherheit

- Go-Mindestversion auf 1.26.10 erhöht, um die von `govulncheck` erkannten erreichbaren
  Standardbibliotheks-Sicherheitslücken zu beheben.
- Die transitive Frontend-Abhängigkeit `source-map-js` ist auf 1.2.2 aktualisiert und behebt
  GHSA-68fv-2mgg-jv7q.
- Abgekündigte OpenPGP-Imports zu GO-2026-5932 durch die gepflegte ProtonMail-Implementierung
  ersetzt. Version-1-MDC-Prüfung und sämtliche Grenzen des ECoS-Backupimports bleiben erhalten.

## [0.1.21] - 2026-10-03

### Geändert

- Go- und SQLite-Abhängigkeiten sowie React, Lucide, Vite, Vitest, Coverage und weitere
  Frontend-Build- und Testpakete wurden auf den aktuellen, bereits geprüften Stand von `main`
  aktualisiert. Das Frontend-Paket verwendet explizit ES-Module.
- Dependabot aktualisiert Vitest und die zugehörigen Pakete gemeinsam. Node-25-Updates bleiben
  für das auf Node 24 basierende Docker-Build ausgeschlossen.
- Laufzeitversion, Docker-Installationsbeispiele und Versionsmetadaten der Dokumentation sind
  auf v0.1.21 abgestimmt.
- Neue Versionen mit passenden Release-Notizen werden nach erfolgreicher `main`-CI automatisch
  als GitHub-Release veröffentlicht. Der Release-Workflow startet die vorhandenen Docker- und
  Windows-Builds für den geprüften Tag.

### Sicherheit

- Die Frontend-Sperrdatei enthält die aktualisierten Undici-Abhängigkeiten zur Behebung bekannter
  Sicherheitslücken.
- Abhängigkeits-Pull-Requests führen Go- und npm-Sicherheitsprüfungen aus. Der npm-Audit umfasst
  auch die Entwicklungsabhängigkeiten für Build und Tests.
- Docker-Images werden in Pull-Requests lokal gebaut und mit Trivy geprüft, ohne sie zu
  veröffentlichen. Images von `main` und Release-Tags werden weiterhin veröffentlicht und geprüft.
- Die SHA-Pinnungen der GitHub Actions einschließlich CodeQL wurden aktualisiert.

## [0.1.20.4] - 2026-09-03

### Geändert

- Ausstellungen erhalten eine separate Druckansicht im A4-Querformat. Sie enthält alle
  gespeicherten Einträge der ausgewählten Veranstaltung mit Bildern, Modell- und Steuerungsdaten,
  Fahrtagen, Verfügbarkeit, Status, vollständigen Funktionstasten und Notizen. Bildschirmfilter
  begrenzen den Ausdruck nicht; Navigation und Bedienelemente werden nicht mitgedruckt.
- Z21 bietet eine zeitlich und mengenmäßig begrenzte, rein lesende Vorschau bekannter
  Lokadressen. Intellibox-Transportauswahl und Z21-Diagnose grenzen verfügbare und noch geplante
  Fähigkeiten deutlicher ab. Diese Abläufe schreiben nichts auf die Zentrale.

### Behoben

- Drucken wartet auf die Bilder und bleibt beim Wechsel zu einer noch nicht geladenen
  Ausstellung gesperrt. Ältere Freitext-Funktionsbelegungen bleiben erhalten. Versteckte
  Zeilenaktionen verursachen in der Ausstellungsansicht keinen Seitenüberlauf mehr.
- ECoS weist unvollständige Kompatibilitätsantworten ab und unterscheidet sie von vollständigen
  Antworten mit noch nicht verifizierter Firmware.
- Parallele Änderungen und Autosaves im Anlagenzwilling bewahren andere ungespeicherte Entwürfe.
  Positionshistorie, Konflikt-Neuladen und verspätete Antworten nach Modulwechseln wurden korrigiert.
- Der Gleisplaner sichert Drag-Vorgänge, Spurweitenprüfung, Materialanalyse und transaktionales
  Snapping ab. Modulport-Vorschauen berücksichtigen ungespeicherte Platzierungen;
  Dimensionsänderungen dürfen vorhandene Ports nicht außerhalb der Modulgrenzen verschieben.

## [0.1.20.3] - 2026-08-28

### Hinzugefügt

- Märklin CS3 und CS3 Plus können ihre Loklisten über die bekannten read-only Endpunkte in den
  Digitalzentralen-Arbeitsbereich einlesen. Diagnose, Vergleich, Konfliktprüfung sowie das Anlegen
  und Zuordnen von RailKeeper-Fahrzeugen bleiben vom Schreiben auf die Zentrale getrennt.
- Fahrzeug-CSV-Dateien erkennen vollständige Sets, Set-Mitgliedschaften und individuelle
  Mitgliedsbezeichnungen. Die Importvorschau zeigt Setänderungen vor der Übernahme ausdrücklich an.
- Stammdaten lassen sich über eine zugängliche Mehrfachauswahl gesammelt deaktivieren.

### Geändert

- Fahrzeug- und Zubehörtabellen verwenden persistente, größenverstellbare Spalten. Mobile
  Fahrzeugansicht, Pflichtfeldkennzeichnung, kontextbezogene Ausstellungssteuerung, Typografie,
  Design-Tokens und reduzierte Bewegung wurden konsolidiert.
- Statusmeldungen der Artikelsuche unterscheiden tatsächlichen Fortschritt klarer von
  unbestimmten Verarbeitungsphasen. Temporäre Arbeitsunterlagen wurden aus `docs/` entfernt und
  die Dokumentationsregeln präzisiert.

### Behoben

- Set-Mitgliedsbezeichnungen und nicht zugeordnete Bestandsfelder bleiben beim CSV-Ersetzen
  erhalten. Set-Zeilen, Auswahl-, Daten- und Aktionsspalten bleiben auch nach Größenänderungen
  ausgerichtet.
- CS3-Fahrzeugentwürfe und externe Zuordnungen bewahren den Anbieter `cs3`, statt fälschlich als
  ECoS-Zuordnung gespeichert zu werden.

### Sicherheit

- CS3-HTTP-Ziele werden vor dem Abruf auf private LAN-Adressen begrenzt. Loopback-, Link-Local-,
  öffentliche und gemischte DNS-Ziele werden abgewiesen, geprüfte DNS-Ergebnisse für den Abruf
  fest gebunden und Weiterleitungen bleiben gesperrt.
- Das Laufzeit-Image erzwingt aktualisierte Alpine-OpenSSL-Pakete.

## [0.1.20.2] - 2026-08-24

### Geändert

- Import- und Exportprofile zeigen Richtung, Status, Bereiche und Format in einer gemeinsamen,
  einheitlich ausgerichteten Tabelle.
- Startaktionen verwenden kompakte, zugängliche Symbole. Lange CSV-Zuordnungen und Prüfergebnisse
  bleiben in den Importdialogen vollständig scrollbar und bedienbar.
- Go-, SQLite-, Frontend- und GitHub-Actions-Abhängigkeiten wurden aktualisiert.

### Behoben

- Tabellenversatz und gequetschte untere Bereiche im Import/Export-Arbeitsbereich wurden beseitigt.
- Die Importprüfung kann auch bei umfangreichen CSV-Zuordnungen bis zur Bestätigung fortgesetzt
  werden.

### Sicherheit

- Administratoren können ausschließlich abgebrochene Transferaufträge nach Bestätigung dauerhaft
  löschen. Die Einschränkung wird serverseitig durchgesetzt und der Vorgang protokolliert.

## [0.1.20.1] - 2026-08-24

### Hinzugefügt

- Fahrzeugsets können ein eigenes Hauptbild erhalten, das in Bestand, Mobilansicht und Setdialogen
  verwendet und über einen eigenen Upload-Ablauf verwaltet wird.
- Der Digitalzentralen-Arbeitsbereich kann geprüfte ECoS-Lokomotiven sicher übernehmen und bei
  ausdrücklicher Freigabe fehlende Lokomotiven kontrolliert auf dem Gerät anlegen.

### Geändert

- Import- und Exportprofile erscheinen gemeinsam mit eindeutiger Richtung, Bereichen, Format und
  Status. Fahrzeug-CSV-Dateien unterstützen alle 62 Transferfelder sowie gespeicherte,
  benutzergeprüfte Spaltenzuordnungen.
- Navigation und persönliche Arbeitsbereichssichtbarkeit sind konsistenter synchronisiert.
- Sicherungen verwenden Formatversion 20 und enthalten die Hauptbildzuordnung von Fahrzeugsets.

### Behoben

- Teilweise und ältere Fahrzeug-CSV-Dateien bewahren bei Ersetzungen alle nicht zugeordneten
  Bestandsfelder. Unvollständige Zuordnungen, unbekannte Wahrheitswerte und widersprüchliche
  Profilangaben werden vor der Übernahme abgewiesen.
- CSV-Schutzzeichen bleiben über Export und Rückimport verlustfrei. JSON-Pakete der Version 1
  werden strikt nach ihrem historischen Schema verarbeitet.
- ECoS-Lesevorgänge, Fahrzeugzuordnung, Schreibkonflikte und Rückmeldungen wurden gegen veraltete,
  unvollständige oder mehrdeutige Gerätezustände gehärtet.

### Sicherheit

- ECoS-Schreibvorgänge bleiben auf explizit freigegebene Abweichungen begrenzt und werden nach dem
  Schreiben am Gerät verifiziert.
- CSV-Formelinjektion, Upload-Reihenfolge und transaktionale Importübernahme werden ohne stille
  Datenänderungen behandelt.

## [0.1.20] - 2026-08-22

### Hinzugefügt

- Die neu gestaltete Übersicht bündelt Bestandskennzahlen, Wartung, Wertentwicklung und
  Bestandsstruktur in kompakten Karten und Diagrammen. Detaildialoge und direkte Filtersprünge
  führen von den Kennzahlen zu den betroffenen Fahrzeugen und Zubehörartikeln.
- Persistente Datentransferprofile und eine nachvollziehbare Auftragshistorie unterstützen
  versionierte Exporte, Importvorschauen, Konfliktentscheidungen und die transaktionale Übernahme
  geprüfter Fahrzeug-, Zubehör- und Messedaten.
- Der Arbeitsbereich **Digitalzentralen** bietet gespeicherte Sitzungen, Lok-Arbeitslisten,
  Soll-Ist-Vergleiche und passive Live-Telemetrie. Schreibvorgänge erfordern eine ausdrückliche,
  zeitlich begrenzte Freigabe und eine abschließende Bestätigung.
- Der Messebetrieb besitzt einen eigenen responsiven Arbeitsbereich für Listen, Einträge,
  Sperrzustände und bewusst bestätigte Konfliktausnahmen.
- Die eigenständig gezeichnete **RailKeeper Werkstatt-Linie** ersetzt alle mitgelieferten
  Funktionsgrafiken. 94 Symbole mit aktiver, inaktiver und druckoptimierter Palette decken die 86
  bekannten ECoS-Funktionsbeschreibungscodes sowie neutrale Rückfalltypen ab.

### Geändert

- Datentransfer, Digitalzentralen und Messe verwenden kompakte, zweisprachige und responsive
  Bedienoberflächen mit app-eigenen Steuerelementen und dauerhaft gespeicherten Arbeitsständen.
- Sicherungen verwenden Formatversion 19, enthalten Datentransferprofile und
  Messe-Konfliktausnahmen und bewahren eigene Symbolschlüssel. Beim Einspielen älterer Sicherungen
  bleibt die aktuell installierte mitgelieferte Symbolbibliothek geschützt.
- ECoS-Codes bleiben ausschließlich als neutrale Kompatibilitätsmetadaten erhalten. RailKeeper
  übernimmt keine Funktionsgrafiken oder grafischen Quelldateien des Herstellers.

### Sicherheit

- Rollen- und Messegrenzen werden für die neuen Arbeitsbereiche serverseitig durchgesetzt.
  Importvorschau, Pfadprüfung, atomare Exportreservierung und transaktionale Übernahme behandeln
  Transferdateien als nicht vertrauenswürdige Eingaben.
- Digitalzentralen lesen standardmäßig nur passiv. Schreibvorgänge bleiben auf geprüfte
  Abweichungen, kurzlebige Freigaben und eine explizite Benutzerbestätigung begrenzt.

## [0.1.19.2] - 2026-08-19

### Geändert

- Fahrzeugsets sind im Bestand standardmäßig eingeklappt. Unterschiedliche Kategorien und
  Gattungen der Mitglieder werden ausdrücklich als verschieden zusammengefasst. Hierarchie,
  Auswahlfelder und Setdialoge folgen dem kompakten, ausgerichteten Layout.
- Die Artikelsuche priorisiert Treffer mit den meisten gefundenen Feldern, verwendet den Score als
  stabilen Gleichstandsentscheid und zeigt auf dem Desktop dezentere Trefferaktionen.

### Behoben

- Setdaten lassen sich im vollständigen Seteditor mit denselben validierten Auswahllisten wie bei
  Einzelfahrzeugen bearbeiten und speichern.
- Setwerte dienen nur noch als Vorgaben beim Anlegen und überschreiben keine Mitgliedsdaten.
  Einzelne Fahrzeuge eines Sets können eigene Kategorie-, Gattungs-, Modell-, Technik-, Lager- und
  Zustandswerte behalten und bearbeiten, ohne das kanonische Set zu verändern.
- Setansicht und Seteditor, Mitgliedsausrichtung, Kontrollkästchen, Hierarchielinien und responsive
  Layouts werden auf Desktop und Mobilgeräten konsistent dargestellt.

## [0.1.19.1] - 2026-08-17

### Geändert

- Der dreistufige Dialog zur Fahrzeuganlage folgt jetzt dem abgestimmten kompakten Desktop- und
  Mobil-Layout. Dazu gehören eine klarere Schrittnavigation, dezente Aktionen, responsive
  Suchtreffer und eine fokussierte Prüfung übernommener Artikeldaten.
- Sets erhalten eine dauerhaft gespeicherte, automatisch vergebene `RK-SET`-Inventarnummer und
  erscheinen in Tabellen-, Karten- und Mobilansicht als übergeordnete Zeile mit sortierten Wagen.

### Behoben

- Die Setanlage bewahrt geprüfte Artikelfelder und Bilder, validiert jeden Wagen, trennt Entwürfe
  anhand des exakten Benutzernamens und beachtet die konfigurierten Quellen der Artikelsuche.
- Gruppierung, Sortierung, optionale Spalten, gefilterter Mitgliederzugriff, Duplizieren, Bearbeiten,
  Löschen, Wiederherstellung und Bestandsbewertung bleiben auch bei Teil- und Altdaten konsistent.
- Kompakte Aktionen, Vorschaubild-Platzhalter, Spaltenausrichtung, Suchfeldbreite, Hierarchielinien
  und schmale Ansichten entsprechen jetzt dem abgestimmten Bestandslayout.

## [0.1.19] - 2026-08-16

### Hinzugefügt

- Die Fahrzeuganlage führt in drei Schritten durch Typ und Grunddaten, optionale Barcode- oder
  Websuche sowie die übrigen Fahrzeugdaten.
- Zusammengehörige Fahrzeuge können als Set mit gemeinsamen Artikel-, Erwerbs-, Lager- und
  Zustandsdaten sowie eigenen Inventar- und Fahrzeugnummern angelegt werden. Sets erscheinen in
  Tabellen- und Mobilansicht als aufklappbare Gruppe.
- Das zweisprachige Handbuch dokumentiert jetzt zusätzlich Import und Export, allgemeine
  Einstellungen sowie die Verwaltung allgemeiner und artikelbezogener Stammdaten.

### Geändert

- Die Setanlage validiert alle Mitglieder vor externen Bildabrufen. Gemeinsame Setdaten bleiben bei
  der Bearbeitung einzelner Mitglieder geschützt, und Setpreise fließen genau einmal in die
  Bestandsbewertung ein.
- Der OpenAPI-Vertrag, Sicherungen und Wiederherstellungen enthalten das Setmodell und seine
  geordneten Mitglieder.

### Behoben

- Ausgewählte Artikelfotos bleiben bei der Setanlage erhalten; ECoS-Entwürfe verwenden weiterhin
  den vollständigen Speicherpfad für Zuordnung, CV-Werte und Funktionen.
- Fahrzeug-Kurzmenüs bleiben auch bei geringer Höhe vollständig erreichbar.
- Die Aktionsspalte der Stammdatenverwaltung bleibt am rechten Tabellenrand sichtbar und verursacht
  keinen horizontalen Seitenüberlauf mehr.

## [0.1.18] - 2026-08-16

### Hinzugefügt

- Die Fahrzeugübersicht bietet pro Benutzer gespeicherte Spaltenauswahl und -reihenfolge,
  zusätzliche Bestandsfilter, eine erweiterte Suche sowie kompakte, aufklappbare Mobilkarten.
- Fahrzeuge erfassen jetzt Erwerb, Kaufpreis und -datum, Lagerung, Zustand und Verpackung. Listen-
  und Kaufwerte werden für Fahrzeuge und Zubehör getrennt ausgewertet und in der Übersicht
  nachvollziehbar zusammengefasst.
- Stammdaten können sicher deaktiviert, reaktiviert und nur dann gelöscht werden, wenn keine
  fachlichen Referenzen bestehen. Herkunft und Status bleiben in Exporten und Sicherungen erhalten.
- Die Windows-Standalone-Ausgabe kann verfügbare Versionen anzeigen und das passende ZIP direkt
  herunterladen. Die Anwendung schützt bestehende Installationen durch dauerhafte Datenpfade,
  validierte SQLite-Sicherungen und automatische Sicherungskopien vor Migrationen.
- Das zweisprachige RailKeeper-Handbuch dokumentiert Einrichtung, Übersicht, Fahrzeuge, Wartung,
  Medien, Decoder/CV, Suche, Zubehör und Ausstellungsbetrieb.

### Geändert

- CSV-Import und -Export umfassen alle skalaren Fahrzeugfelder. Eindeutige deutsche und englische
  Überschriften, zusätzliche Aliase und die bestehende Änderungsvorschau ermöglichen einen
  verlustfreien RailKeeper-CSV-Rundlauf.
- Die Fahrzeugübersicht unterstützt `PluX12`; Aktionsmenüs bleiben in Tabellen- und Mobilansichten
  sichtbar und tastaturbedienbar.

### Behoben

- Kennzahlen der Übersicht bleiben auf breiten Ansichten in einer gemeinsamen Zeile.
- Fahrzeug-Kurzmenüs werden nicht mehr an Tabellen- oder Bildschirmrändern verdeckt.
- Windows-Aktualisierungen trennen Programmpaket und Benutzerdaten, statt Daten im
  Installationsordner durch entpackte Dateien zu gefährden.

### Sicherheit

- Vor Datenbankmigrationen wird eine konsistente SQLite-Sicherung erstellt; unsichere oder
  mehrdeutige Windows-Datenpfade blockieren den Start mit einer verständlichen Diagnose.
- Stammdatenimporte und -änderungen bewahren referenzierte historische Werte und erzwingen die
  serverseitigen Lebenszyklusregeln.

## [0.1.17.6] - 2026-08-15

### Geändert

- Die Konfiguration von Digitalzentralen führt jetzt in vier klaren Schritten von der Adapterwahl
  über Konfiguration und Verbindungstest bis zur bewussten Aktivierung.
- Verbindungstest, Diagnose, technische Details, ECoS-Meldungen und Sicherheitsumfang sind in
  einem gemeinsamen Arbeitsbereich zusammengeführt.
- Adapter können aktiviert, deaktiviert und vollständig entfernt werden. Der ECoS-Live-Monitor
  bleibt an einen erfolgreichen Test und eine aktive Verbindung gebunden.
- Die neue Oberfläche passt sich ohne horizontalen Überlauf an schmale Ansichten an.

## [0.1.17.5] - 2026-08-15

### Geändert

- Der Anlagen-Arbeitsbereich bleibt über den Direktzugriff verfügbar, wird aber nicht mehr in der
  Hauptnavigation angezeigt.

## [0.1.17.4] - 2026-08-14

### Behoben

- Die Spaltenüberschriften für Hersteller, Artikelnummer und Lagerung behalten ihre vorgesehenen
  Breiten und überlagern sich in der konfigurierbaren Zubehör-Tabelle nicht mehr.

## [0.1.17.3] - 2026-08-14

### Hinzugefügt

- Dateien für Repository-Zuständigkeit, Beiträge, Verhaltensregeln, Support, Projektkennzeichen und
  Drittanbieterhinweise wurden ergänzt.
- Die Zubehör-Tabelle bietet eine persistente Spaltenauswahl für Bild, Inventarnummer, Hersteller,
  Artikelnummer, Name, Art, Spur, Bestand und Lagerung. Inventarnummer und Name können nicht
  gleichzeitig ausgeblendet werden.

### Geändert

- Neue RailKeeper-Fassungen stehen unter `AGPL-3.0-only`, damit veränderte, über ein Netzwerk
  angebotene Fassungen offen bleiben und ihren Nutzern den korrespondierenden Quellcode anbieten.
  Bestehende Releases behalten ihre bisherigen Lizenzbedingungen; die AGPL erlaubt weiterhin
  kommerzielle Nutzung.
- Die Projektunterstützung verweist nur noch auf GitHub Sponsors und Ko-fi als freiwillige
  Zuwendungen ohne Vorteile, bezahlten Support, SLA oder besonderen Zugang.
- Die ECoS-Anbindung liest nur noch Lokstammdaten, CV-Werte und statische Funktionsdefinitionen.
  Der Schreibabgleich bleibt nach Prüfung und Bestätigung auf Name, Adresse und Protokoll begrenzt.
- Aktuelle Geschwindigkeit, Richtung, aktive Funktionszustände, Lokbilder, Schaltartikel,
  Fahrwege, S88, Booster und weitere ECoS-Objektmanager wurden aus Abfragen und UI-Verträgen
  entfernt.
- Archivieren, Wiederherstellen und endgültiges Löschen stehen in Tabellen-, Kachel- und
  Kompaktansicht als direkte, beschriftete Symbolaktionen zur Verfügung. Das bisherige
  Drei-Punkte-Menü entfällt.

## [0.1.17.2] - 2026-08-14

### Hinzugefügt

- Der Anlagen-Arbeitsbereich bietet jetzt einen interaktiven digitalen Zwilling, bearbeitbare
  technische Positionen, Modulports, Gleispläne, Revisionsvorschauen, Materialreservierungen und
  den Austausch von Gleisbibliotheken.
- Die Gleisplanung unterstützt geprüfte Tillig-Geometrien, Flexgleise, Übergangsbögen,
  Höhenprofile, freie Planobjekte, Abstandsprüfungen, Steigungsgrenzen und Verbindungsanalysen.
- Die Zubehörübersicht bietet eine persistente Tabellen- und Kachelansicht sowie eine kompakte
  Mobilansicht.
- Administratoren können vollständig unbenutzte Zubehörartikel nach ausdrücklicher Bestätigung
  endgültig löschen.

### Geändert

- Die Anlagen-Navigation ist wieder aktiv und öffnet den erweiterten Arbeitsbereich.
- Aktionen in Zubehörzeilen und -karten verwenden dasselbe tastaturbedienbare Menüverhalten.

### Behoben

- Hersteller importierter Gleise bleiben erhalten und Gleisbibliotheken werden stabil geladen.
- Zubehör-Aktionsmenüs bleiben an Tabellen- und Mobilkartenrändern sichtbar, lange Metadatenfelder
  in Karten bleiben klar getrennt.

### Sicherheit

- Die endgültige Zubehörlöschung wird serverseitig auf Administratoren begrenzt und abgewiesen,
  sobald Bestand, Käufe, Bewegungen, Reservierungen, Einbauten, Historie, Assets oder
  Anlagenreferenzen vorhanden sind.

## [0.1.17.1] - 2026-08-13

### Hinzugefügt

- Die Zubehör-Artikelsuche erfasst beschriftete Gleis-Fachangaben wie Gleissystem, Abmessungen,
  Richtung, Bettung, Anschlüsse und Digitaltauglichkeit als einzeln auswählbare, typisierte
  Vorschläge.
- Die Auswahl einer Spurweite trägt den konfigurierten Maßstab automatisch ein, bis das
  Maßstabsfeld manuell bearbeitet wird.
- Neue oder bisher unverschlagwortete Artikel erhalten synchronisierte Schlagwortvorschläge aus
  Bezeichnung, Hersteller, Artikelart und Unterart, bis das Schlagwortfeld manuell bearbeitet wird.

### Behoben

- Der Zubehör-Artikelsuchdialog wird jetzt über dem Editor angezeigt, statt hinter dessen
  Modalebene verborgen zu bleiben.
- Spurweiten-Mehrfachauswahlen reagieren auf eingegebene Optionsbezeichnungen und begrenzen Escape
  auf die geöffnete Auswahlliste, statt den gesamten Artikeleditor zu schließen.
- Fehlerhafte oder unpassende Gleis-Fachangaben externer Seiten lassen sich nicht auswählen oder
  importieren.

## [0.1.17] - 2026-08-13

### Hinzugefügt

- Artikeldaten- und Barcodesuche sind jetzt direkt beim Anlegen und Bearbeiten von Zubehör
  verfügbar, mit Quellenvorschau und ausdrücklicher felweiser Auswahl vor der Übernahme.
- Ausgewählte Produktbilder aus Suchtreffern lassen sich nach dem Speichern als private
  Zubehördokumente importieren.
- Die GitHub-Sponsoring-Links enthalten jetzt Buy Me a Coffee und PayPal.

### Geändert

- Der bisherige Bereich `Artikelübersicht` heißt jetzt `Zubehör`; die bestehende Route
  `/accessories` bleibt unverändert.
- Gemeinsame Artikelsuch- und Barcodedialoge verwenden in Fahrzeug- und Zubehörabläufen jetzt
  anwendungseigene Modal-, Tastatur-, Fokusfallen- und Fokuswiederherstellungslogik.
- `modernc.org/sqlite` wurde auf 1.56.0, `lucide-react` auf 1.29.0 und Vite auf 8.2.1 aktualisiert.

### Behoben

- Unbekannte oder inaktive Hersteller- und Spurweitenvorschläge lassen sich nicht mehr auswählen,
  wenn der entsprechende Stammdatenwert nicht verfügbar ist.
- Wiederholte Bildimporte sind idempotent, erhalten vorhandene Hauptbilder und liefern bereits
  gespeicherte Dokumente ohne erneuten Download zurück.
- Escape und Tab bleiben im aktiven untergeordneten Suchdialog, statt den dahinterliegenden
  Zubehördialog zu erreichen.

### Sicherheit

- Externe Zubehörbilder sind auf öffentliche HTTP(S)-Ziele beschränkt und werden vor der
  Speicherung anhand von URL, DNS, Weiterleitungen, MIME-Typ und Anhangsgröße geprüft.

## [0.1.16] - 2026-08-09

### Hinzugefügt

- Vollständiger Artikelkatalog und Artikelbestand mit generierten Inventarnummern, Mengen- oder
  Einzelverfolgung, kontrollierten Zusatzfeldern, Käufen und Bestandseinheiten.
- Lagerortbestände, transaktionale Bestandsbewegungen, Reservierungen, Einbauten, Zustandshistorie,
  Ausbauten, Dokumente und zusammengeführte Nutzungshistorie.
- Sortierbare Artikelübersicht mit Auswahlspalte an erster Stelle, Produktbildern und betrieblichen
  Bestandszusammenfassungen.
- Fundamente für Anlagen, Module, Aufbauten, Planvarianten und Planrevisionen mit Schutz vor
  Versionskonflikten.
- Backup-Format Version 3 für die erweiterten Artikeldaten bei erhaltener Importkompatibilität mit
  den Backup-Versionen 1 und 2.

### Geändert

- Artikelformulare verwenden konfigurierte Stammdaten-Dropdowns für Hersteller, Spurweiten,
  Artikelarten, Unterarten, Bestandseinheiten und kontrollierte Zusatzfelder.
- Kennzahlen der Artikelübersicht zeigen Summen deutlich und Einzelwerte zurückhaltender.
- Artikelbearbeitung, Bestandsbuchung, Reservierung, Einbau und gleisspezifische Formulare verwenden
  kompakte, ausgerichtete Mehrspaltenlayouts.
- Artikelstammdaten sind unter `Einstellungen > Daten` in getrennten Gruppen für allgemeine Daten
  und Artikeldaten zusammengeführt.
- Der Eintrag der Hauptnavigation heißt `Anlage` und bleibt sichtbar, aber vorübergehend deaktiviert,
  solange der Arbeitsbereich weiter verfeinert wird. Der Direktzugriff auf `/layouts` und die
  Anlagen-API bleiben verfügbar.

### Behoben

- Transaktionale Bestands- und Zuordnungsregeln bleiben bei Wiederholungen, Umbuchungen,
  Reservierungen, Einbauten, Ausbauten und Wiederherstellungen erhalten.
- Inaktive kontrollierte Zusatzfelder und historische Werte bleiben bei Bearbeitung und Backups
  erhalten.
- Artikeleingaben, Dokumentprüfung, Suchabfragen, ältere Aktualisierungen und die
  Fokuswiederherstellung nach Bestätigungsdialogen wurden gehärtet.
- Die Kompatibilität mit Backup-Version 1 und 2 bleibt erhalten, ohne die Vollständigkeitsprüfung von
  Version 3 abzuschwächen.

### Sicherheit

- API-Validierung und geschützte Stammdatenregeln beim Import wurden verschärft.
- Die Vorprüfung der Backup-Wiederherstellung bleibt konservativ, Authentifizierungsdaten bleiben
  aus Exporten ausgeschlossen.

[0.1.22]: https://github.com/ichwars/RailKeeper/compare/v0.1.21...v0.1.22
[0.1.20.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.20.1...v0.1.20.2
[0.1.20.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.20...v0.1.20.1
[0.1.20]: https://github.com/ichwars/RailKeeper/compare/v0.1.19.2...v0.1.20
[0.1.19.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.19.1...v0.1.19.2
[0.1.19.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.19...v0.1.19.1
[0.1.19]: https://github.com/ichwars/RailKeeper/compare/v0.1.18...v0.1.19
[0.1.18]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.6...v0.1.18
[0.1.17.6]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.5...v0.1.17.6
[0.1.17.5]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.4...v0.1.17.5
[0.1.17.4]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.3...v0.1.17.4
[0.1.17.3]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.2...v0.1.17.3
[0.1.17.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.1...v0.1.17.2
[0.1.17.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.17...v0.1.17.1
[0.1.17]: https://github.com/ichwars/RailKeeper/compare/v0.1.16...v0.1.17
[0.1.16]: https://github.com/ichwars/RailKeeper/compare/v0.1.15...v0.1.16

[0.3.1-beta.1]: https://github.com/ichwars/RailKeeper/compare/v0.3.0...v0.3.1-beta.1

[0.3.2]: https://github.com/ichwars/RailKeeper/compare/v0.3.0...v0.3.2
[#416]: https://github.com/ichwars/RailKeeper/pull/416
[#421]: https://github.com/ichwars/RailKeeper/pull/421
[#422]: https://github.com/ichwars/RailKeeper/pull/422
[#423]: https://github.com/ichwars/RailKeeper/pull/423
[#428]: https://github.com/ichwars/RailKeeper/pull/428
[#429]: https://github.com/ichwars/RailKeeper/pull/429
[#430]: https://github.com/ichwars/RailKeeper/pull/430
[#432]: https://github.com/ichwars/RailKeeper/pull/432
[#433]: https://github.com/ichwars/RailKeeper/pull/433
[#434]: https://github.com/ichwars/RailKeeper/pull/434
[#435]: https://github.com/ichwars/RailKeeper/pull/435
[#438]: https://github.com/ichwars/RailKeeper/pull/438
[#441]: https://github.com/ichwars/RailKeeper/pull/441
[#458]: https://github.com/ichwars/RailKeeper/pull/458
[#459]: https://github.com/ichwars/RailKeeper/pull/459
[#461]: https://github.com/ichwars/RailKeeper/pull/461
[#466]: https://github.com/ichwars/RailKeeper/pull/466
[#467]: https://github.com/ichwars/RailKeeper/pull/467

[0.3.5]: https://github.com/ichwars/RailKeeper/compare/v0.3.3...v0.3.5
[0.3.3]: https://github.com/ichwars/RailKeeper/compare/v0.3.2...v0.3.3
[#469]: https://github.com/ichwars/RailKeeper/pull/469
[#470]: https://github.com/ichwars/RailKeeper/pull/470
[#471]: https://github.com/ichwars/RailKeeper/pull/471
[#472]: https://github.com/ichwars/RailKeeper/pull/472
[#473]: https://github.com/ichwars/RailKeeper/pull/473
[#474]: https://github.com/ichwars/RailKeeper/pull/474
[#475]: https://github.com/ichwars/RailKeeper/pull/475
[#476]: https://github.com/ichwars/RailKeeper/pull/476
[#477]: https://github.com/ichwars/RailKeeper/pull/477
[#478]: https://github.com/ichwars/RailKeeper/pull/478
[#479]: https://github.com/ichwars/RailKeeper/pull/479
[#480]: https://github.com/ichwars/RailKeeper/pull/480
[#481]: https://github.com/ichwars/RailKeeper/pull/481
[#482]: https://github.com/ichwars/RailKeeper/pull/482
[#483]: https://github.com/ichwars/RailKeeper/pull/483
[#484]: https://github.com/ichwars/RailKeeper/pull/484
[#485]: https://github.com/ichwars/RailKeeper/pull/485
[#486]: https://github.com/ichwars/RailKeeper/pull/486
[#487]: https://github.com/ichwars/RailKeeper/pull/487
[#488]: https://github.com/ichwars/RailKeeper/pull/488
[#489]: https://github.com/ichwars/RailKeeper/pull/489
[#490]: https://github.com/ichwars/RailKeeper/pull/490
[#491]: https://github.com/ichwars/RailKeeper/pull/491
[#492]: https://github.com/ichwars/RailKeeper/pull/492
[#493]: https://github.com/ichwars/RailKeeper/pull/493
[#494]: https://github.com/ichwars/RailKeeper/pull/494
[#495]: https://github.com/ichwars/RailKeeper/pull/495
[#496]: https://github.com/ichwars/RailKeeper/pull/496
[#497]: https://github.com/ichwars/RailKeeper/pull/497
[#498]: https://github.com/ichwars/RailKeeper/pull/498
[#499]: https://github.com/ichwars/RailKeeper/pull/499
[#500]: https://github.com/ichwars/RailKeeper/pull/500
[#503]: https://github.com/ichwars/RailKeeper/issues/503
[#504]: https://github.com/ichwars/RailKeeper/pull/504
[#505]: https://github.com/ichwars/RailKeeper/pull/505
[#506]: https://github.com/ichwars/RailKeeper/pull/506
[#507]: https://github.com/ichwars/RailKeeper/pull/507
[#508]: https://github.com/ichwars/RailKeeper/pull/508
