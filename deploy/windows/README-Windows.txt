RailKeeper Windows Standalone (ohne Installation)
=================================================

RailKeeper selbst wird nicht installiert. Das Programmfenster verwendet
die Microsoft Edge WebView2 Evergreen Runtime, die auf vielen Windows-PCs
bereits vorhanden ist. Die Runtime wird nicht mit dem ZIP ausgeliefert.

RailKeeper itself does not require installation. The desktop window uses
the Microsoft Edge WebView2 Evergreen Runtime, which is already present
on many Windows PCs. The ZIP does not include the runtime.

Lizenz und Quellcode / License and source code
--------------------------------------------

LICENSE.md enthaelt die AGPL-3.0-Lizenz von RailKeeper. In
THIRD_PARTY_NOTICES.md und THIRD_PARTY_LICENSES.txt stehen die Hinweise
und Lizenztexte zu Drittanbietern. Die Schriftlizenz liegt unter
web/fonts/LICENSE-Selawik.txt. Der Quellcode steht beim zugehoerigen
Versionstag unter https://github.com/ichwars/RailKeeper/releases bereit.

LICENSE.md contains RailKeeper's AGPL-3.0 license. See THIRD_PARTY_NOTICES.md
and THIRD_PARTY_LICENSES.txt for third-party notices and license texts, and
web/fonts/LICENSE-Selawik.txt for the font license. Source code is available
under the corresponding version tag at https://github.com/ichwars/RailKeeper/releases.

WebView2, Diagnosedaten und SmartScreen / WebView2, diagnostics and SmartScreen
-----------------------------------------------------------------------------

"Start RailKeeper.exe" verwendet die vorhandene Microsoft Edge WebView2
Evergreen Runtime. Microsoft erhebt erforderliche Diagnosedaten auch dann,
wenn optionale Diagnosedaten in Windows ausgeschaltet sind. Unter Windows 11
steuern Sie optionale Diagnosedaten unter Einstellungen > Datenschutz
und Sicherheit > Diagnose und Feedback. Bei einem Absturz der Runtime
koennen Absturzdaten an Microsoft gesendet werden.

Microsoft Defender SmartScreen ist in WebView2 standardmaessig aktiv und
sendet Informationen zur Reputationspruefung von Webinhalten an Microsoft.
Die Browseroption aendert keine Windows-Diagnose- oder SmartScreen-Einstellungen.

"Start RailKeeper.exe" uses the installed Microsoft Edge WebView2 Evergreen
Runtime. Microsoft collects required diagnostic data even when optional
diagnostic data is off in Windows. On Windows 11, control optional diagnostics
under Settings > Privacy & security > Diagnostics & feedback. If the runtime
crashes, it may send crash data to Microsoft.

Microsoft Defender SmartScreen is enabled by default in WebView2 and sends
information to Microsoft to check the reputation of web content.
The browser option leaves Windows diagnostic and SmartScreen settings as configured.

WebView2 data and privacy
https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/data-privacy

Microsoft-Datenschutzerklaerung
https://www.microsoft.com/de-de/privacy/privacystatement
Microsoft Privacy Statement
https://www.microsoft.com/en-us/privacy/privacystatement

Empfohlene Nutzung
------------------

Entpacken Sie das ZIP-Archiv vollstaendig auf Ihren Rechner, zum Beispiel:

C:\Users\<IhrName>\Documents\RailKeeper

Oeffnen Sie anschliessend "Start RailKeeper.exe" im Explorer. Nur diese
Datei oeffnet das eigene RailKeeper-Fenster. "RailKeeper.exe" ist der
Server. Schliessen Sie das RailKeeper-Fenster mit X oder Alt+F4. Die
Konsole startet minimiert und schliesst sich, sobald RailKeeper beendet ist.

Beim ersten Start zeigt der Starter die vollstaendigen Datenschutzhinweise,
bevor der Server oder WebView2 startet. Die Windows-Anzeigesprache legt die
Vorauswahl fest. Der Text ist offline scrollbar und laesst sich zwischen
Deutsch und Englisch umschalten. Dieselben Texte stehen in
PRIVACY-Windows.de.txt und PRIVACY-Windows.en.txt. Die Rueckfrage bei
ungespeicherten Eingaben folgt ebenfalls der Windows-Anzeigesprache.

Waehlen Sie "Im RailKeeper-Fenster starten", "Im Standardbrowser starten"
oder "Abbrechen". X und Esc brechen ebenfalls ab. Die Browseroption
oeffnet die lokale Adresse im vorhandenen Standardbrowser und verwendet
denselben Datenordner. Nur die Wahl des RailKeeper-Fensters mit verfuegbarer
WebView2-Runtime merkt sich die angezeigte Textfassung lokal fuer dieses
Windows-Konto. Nach einer Aenderung des Texts erscheint der Hinweis erneut.

Fehlt WebView2, bietet der Starter den vorhandenen Standardbrowser und
einen Link zum Download der Runtime bei Microsoft an.
Sie koennen auch start-railkeeper.bat im Terminal verwenden, um RailKeeper
direkt im Standardbrowser zu oeffnen. Bei diesem Weg lesen Sie die Hinweise
in den mitgelieferten Textdateien. Strg+C in der jeweiligen Konsole
beendet die im Browser gestartete Instanz.

Open "Start RailKeeper.exe" in File Explorer. Only this file opens the
dedicated RailKeeper window. "RailKeeper.exe" runs the server. Close the
window with X or Alt+F4. The console starts minimized and closes when
RailKeeper exits.

On first launch, the starter shows the full privacy notice before starting
the server or loading WebView2. Your Windows display language sets the
initial language. You can scroll through the offline text and switch
between German and English. The same text is also available in
PRIVACY-Windows.de.txt and PRIVACY-Windows.en.txt. The unsaved changes
confirmation also follows your Windows display language.

Choose "Start in the RailKeeper window", "Start in the default browser",
or "Cancel". X and Esc also cancel startup. The browser option opens the
local address in your existing default browser and uses the same data
folder. Only choosing the RailKeeper window with WebView2 available
remembers the displayed version locally for this Windows account. The
notice appears again if the text changes.

If WebView2 is missing, the starter offers your existing default browser
and a link to download the runtime from Microsoft.
You can also run start-railkeeper.bat in a terminal to open RailKeeper
directly in your default browser. Read the included text files for the
privacy notice on this path. Press Ctrl+C in the corresponding console
to stop an instance started in the browser.

Ersten Admin anlegen / Create the first administrator
-----------------------------------------------------

Wenn RailKeeper nur auf diesem PC direkt erreichbar ist, legen Sie
den ersten Admin ohne Einrichtungscode an. Das geht im RailKeeper-
Fenster und im Standardbrowser. Bei Netzwerk- oder Proxyzugriff steht
der Einmalcode in setup-code.txt im Datenordner des Servers. Wenn Sie
eine lokal gebundene Instanz ueber eine lokale Weiterleitung freigeben,
setzen Sie vorher RAILKEEPER_SETUP_REQUIRE_CODE=true.

When RailKeeper can only be accessed directly on this PC, create the first
administrator without a setup code. This works in the RailKeeper window
and your default browser. For network or proxy access, read the one-use code
from setup-code.txt in the server data folder. Before exposing a loopback-
bound instance through a local forwarding service, set
RAILKEEPER_SETUP_REQUIRE_CODE=true.

Sicherer Datenordner
--------------------

Ihre Daten liegen standardmaessig nicht im austauschbaren Programmordner,
sondern hier:

%LOCALAPPDATA%\RailKeeper\data

Das Profil fuer das Programmfenster liegt separat unter
%LOCALAPPDATA%\RailKeeper\WebView2. Es gehoert nicht zum Daten-Backup.
The desktop window profile is stored separately under
%LOCALAPPDATA%\RailKeeper\WebView2. It is not part of the data backup.

Das ZIP enthaelt absichtlich keinen Datenordner. Ein neuer Programmordner
verwendet deshalb beim naechsten Start wieder dieselben vorhandenen Daten.

Beim ersten Start nach einer aelteren Standalone- oder Portable-Version wird
ein vorhandener Ordner "data" neben RailKeeper.exe in den sicheren Ordner
uebernommen. Der bisherige Ordner bleibt dabei unveraendert erhalten. Wenn an
beiden Stellen unterschiedliche Datenbanken vorhanden sind, stoppt RailKeeper
und zeigt eine Sicherheitsseite. Keine Datenbank wird automatisch ausgewaehlt,
ueberschrieben oder zusammengefuehrt.

Expliziter Datenordner
----------------------

Fortgeschrittene Benutzer koennen RAILKEEPER_DATA_DIR vor dem Start auf einen
anderen absoluten Ordner setzen. Dieser Modus deaktiviert die automatische
Uebernahme. Liegt der Ordner innerhalb des Programmverzeichnisses oder auf
einem USB-Stick, gehen Daten beim Loeschen, Ueberschreiben oder Abziehen dieses
Speichers verloren. Regelmaessige externe Backups bleiben erforderlich.

Wichtig
-------

- Pruefen Sie den aktiven Datenordner unter Einstellungen > Allgemein.
- Erstellen Sie vor Updates ein RailKeeper-Backup und nach Moeglichkeit eine
  zusaetzliche Kopie von %LOCALAPPDATA%\RailKeeper\data.
- Wenn Port 8080 belegt ist, waehlt RailKeeper automatisch einen der naechsten
  freien lokalen Ports. Die Konsole zeigt die verwendete Adresse an.
- Windows Standalone bindet standardmaessig nur lokal an 127.0.0.1.

Update
------

1. Unter Einstellungen > Allgemein > Updates nach einer neuen Version suchen.
2. Die Schaltflaeche "Version X herunterladen" laedt nur das passende ZIP
   von GitHub herunter. RailKeeper installiert, entpackt oder ersetzt nichts.
3. Ein RailKeeper-Backup erstellen und RailKeeper beenden.
4. Das heruntergeladene ZIP in einen neuen Programmordner entpacken.
5. "Start RailKeeper.exe" im neuen Ordner oeffnen.
6. Unter Einstellungen den angezeigten Datenordner und den Bestand pruefen.

Kopieren Sie keine Datenbank in den neuen Programmordner. RailKeeper verwendet
den persistenten Datenordner automatisch weiter. Fehlt eine vertrauenswuerdige,
passende ZIP-Datei, verwenden Sie stattdessen die verlinkte GitHub-Release-Seite.

RailKeeper entfernen / Remove RailKeeper
----------------------------------------

1. Pruefen Sie unter Einstellungen > Allgemein den aktiven Datenordner.
   Wenn Sie Ihre Daten behalten moechten, speichern Sie ein Backup ausserhalb
   des Programmordners.
2. Beenden Sie RailKeeper ueber X im Programmfenster oder beim Browserstart
   mit Strg+C in der Konsole. Loeschen Sie den entpackten
   Programmordner. Liegt ein Datenordner darin, verschieben oder sichern Sie
   ihn vorher.
3. Der separate Datenordner liegt unter %LOCALAPPDATA%\RailKeeper\data
   oder am von Ihnen gewaehlten Ort. Loeschen Sie ihn nur, wenn Sie die
   lokalen Daten entfernen moechten. Loeschen Sie den Ordner
   %LOCALAPPDATA%\RailKeeper\WebView2 nur, wenn Sie alle RailKeeper-
   Fensterprofile dieses Windows-Kontos entfernen moechten. Um den lokalen
   Hinweisstatus zu entfernen, loeschen Sie die Datei
   %LOCALAPPDATA%\RailKeeper\webview2-privacy-notice. Die gemeinsam genutzte
   Microsoft WebView2 Runtime kann installiert bleiben.

1. Check the active data folder under Settings > General. If you want to keep
   your data, save a backup outside the application folder.
2. Close RailKeeper with X in the desktop window or press Ctrl+C in the
   console if you started it in the browser. Delete the extracted
   application folder. If it contains a data folder, move or back up that
   data first.
3. The separate data folder is at %LOCALAPPDATA%\RailKeeper\data or at
   your chosen location. Delete it only if you want to remove the local
   data. Delete %LOCALAPPDATA%\RailKeeper\WebView2 only if you want to remove
   all RailKeeper desktop window profiles for this Windows account. To
   clear the local notice record, delete
   %LOCALAPPDATA%\RailKeeper\webview2-privacy-notice. The shared Microsoft
   WebView2 Runtime can stay installed.
