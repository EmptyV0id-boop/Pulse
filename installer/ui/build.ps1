$ErrorActionPreference='Stop'
Set-Location (Split-Path (Split-Path $PSScriptRoot -Parent) -Parent)
$engine="Pulse-Setup-x64.exe"
Invoke-WebRequest 'https://github.com/EmptyV0id-boop/Pulse/releases/download/v1.21.0/Pulse-Setup-x64.exe' -OutFile $engine
if ((Get-FileHash $engine).Hash -ne '8abc694c2446a3c0e2c4aedb912bfcbb9d50885f4a361e6dbb62376a3f16913f') {throw 'Unexpected installer'}
$net="$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319"
$argsList=@('/nologo','/codepage:65001','/platform:x64','/optimize+','/win32icon:Pulse.ico',
'/resource:installer\ui\Setup.xaml,layout','/resource:brand.png,logo',"/resource:$engine,engine",
'/r:System.Windows.Forms.dll','/r:System.Xaml.dll','/r:System.Drawing.dll',
"/r:$net\WPF\WindowsBase.dll","/r:$net\WPF\PresentationCore.dll","/r:$net\WPF\PresentationFramework.dll")
& "$net\csc.exe" @argsList /target:exe /define:TEST /out:CheckSetup.exe installer\ui\Setup.cs
if ($LASTEXITCODE) {throw 'Test compilation failed'}
& "$net\csc.exe" @argsList /target:winexe /out:Pulse-Custom-Setup.exe installer\ui\Setup.cs
if ($LASTEXITCODE) {throw 'Compilation failed'}
if (!$env:GITHUB_ACTIONS) {return}
$dir="$env:LOCALAPPDATA\Programs\Pulse"
if(Test-Path $dir){throw 'Use a clean runner'}
foreach($pass in 'Install','Repair'){
  $env:CAPTURE_DIR="$PWD\preview\$pass"
  .\CheckSetup.exe
  if ($LASTEXITCODE) {throw "$pass failed"}
  if ((Get-FileHash "$dir\Pulse.exe").Hash -ne '0d54473ed7ec28966e4df073647a36966f8c2cbb34fe23bcd51eaef4dafd2279'){throw 'Wrong payload'}
  $runKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
  if ((Get-ItemProperty $runKey).PulseGamingDashboard -ne ('"'+$dir+'\Pulse.exe" --startup')) {throw 'Startup preference failed'}
  if ((Get-ItemProperty HKCU:\Software\PulseGamingDashboard).RunInBackground -ne 1) {throw 'Tray preference failed'}
  if (!(Test-Path (Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'Pulse.lnk'))) {throw 'Desktop shortcut missing'}
  if (!(Test-Path "$env:CAPTURE_DIR\3.png")) {throw 'Missing review'}
}
$u=Start-Process "$dir\unins000.exe" -ArgumentList '/VERYSILENT','/NORESTART' -PassThru -Wait
if($u.ExitCode -or (Test-Path "$dir\Pulse.exe")){throw 'Uninstall failed'}
Copy-Item Pulse-Custom-Setup.exe preview
(Get-FileHash Pulse-Custom-Setup.exe).Hash | Set-Content preview\SHA256.txt
