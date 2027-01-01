; kiln installer: per user, no admin rights. Built by build-release.ps1:
;   ISCC /DAppVersion=0.1.0 /DBin=..\dist\release\bin installer\kiln.iss
; It installs kiln-app.exe (tray + window) and kiln.exe (CLI) into the
; folder picked here (C:\kiln by default) and adds it to the user PATH.
; The app's first-run screen then suggests that same folder for the stack
; (www, servers, databases), so everything lands where the user chose. Setup
; and the uninstaller never touch the stack's files.

#ifndef AppVersion
  #error Pass the version: ISCC /DAppVersion=x.y.z installer\kiln.iss
#endif
; Folder holding the exes to install, relative to this script.
#ifndef Bin
  #define Bin "..\dist"
#endif
; The app's settings folder (appconf.Dir). Only test builds change it, to match
; KILN_APPDATA, so uninstalling a test copy leaves the real one alone.
#ifndef AppData
  #define AppData "{localappdata}\kiln"
#endif

[Setup]
; AppId must never change: it's how Setup finds an existing install to upgrade
; in place, and the app reads "<AppId>_is1" to know it is an installed copy.
AppId=kiln
AppName=kiln
AppVersion={#AppVersion}
AppVerName=kiln {#AppVersion}
AppPublisher=HoloStack
AppPublisherURL=https://kiln.holostack.in
AppSupportURL=https://github.com/harsha2805/kiln
AppUpdatesURL=https://kiln.holostack.in
VersionInfoVersion={#AppVersion}
; Publisher details Windows shows in the file's Properties and next to its
; signature, so the installer isn't an anonymous download.
VersionInfoCompany=HoloStack
VersionInfoDescription=kiln Setup
VersionInfoProductName=kiln
; Exactly the version build.ps1 writes into the exes.
VersionInfoTextVersion={#AppVersion}
VersionInfoProductTextVersion={#AppVersion}
VersionInfoCopyright=Copyright (c) 2026 Harsha (HoloStack). Apache License 2.0.
AppCopyright=Copyright (c) 2026 Harsha (HoloStack)
; The stack goes in this folder too, so it's short, ASCII and outside the
; profile, like setup.DefaultRoot. Upgrades keep the folder already used.
DefaultDirName={sd}\kiln
DefaultGroupName=kiln
DisableProgramGroupPage=yes
UninstallDisplayIcon={app}\kiln-app.exe
UninstallDisplayName=kiln
OutputDir=..\dist\release
OutputBaseFilename=kiln_setup_{#AppVersion}
SetupIconFile=kiln.ico
; What kiln sends over the network, shown before installing (silent
; updates skip it). The same text is on kiln.holostack.in/privacy.
InfoBeforeFile=privacy.txt
Compression=lzma2/ultra64
SolidCompression=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=lowest
WizardStyle=modern
MinVersion=10.0
; The user PATH changes; tell open programs (new terminals pick it up).
ChangesEnvironment=yes
; [Code] PrepareToInstall closes kiln first. Restart Manager is the backstop.
CloseApplications=yes
RestartApplications=no

[Messages]
SelectDirLabel3=Setup will install kiln into the following folder. Your sites (the www folder), the servers and the databases will go in this folder too.
SelectDirBrowseLabel=To continue, click Next. To pick a different folder, click Browse. Use a path without spaces or non-English letters, for example D:\kiln.

[Files]
Source: "{#Bin}\kiln-app.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\kiln.exe"; DestDir: "{app}"; Flags: ignoreversion
; Apache License 2.0 and the credit it asks redistributions to keep.
Source: "..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\NOTICE"; DestDir: "{app}"; DestName: "NOTICE.txt"; Flags: ignoreversion
; php and composer that run each site's PHP in terminals (package shim).
Source: "{#Bin}\shims\php.exe"; DestDir: "{app}\shims"; Flags: ignoreversion
Source: "{#Bin}\shims\composer.exe"; DestDir: "{app}\shims"; Flags: ignoreversion

[Icons]
Name: "{group}\kiln"; Filename: "{app}\kiln-app.exe"
Name: "{autodesktop}\kiln"; Filename: "{app}\kiln-app.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Shortcuts:"; Flags: unchecked
; Same HKCU Run value as the app's "Open kiln when you sign in" setting
; (ui.AutostartName), so the two always agree. [Code] sets the checkbox from it.
Name: "startup"; Description: "Open kiln when you sign in (in the tray)"; GroupDescription: "Startup:"; Flags: unchecked

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "kiln"; ValueData: """{app}\kiln-app.exe"" --tray"; Check: StartupWanted
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "kiln"; Flags: deletevalue; Check: StartupUnwanted

[Run]
; Not skipifsilent: the in-app updater runs Setup with /SILENT and relies on
; this to reopen kiln once the upgrade finishes. Package managers (winget,
; Chocolatey) pass /NOLAUNCH: Chocolatey runs Setup as administrator, and kiln
; mustn't start elevated.
Filename: "{app}\kiln-app.exe"; Description: "Open kiln"; Flags: nowait postinstall; Check: LaunchWanted

[UninstallDelete]
; App settings, logs and the window's browser cache. Not the stack folder.
Type: filesandordirs; Name: "{#AppData}"
; node.exe, npm.exe and npx.exe, which kiln adds here itself (internal/shim/node.go).
Type: filesandordirs; Name: "{app}\shims"

[Code]
const
  RunKey = 'Software\Microsoft\Windows\CurrentVersion\Run';
  RunValue = 'kiln';
  EnvKey = 'Environment';

var
  StartupWasOn: Boolean;
  StartupTaskPrepared: Boolean;
  StackRoot: String;

{ LaunchWanted is false when Setup was started with /NOLAUNCH. }
function LaunchWanted: Boolean;
var
  I: Integer;
begin
  Result := True;
  for I := 1 to ParamCount do
    if CompareText(ParamStr(I), '/NOLAUNCH') = 0 then
      Result := False;
end;

function InitializeSetup: Boolean;
begin
  StartupWasOn := RegValueExists(HKCU, RunKey, RunValue);
  Result := True;
end;

{ The checkbox shows what Windows will actually do, so it matches the app's Settings. }
procedure CurPageChanged(CurPageID: Integer);
begin
  if (CurPageID = wpSelectTasks) and not StartupTaskPrepared then
  begin
    StartupTaskPrepared := True;
    if StartupWasOn then
      WizardSelectTasks('startup')
    else
      WizardSelectTasks('!startup');
  end;
end;

{ The stack lives in the install folder, and nginx, PHP and MySQL on Windows
  break on paths with spaces or non-English letters (setup.CheckRoot). }
function NextButtonClick(CurPageID: Integer): Boolean;
var
  Dir: String;
  I: Integer;
begin
  Result := True;
  if CurPageID <> wpSelectDir then
    Exit;
  Dir := WizardDirValue;
  for I := 1 to Length(Dir) do
    if (Ord(Dir[I]) > 127) or (Dir[I] = ' ') then
    begin
      MsgBox('"' + Dir + '" has spaces or non-English letters.' + #13#10#13#10 +
        'Your sites and servers go in this folder, and nginx, PHP and MySQL on Windows break on such paths. ' +
        'Pick a folder like C:\kiln or D:\kiln.', mbError, MB_OK);
      Result := False;
      Exit;
    end;
end;

{ Silent installs are the in-app updater: keep whatever the user chose. }
function StartupWanted: Boolean;
begin
  if WizardSilent then
    Result := StartupWasOn
  else
    Result := WizardIsTaskSelected('startup');
end;

function StartupUnwanted: Boolean;
begin
  Result := not StartupWanted;
end;

{ Closes a running kiln and stops its servers: the background service runs
  from kiln-app.exe or kiln.exe, which are about to be replaced or removed. }
procedure QuitKiln(const Dir: String);
var
  Code: Integer;
begin
  if FileExists(Dir + '\kiln-app.exe') then
    Exec(Dir + '\kiln-app.exe', '--quit', Dir, SW_HIDE, ewWaitUntilTerminated, Code);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  QuitKiln(ExpandConstant('{app}'));
  Result := '';
end;

{ ---- user PATH ---- }

function PathHas(const Path, Dir: String): Boolean;
begin
  Result := Pos(';' + Uppercase(Dir) + ';', ';' + Uppercase(Path) + ';') > 0;
end;

procedure AddToPath(const Dir: String);
var
  Path: String;
begin
  if not RegQueryStringValue(HKCU, EnvKey, 'Path', Path) then
    Path := '';
  if PathHas(Path, Dir) then
    Exit;
  if (Path <> '') and (Path[Length(Path)] <> ';') then
    Path := Path + ';';
  RegWriteExpandStringValue(HKCU, EnvKey, 'Path', Path + Dir);
end;

procedure RemoveFromPath(const Dir: String);
var
  Path: String;
  P: Integer;
begin
  if not RegQueryStringValue(HKCU, EnvKey, 'Path', Path) then
    Exit;
  Path := ';' + Path + ';';
  P := Pos(';' + Uppercase(Dir) + ';', Uppercase(Path));
  if P = 0 then
    Exit;
  Delete(Path, P, Length(Dir) + 1);
  Path := Copy(Path, 2, Length(Path) - 2);
  RegWriteExpandStringValue(HKCU, EnvKey, 'Path', Path);
end;

{ Puts Dir first on the user PATH, so kiln's php and composer win over
  other PHP folders there. (The system PATH still comes first; the app offers
  to fix that.) }
procedure PrependToPath(const Dir: String);
var
  Path: String;
begin
  RemoveFromPath(Dir);
  if not RegQueryStringValue(HKCU, EnvKey, 'Path', Path) then
    Path := '';
  if Path <> '' then
    Path := ';' + Path;
  RegWriteExpandStringValue(HKCU, EnvKey, 'Path', Dir + Path);
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Code: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    { A folder at a drive root inherits "Authenticated Users: Modify". Limit it
      to this account, SYSTEM and Administrators before the stack goes in.
      Upgrades get it too; www keeps its permissions (internal/winproc/acl_windows.go). }
    Exec(ExpandConstant('{app}\kiln.exe'), 'protect "' + ExpandConstant('{app}') + '"', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, Code);
    AddToPath(ExpandConstant('{app}'));
    PrependToPath(ExpandConstant('{app}\shims'));
  end;
end;

{ ---- uninstall ---- }

{ The stack folder from the app's app.json ("root": "C:\\kiln"),
  read before that folder is removed, so the goodbye message can point at it. }
function ReadStackRoot: String;
var
  Json: AnsiString;
  P: Integer;
  S: String;
begin
  Result := '';
  if not LoadStringFromFile(ExpandConstant('{#AppData}\app.json'), Json) then
    Exit;
  S := String(Json);
  P := Pos('"root": "', S);
  if P = 0 then
    Exit;
  S := Copy(S, P + 9, Length(S));
  P := Pos('"', S);
  if P = 0 then
    Exit;
  Result := Copy(S, 1, P - 1);
  StringChangeEx(Result, '\\', '\', True);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Command: String;
  Code: Integer;
begin
  if CurUninstallStep = usUninstall then
  begin
    StackRoot := ReadStackRoot;
    QuitKiln(ExpandConstant('{app}'));
    { Don't leave kiln's certificate authority trusted once the app is gone.
      Windows asks to confirm; the CA files go with the settings folder below. }
    if DirExists(ExpandConstant('{#AppData}\ca')) and FileExists(ExpandConstant('{app}\kiln.exe')) then
      Exec(ExpandConstant('{app}\kiln.exe'), 'https untrust', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, Code);
    { Remove sign-in start only when it points at this installation. }
    if RegQueryStringValue(HKCU, RunKey, RunValue, Command) and
       (CompareText(Command, '"' + ExpandConstant('{app}\kiln-app.exe') + '" --tray') = 0) then
      RegDeleteValue(HKCU, RunKey, RunValue);
    RemoveFromPath(ExpandConstant('{app}'));
    RemoveFromPath(ExpandConstant('{app}\shims'));
    { "Fix PATH" may have put an administrators-only copy of the shims on the
      system PATH; taking it off needs administrator approval. }
    if DirExists(ExpandConstant('{commonpf64}\kiln\shims')) and FileExists(ExpandConstant('{app}\kiln.exe')) then
      ShellExec('runas', ExpandConstant('{app}\kiln.exe'), 'shims remove-system', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, Code);
  end;
  if (CurUninstallStep = usPostUninstall) and (StackRoot <> '') and DirExists(StackRoot) and not UninstallSilent then
    MsgBox('kiln is removed. Your stack folder was kept, with your sites and databases:' + #13#10#13#10 +
      StackRoot + #13#10#13#10 + 'Delete it yourself if you no longer need it.', mbInformation, MB_OK);
end;
