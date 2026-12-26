[Setup]
AppId=PulseGamingDashboard
AppName=Pulse
AppVersion={#PulseVersion}
AppVerName=Pulse {#PulseVersion}
VersionInfoVersion={#PulseVersion}.0
VersionInfoDescription=Pulse Setup
AppPublisher=Pulse
AppPublisherURL=https://github.com/EmptyV0id-boop/Pulse
AppUpdatesURL=https://github.com/EmptyV0id-boop/Pulse/releases
DefaultDirName={localappdata}\Programs\Pulse
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableWelcomePage=no
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
OutputDir=..
OutputBaseFilename=Pulse-Setup-x64
SetupIconFile=..\Pulse.ico
UninstallDisplayIcon={app}\Pulse.exe
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
CloseApplications=yes
RestartApplications=no

[Messages]
WelcomeLabel1=Welcome to Pulse
WelcomeLabel2=Install the gaming performance dashboard for your Windows account.%n%nIf you already use Pulse, quit it from Settings or the system tray first. Your saved preferences and device pairings stay in place.

[Tasks]
Name: desktopicon; Description: "Create a desktop shortcut"; Flags: unchecked

[Files]
Source: "..\Pulse.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\START-HERE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\NOTICES.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "{code:CaptureSource}"; DestDir: "{app}"; DestName: "PresentMon.exe"; Flags: external onlyifdoesntexist uninsneveruninstall; Check: ImportCapture

[Icons]
Name: "{userprograms}\Pulse"; Filename: "{app}\Pulse.exe"; WorkingDir: "{app}"; Comment: "Pulse - Gaming performance dashboard"; Check: OwnLink('{userprograms}\Pulse.lnk')
Name: "{userdesktop}\Pulse"; Filename: "{app}\Pulse.exe"; WorkingDir: "{app}"; Comment: "Pulse - Gaming performance dashboard"; Tasks: desktopicon; Check: OwnLink('{userdesktop}\Pulse.lnk')

[Run]
Filename: "{app}\Pulse.exe"; Description: "Launch Pulse"; Flags: postinstall nowait skipifsilent

[UninstallDelete]
Type: files; Name: "{app}\Pulse.exe.previous"

[Code]
const
  RunKey = 'Software\Microsoft\Windows\CurrentVersion\Run';
  RunName = 'PulseGamingDashboard';
var
  CapturePage: TInputFileWizardPage;

function OwnLink(Path: String): Boolean;
var
  ShellObject, Link: Variant;
begin
  Path := ExpandConstant(Path);
  Result := not FileExists(Path);
  if not Result then
    try
      ShellObject := CreateOleObject('WScript.Shell');
      Link := ShellObject.CreateShortcut(Path);
      Result := (Link.Description = 'Pulse - Gaming performance dashboard') and
                (Link.Arguments = '');
    except
      Result := False;
    end;
end;

procedure InitializeWizard;
begin
  CapturePage := CreateInputFilePage(wpSelectTasks, 'Game FPS capture',
    'Optional Intel PresentMon console tool',
    'Already using Pulse? Select your trusted PresentMon.exe from the old folder. ' +
    'Pulse will run this program for FPS and frame times. Leave blank to skip and set it up later.');
  CapturePage.Add('PresentMon console executable:', 'Executable files|*.exe', '.exe');
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (PageID = CapturePage.ID) and FileExists(ExpandConstant('{app}\PresentMon.exe'));
end;

function CaptureSource(Param: String): String;
begin
  Result := CapturePage.Values[0];
end;

function ImportCapture: Boolean;
begin
  Result := CapturePage.Values[0] <> '';
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Path: String;
begin
  Result := True;
  if CurPageID = CapturePage.ID then begin
    Path := CapturePage.Values[0];
    if Path <> '' then begin
      Result := FileExists(Path) and (CompareText(ExtractFileName(Path), 'PresentMon.exe') = 0);
      if not Result then
        MsgBox('Select a trusted file named PresentMon.exe or clear the field to skip.', mbError, MB_OK);
    end;
  end;
end;

function StartupCommand: String;
begin
  Result := ExpandConstant('"{app}\Pulse.exe" --startup');
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Old: String;
begin
  if CurStep = ssPostInstall then
    if RegQueryStringValue(HKCU, RunKey, RunName, Old) then
      if (Copy(Old, 1, 1) = '"') and (CompareText(Copy(Old, Length(Old)-20, 21), '\Pulse.exe" --startup') = 0) then
        RegWriteStringValue(HKCU, RunKey, RunName, StartupCommand);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Cmd: String;
begin
  if CurUninstallStep = usUninstall then
    if RegQueryStringValue(HKCU, RunKey, RunName, Cmd) then
      if CompareText(Cmd, StartupCommand) = 0 then
        RegDeleteValue(HKCU, RunKey, RunName);
end;
