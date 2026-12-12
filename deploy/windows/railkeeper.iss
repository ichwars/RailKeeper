#define RKAppId "{{EAD5E5D4-2EDE-44C7-BCDF-FC5CBE7A886B}"
#define RKStateKey "Software\RailKeeper\Installer"
#define RKAppMutex "RailKeeper.Windows.Application"
#define RKSetupMutex "RailKeeper.Windows.Setup"

[Setup]
AppId={#RKAppId}
AppName=RailKeeper
AppVersion={#RKVersion}
AppPublisher=RailKeeper
AppPublisherURL=https://github.com/ichwars/RailKeeper
AppSupportURL=https://github.com/ichwars/RailKeeper
AppUpdatesURL=https://github.com/ichwars/RailKeeper/releases
DefaultDirName={localappdata}\Programs\RailKeeper
DefaultGroupName=RailKeeper
UsePreviousAppDir=no
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableWelcomePage=no
PrivilegesRequired=lowest
SetupArchitecture=x64
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
MinVersion=10.0
AppMutex={#RKAppMutex}
SetupMutex={#RKSetupMutex}
CloseApplications=no
RestartApplications=no
SetupIconFile={#RKBrandDir}\railkeeper.ico
WizardImageFile={#RKBrandDir}\railkeeper-wizard.png
WizardSmallImageFile={#RKBrandDir}\railkeeper-symbol.png
WizardStyle=modern
UninstallDisplayName=RailKeeper
UninstallDisplayIcon={code:SlotDir}\Start RailKeeper.exe
VersionInfoVersion={#RKNumericVersion}
VersionInfoProductName=RailKeeper
VersionInfoProductVersion={#RKNumericVersion}
VersionInfoProductTextVersion={#RKVersion}
VersionInfoDescription=RailKeeper Setup
OutputBaseFilename=RailKeeper-windows-x64-setup-v{#RKVersion}
Compression=lzma2
SolidCompression=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "german"; MessagesFile: "compiler:Languages\German.isl"

[Files]
Source: "{#RKPayload}\RailKeeper.exe"; Flags: dontcopy
Source: "{#RKPayload}\PRIVACY-Windows.de.txt"; Flags: dontcopy
Source: "{#RKPayload}\PRIVACY-Windows.en.txt"; Flags: dontcopy
Source: "{#RKPayload}\*"; DestDir: "{code:SlotDir}"; Excludes: "start-railkeeper.bat,README-Windows.txt"; Flags: ignoreversion recursesubdirs createallsubdirs

[Dirs]
Name: "{app}\versions"

[Icons]
Name: "{userprograms}\RailKeeper"; Filename: "{code:SlotDir}\Start RailKeeper.exe"; WorkingDir: "{code:SlotDir}"

[Registry]
Root: HKCU64; Subkey: "{#RKStateKey}"; ValueType: string; ValueName: "Active"; ValueData: "{code:ActiveRegistration}"; Flags: uninsdeletevalue uninsdeletekeyifempty

[CustomMessages]
english.ModeTitle=How should RailKeeper open?
german.ModeTitle=Wie soll RailKeeper starten?
english.ModeText=Choose the startup mode.
german.ModeText=Wähle die Startart.
english.ModeHelp=Both options use the same local RailKeeper data.
german.ModeHelp=Beide Startarten verwenden denselben lokalen RailKeeper-Bestand.
english.Browser=Default browser
german.Browser=Standardbrowser
english.WebView=RailKeeper window with Microsoft WebView2
german.WebView=RailKeeper-Fenster mit Microsoft WebView2
english.PrivacyTitle=WebView2 privacy information
german.PrivacyTitle=Datenschutzhinweise zu WebView2
english.PrivacyDescription=Read before continuing with the RailKeeper window.
german.PrivacyDescription=Lies die Hinweise, bevor du mit dem RailKeeper-Fenster fortfährst.
english.PrivacyHelp=By selecting Next, you confirm that you have read this information.
german.PrivacyHelp=Mit Weiter bestätigst du, dass du diese Hinweise gelesen hast.
english.LegacyTitle=RailKeeper data folders
german.LegacyTitle=RailKeeper-Datenordner
english.LegacyDescription=Check the destination and select a ZIP data folder if you want to import it.
german.LegacyDescription=Prüfe das Ziel und wähle bei Bedarf einen ZIP-Datenordner für die Übernahme.
english.LegacyHelp=Close existing RailKeeper windows and server consoles. Leave the ZIP field empty to use the destination as shown.
german.LegacyHelp=Beende vorhandene RailKeeper-Fenster und Serverkonsolen. Lass das ZIP-Feld frei, um das angezeigte Ziel zu verwenden.
english.LegacyPath=Old data folder (optional)
german.LegacyPath=ZIP-Datenordner für die Übernahme (optional)
english.DestinationExisting=Destination (existing RailKeeper data)
german.DestinationExisting=Zieldatenordner (RailKeeper-Bestand gefunden)
english.DestinationEmpty=Destination (no RailKeeper database found)
german.DestinationEmpty=Zieldatenordner (keine RailKeeper-Datenbank gefunden)
english.DestinationUnknown=Destination could not be checked
german.DestinationUnknown=Zieldatenordner konnte nicht geprüft werden
english.LegacySuggestion=Select a detected ZIP data folder...
german.LegacySuggestion=Erkannten ZIP-Datenordner auswählen...
english.BrowseLegacy=Browse...
german.BrowseLegacy=Durchsuchen...
english.ReadError=Setup could not read the WebView2 privacy information.
german.ReadError=Setup konnte den WebView2-Datenschutzhinweis nicht lesen.
english.PathError=Install RailKeeper in the default folder shown by Setup.
german.PathError=Installiere RailKeeper im vorgesehenen Standardordner.
english.InvalidLegacyPath=Choose a valid Windows folder without quotation marks.
german.InvalidLegacyPath=Wähle einen gültigen Windows-Ordner ohne Anführungszeichen.
english.CloseRailKeeper=Close RailKeeper normally. In browser mode, press Ctrl+C in the RailKeeper server console. Then try again.
german.CloseRailKeeper=Beende RailKeeper regulär. Drücke im Browsermodus Strg+C in der RailKeeper-Serverkonsole. Versuche es danach erneut.
english.AnotherSetup=Another RailKeeper Setup or uninstaller is already running.
german.AnotherSetup=Ein anderes RailKeeper-Setup oder eine Deinstallation läuft bereits.
english.CheckError=RailKeeper Setup could not complete its checks.
german.CheckError=RailKeeper-Setup konnte die Prüfungen nicht abschließen.
english.DataError=RailKeeper could not prepare the data. Review the paths and select the intended data folder before trying again.
german.DataError=RailKeeper konnte die Daten nicht vorbereiten. Prüfe die Pfade und wähle vor einem erneuten Versuch den gewünschten Datenordner.
english.WebViewConsent=Use interactive Setup to read the WebView2 privacy notice, or choose the browser.
german.WebViewConsent=Verwende das interaktive Setup für den WebView2-Datenschutzhinweis oder wähle den Browser.
english.WebViewNeeded=WebView2 is unavailable. Use interactive Setup to install it, or choose the browser.
german.WebViewNeeded=WebView2 fehlt. Verwende das interaktive Setup zur Installation oder wähle den Browser.
english.OfferRuntime=WebView2 is missing. Yes downloads and installs the runtime from Microsoft. No continues in the default browser. Cancel stops Setup.
german.OfferRuntime=WebView2 fehlt. Ja lädt und installiert die Runtime von Microsoft. Nein setzt im Standardbrowser fort. Abbrechen beendet Setup.
english.DownloadTitle=Installing Microsoft WebView2
german.DownloadTitle=Microsoft WebView2 installieren
english.DownloadHelp=Setup will verify the downloaded bootstrapper before running it.
german.DownloadHelp=Setup prüft den heruntergeladenen Bootstrapper vor dem Start.
english.DownloadFailed=WebView2 could not be installed. Retry the download or select the browser on the next prompt.
german.DownloadFailed=WebView2 konnte nicht installiert werden. Wiederhole den Download oder wähle beim nächsten Dialog den Browser.
english.Cancelled=Setup was stopped.
german.Cancelled=Setup wurde abgebrochen.
english.RecoveryCopy=Recovery copy of your previous data:
german.RecoveryCopy=Sicherung deines bisherigen Bestands:
english.RemoveData=Also delete this RailKeeper data folder? It contains your collection, local sign-in, media and any backups stored there. A ZIP installation may also use it. Save any backup you need outside that folder before selecting Yes.
german.RemoveData=Diesen RailKeeper-Datenordner ebenfalls löschen? Er enthält deinen Bestand, die lokale Anmeldung, Medien und dort gespeicherte Sicherungen. Ein ZIP kann ihn ebenfalls verwenden. Sichere benötigte Daten außerhalb dieses Ordners, bevor du Ja wählst.
english.RemoveLegacyWebView=Also remove the RailKeeper WebView2 profiles and privacy acknowledgement from earlier ZIP versions? The shared Microsoft WebView2 Runtime stays installed.
german.RemoveLegacyWebView=Auch die RailKeeper-WebView2-Profile und die Bestätigung des Datenschutzhinweises früherer ZIP-Versionen entfernen? Die gemeinsam genutzte Microsoft-WebView2-Runtime bleibt installiert.
english.RemoveRecovery=Also delete the recovery copies created by RailKeeper Setup? You will lose the ability to restore those earlier states.
german.RemoveRecovery=Auch die vom RailKeeper-Setup angelegten Wiederherstellungskopien löschen? Diese früheren Datenstände lassen sich danach aus den Kopien nicht mehr zurückholen.
english.UninstallError=RailKeeper could not complete the cleanup. Retry from Installed apps after checking the reported path.
german.UninstallError=RailKeeper konnte die Bereinigung nicht abschließen. Prüfe den genannten Pfad und versuche es erneut über Installierte Apps.
english.RepairFirst=RailKeeper program files are missing. Run Setup for this version to repair the installation before uninstalling.
german.RepairFirst=RailKeeper-Programmdateien fehlen. Starte Setup für diese Version, um die Installation vor dem Deinstallieren zu reparieren.
english.DataKept=The following data or folders were retained:
german.DataKept=Diese Daten oder Ordner wurden behalten:

[Code]
const
  StateKey = '{#RKStateKey}';
  ApplicationMutex = '{#RKAppMutex}';
  InstallerMutex = '{#RKSetupMutex}';
  Bootstrapper = 'MicrosoftEdgeWebview2Setup.exe';
  BootstrapperURL = 'https://go.microsoft.com/fwlink/p/?LinkId=2124703';

var
  ModePage: TInputOptionWizardPage;
  NoticePage: TOutputMsgMemoWizardPage;
  LegacyPage: TInputQueryWizardPage;
  LegacySuggestions: TNewComboBox;
  DownloadPage: TDownloadWizardPage;
  NewSlot, PreviousVersion, PreviousNotice, NoticeHash, Recovery: String;
  NoticeAccepted: Boolean;
  RetainedPaths: String;
  UninstallMutex: THandle;

function CreateInstallerMutex(Security: NativeUInt; InitialOwner: LongBool; Name: String): THandle;
  external 'CreateMutexW@kernel32.dll stdcall';
function CloseInstallerMutex(Handle: THandle): LongBool;
  external 'CloseHandle@kernel32.dll stdcall';

function DefaultProgramDir: String;
begin
  Result := ExpandConstant('{localappdata}\Programs\RailKeeper');
end;

function SlotDir(Param: String): String;
begin
  Result := AddBackslash(DefaultProgramDir) + 'versions\' + NewSlot;
end;

function LaunchMode(Param: String): String;
begin
  Result := 'browser';
  if ModePage.SelectedValueIndex = 1 then
    Result := 'webview2';
end;

function AcknowledgedNotice(Param: String): String;
begin
  Result := PreviousNotice;
  if NoticeAccepted then
    Result := NoticeHash;
end;

function ActiveRegistration(Param: String): String;
begin
  Result := NewSlot + '|' + '{#RKVersion}' + '|' + LaunchMode('') + '|' + AcknowledgedNotice('');
end;

function ReadRegistration(var Fields: TArrayOfString): Boolean;
var
  Active: String;
begin
  Result := RegQueryStringValue(HKCU64, StateKey, 'Active', Active);
  if Result then
  begin
    Fields := StringSplit(Active, ['|'], stAll);
    if GetArrayLength(Fields) <> 4 then
      RaiseException(CustomMessage('RepairFirst'));
  end;
end;

function WithDetails(MessageText, Detail: String): String;
begin
  Result := MessageText;
  if Detail <> '' then
    Result := Result + #13#10#13#10 + Detail;
end;

function QuotePath(Value: String): String;
begin
  if Length(Value) > 0 then
    if Value[Length(Value)] = '\' then
      Value := Value + '.';
  Result := '"' + Value + '"';
end;

function CallMaintenance(Exe, Arguments: String; var Detail: String): Boolean;
var
  Report: String;
  Bytes: AnsiString;
  Code: Integer;
begin
  Report := ExpandConstant('{tmp}\railkeeper-maintenance-result.txt');
  DeleteFile(Report);
  Detail := '';
  Result := Exec(Exe, 'windows-install ' + QuotePath(Report) + ' ' + Arguments,
    ExtractFileDir(Exe), SW_HIDE, ewWaitUntilTerminated, Code);
  if not Result then
  begin
    Detail := SysErrorMessage(Code);
    Exit;
  end;
  if LoadStringFromFile(Report, Bytes) then
    Detail := Utf8Decode(Bytes);
  Result := Code = 0;
end;

function SetupMaintenance(Arguments: String; var Detail: String): Boolean;
begin
  Result := CallMaintenance(ExpandConstant('{tmp}\RailKeeper.exe'), Arguments, Detail);
end;

function FreshSlot: String;
var
  Prefix: String;
  Ordinal: Integer;
begin
  Prefix := '{#RKVersion}-' + GetDateTimeString('yyyymmddhhnnss', '-', ':');
  Ordinal := 0;
  repeat
    Ordinal := Ordinal + 1;
    Result := Prefix + '-' + IntToStr(Ordinal);
  until not FileOrDirExists(AddBackslash(DefaultProgramDir) + 'versions\' + Result);
end;

procedure ChooseLegacyFolder(Sender: TObject);
var
  Directory: String;
begin
  Directory := LegacyPage.Values[1];
  if BrowseForFolder(CustomMessage('LegacyDescription'), Directory, False) then
    LegacyPage.Values[1] := Directory;
end;

procedure SelectLegacySuggestion(Sender: TObject);
begin
  if LegacySuggestions.ItemIndex > 0 then
    LegacyPage.Values[1] := LegacySuggestions.Items[LegacySuggestions.ItemIndex];
end;

procedure InitializeDataPage;
var
  BrowseButton: TNewButton;
  Paths: TArrayOfString;
  Info, SetupDirectory: String;
  I, FullWidth: Integer;
begin
  LegacyPage := CreateInputQueryPage(NoticePage.ID, CustomMessage('LegacyTitle'),
    CustomMessage('LegacyDescription'), CustomMessage('LegacyHelp'));
  LegacyPage.Add(CustomMessage('DestinationUnknown'), False);
  LegacyPage.Edits[0].ReadOnly := True;
  if PreviousVersion <> '' then
    Exit;

  if Trim(GetEnv('RAILKEEPER_DATA_DIR')) = '' then
  begin
    LegacyPage.Add(CustomMessage('LegacyPath'), False);
    LegacyPage.Values[1] := ExpandConstant('{param:LEGACYDATA|}');
    BrowseButton := TNewButton.Create(LegacyPage.Surface);
    BrowseButton.Parent := LegacyPage.Surface;
    BrowseButton.Caption := CustomMessage('BrowseLegacy');
    BrowseButton.Width := ScaleX(100);
    BrowseButton.Height := LegacyPage.Edits[1].Height;
    BrowseButton.Top := LegacyPage.Edits[1].Top;
    FullWidth := LegacyPage.Edits[1].Width;
    LegacyPage.Edits[1].Width := FullWidth - BrowseButton.Width - ScaleX(8);
    BrowseButton.Left := LegacyPage.Edits[1].Left + LegacyPage.Edits[1].Width + ScaleX(8);
    BrowseButton.OnClick := @ChooseLegacyFolder;
  end;

  if WizardSilent then
    Exit;
  SetupDirectory := ExtractFileDir(ExpandConstant('{srcexe}'));
  if not SetupMaintenance('discover-data ' + QuotePath(SetupDirectory), Info) then
  begin
    LegacyPage.Values[0] := Info;
    Exit;
  end;
  Paths := StringSplit(Info, [#10], stAll);
  if GetArrayLength(Paths) < 2 then
    Exit;
  LegacyPage.Values[0] := Paths[0];
  if Paths[1] = 'existing' then
    LegacyPage.PromptLabels[0].Caption := CustomMessage('DestinationExisting')
  else
    LegacyPage.PromptLabels[0].Caption := CustomMessage('DestinationEmpty');
  if GetArrayLength(Paths) = 2 then
    Exit;

  LegacySuggestions := TNewComboBox.Create(LegacyPage.Surface);
  LegacySuggestions.Parent := LegacyPage.Surface;
  LegacySuggestions.Style := csDropDownList;
  LegacySuggestions.Left := LegacyPage.Edits[1].Left;
  LegacySuggestions.Top := LegacyPage.Edits[1].Top + LegacyPage.Edits[1].Height + ScaleY(8);
  LegacySuggestions.Width := FullWidth;
  LegacySuggestions.Items.Add(CustomMessage('LegacySuggestion'));
  for I := 2 to GetArrayLength(Paths) - 1 do
    LegacySuggestions.Items.Add(Paths[I]);
  LegacySuggestions.ItemIndex := 0;
  LegacySuggestions.OnChange := @SelectLegacySuggestion;
end;

procedure InitializeWizard;
var
  PreviousMode, NoticeFile, RequestedMode: String;
  Previous: TArrayOfString;
  NoticeBytes: AnsiString;
begin
  ExtractTemporaryFile('RailKeeper.exe');
  ExtractTemporaryFile('PRIVACY-Windows.de.txt');
  ExtractTemporaryFile('PRIVACY-Windows.en.txt');
  NoticeHash := GetSHA256OfFile(ExpandConstant('{tmp}\PRIVACY-Windows.de.txt')) + '-' +
    GetSHA256OfFile(ExpandConstant('{tmp}\PRIVACY-Windows.en.txt'));
  if ReadRegistration(Previous) then
  begin
    PreviousVersion := Previous[1];
    PreviousMode := Previous[2];
    PreviousNotice := Previous[3];
  end;
  NewSlot := FreshSlot;

  ModePage := CreateInputOptionPage(wpWelcome, CustomMessage('ModeTitle'),
    CustomMessage('ModeText'), CustomMessage('ModeHelp'), True, False);
  ModePage.Add(CustomMessage('Browser'));
  ModePage.Add(CustomMessage('WebView'));
  ModePage.SelectedValueIndex := 0;
  RequestedMode := ExpandConstant('{param:MODE|}');
  if (RequestedMode = 'webview2') or ((RequestedMode = '') and (PreviousMode = 'webview2')) then
    ModePage.SelectedValueIndex := 1;

  NoticeFile := ExpandConstant('{tmp}\PRIVACY-Windows.en.txt');
  if ActiveLanguage = 'german' then
    NoticeFile := ExpandConstant('{tmp}\PRIVACY-Windows.de.txt');
  if not LoadStringFromFile(NoticeFile, NoticeBytes) then
    RaiseException(CustomMessage('ReadError'));
  NoticePage := CreateOutputMsgMemoPage(ModePage.ID, CustomMessage('PrivacyTitle'),
    CustomMessage('PrivacyDescription'), CustomMessage('PrivacyHelp'), '');
  NoticePage.RichEditViewer.Lines.Text := Utf8Decode(NoticeBytes);

  InitializeDataPage;

  DownloadPage := CreateDownloadPage(CustomMessage('DownloadTitle'), CustomMessage('DownloadHelp'), nil);
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := False;
  if PageID = NoticePage.ID then
    Result := (LaunchMode('') <> 'webview2') or SameText(NoticeHash, AcknowledgedNotice(''));
  if PageID = LegacyPage.ID then
    Result := PreviousVersion <> '';
end;

function NextButtonClick(PageID: Integer): Boolean;
begin
  if (PageID = NoticePage.ID) and not WizardSilent then
    NoticeAccepted := True;
  Result := True;
end;

function EnsureRuntime: String;
var
  Answer: Integer;
  Detail: String;
  Installed: Boolean;
begin
  Result := '';
  if LaunchMode('') <> 'webview2' then
    Exit;
  if not SameText(NoticeHash, AcknowledgedNotice('')) then
  begin
    Result := CustomMessage('WebViewConsent');
    Exit;
  end;
  while not SetupMaintenance('runtime-present', Detail) do
  begin
    if WizardSilent then
    begin
      Result := CustomMessage('WebViewNeeded');
      Exit;
    end;
    Answer := MsgBox(CustomMessage('OfferRuntime'), mbConfirmation, MB_YESNOCANCEL or MB_DEFBUTTON2);
    if Answer = IDNO then
    begin
      ModePage.SelectedValueIndex := 0;
      Exit;
    end;
    if Answer <> IDYES then
    begin
      Result := CustomMessage('Cancelled');
      Exit;
    end;

    Installed := False;
    try
      DownloadPage.Clear;
      DownloadPage.Add(BootstrapperURL, Bootstrapper, '');
      DownloadPage.Show;
      try
        DownloadPage.Download;
        Installed := SetupMaintenance('runtime-install ' + QuotePath(ExpandConstant('{tmp}\' + Bootstrapper)), Detail);
      finally
        DownloadPage.Hide;
      end;
    except
      Detail := GetExceptionMessage;
    end;
    if Installed then
      Exit;
    MsgBox(WithDetails(CustomMessage('DownloadFailed'), Detail), mbError, MB_OK);
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Detail, Legacy, FromVersion: String;
begin
  if not SameText(RemoveBackslashUnlessRoot(ExpandFileName(WizardDirValue)), DefaultProgramDir) then
  begin
    Result := CustomMessage('PathError');
    Exit;
  end;
  if CheckForMutexes(ApplicationMutex) then
  begin
    Result := CustomMessage('CloseRailKeeper');
    Exit;
  end;
  if not SetupMaintenance('validate-program ' + QuotePath(NewSlot), Detail) then
  begin
    Result := WithDetails(CustomMessage('CheckError'), Detail);
    Exit;
  end;
  FromVersion := PreviousVersion;
  if FromVersion = '' then
    FromVersion := 'zip'
  else if not SetupMaintenance('can-update ' + QuotePath(FromVersion), Detail) then
  begin
    Result := WithDetails(CustomMessage('CheckError'), Detail);
    Exit;
  end;

  Result := EnsureRuntime;
  if Result <> '' then
    Exit;
  Legacy := '';
  if (PreviousVersion = '') and (Trim(GetEnv('RAILKEEPER_DATA_DIR')) = '') then
    Legacy := Trim(LegacyPage.Values[1]);
  if Pos('"', Legacy) > 0 then
    Result := CustomMessage('InvalidLegacyPath')
  else if not SetupMaintenance('prepare ' + QuotePath(FromVersion) + ' ' + QuotePath(Legacy), Recovery) then
    Result := WithDetails(CustomMessage('DataError'), Recovery);
end;

procedure CurPageChanged(PageID: Integer);
begin
  if (PageID = wpFinished) and (Recovery <> '') then
    WizardForm.FinishedLabel.Caption := WithDetails(CustomMessage('RecoveryCopy'), Recovery);
end;

function ValidSlot(Value: String): Boolean;
var
  I: Integer;
begin
  Result := False;
  if (Value = '') or (Value = '.') or (Value = '..') then
    Exit;
  for I := 1 to Length(Value) do
    if Pos(Value[I], '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-') = 0 then
      Exit;
  Result := True;
end;

function InitializeUninstall: Boolean;
var
  ErrorCode: Integer;
begin
  Result := False;
  UninstallMutex := CreateInstallerMutex(0, False, InstallerMutex);
  ErrorCode := DLLGetLastError;
  if (UninstallMutex = 0) or (ErrorCode = 183) then
  begin
    SuppressibleMsgBox(CustomMessage('AnotherSetup'), mbError, MB_OK, IDOK);
    Exit;
  end;
  Result := True;
end;

procedure DeinitializeUninstall;
begin
  if UninstallMutex <> 0 then
    CloseInstallerMutex(UninstallMutex);
end;

function CleanupChoice(Exe, Operation, MessageKey, DisplayPath: String): String;
var
  DetectedPaths: String;
begin
  Result := 'keep';
  if UninstallSilent then
    Exit;
  if CallMaintenance(Exe, Operation, DetectedPaths) and (DetectedPaths <> '') then
  begin
    if DisplayPath = '' then
      DisplayPath := DetectedPaths;
    if MsgBox(WithDetails(CustomMessage(MessageKey), DisplayPath),
      mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
      Result := 'delete';
  end;
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
var
  Active: TArrayOfString;
  Exe, DataAction, WebViewAction, RecoveryAction: String;
begin
  if Step = usUninstall then
  begin
    if CheckForMutexes(ApplicationMutex) then
      RaiseException(CustomMessage('CloseRailKeeper'));
    if not ReadRegistration(Active) then
      RaiseException(CustomMessage('RepairFirst'));
    if not ValidSlot(Active[0]) then
      RaiseException(CustomMessage('RepairFirst'));
    Exe := AddBackslash(DefaultProgramDir) + 'versions\' + Active[0] + '\RailKeeper.exe';
    if not FileExists(Exe) then
      RaiseException(CustomMessage('RepairFirst'));
    DataAction := CleanupChoice(Exe, 'data-managed', 'RemoveData', '');
    WebViewAction := CleanupChoice(Exe, 'legacy-webview', 'RemoveLegacyWebView', '');
    RecoveryAction := CleanupChoice(Exe, 'recovery-managed', 'RemoveRecovery',
      ExpandConstant('{localappdata}\RailKeeper\recovery'));
    if not CallMaintenance(Exe, 'uninstall ' + DataAction + ' ' + WebViewAction + ' ' + RecoveryAction, RetainedPaths) then
      RaiseException(WithDetails(CustomMessage('UninstallError'), RetainedPaths));
  end;
  if (Step = usPostUninstall) and (RetainedPaths <> '') and not UninstallSilent then
    MsgBox(WithDetails(CustomMessage('DataKept'), RetainedPaths), mbInformation, MB_OK);
end;
