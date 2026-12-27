$ErrorActionPreference='Stop'
Set-Location (Split-Path (Split-Path $PSScriptRoot -Parent) -Parent)
$version=(Get-Content VERSION -Raw).Trim()
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid version' }
$engine="Pulse-Engine.exe"
Move-Item Pulse-Setup-x64.exe $engine -Force
$digest=(Get-FileHash $engine).Hash.ToLowerInvariant()
$src=(Get-Content installer\ui\Setup.cs -Raw -Encoding utf8).Replace('__PULSE_VERSION__',$version).Replace('__ENGINE_SHA256__',$digest)
$cs=Join-Path $env:TEMP ("pulse-setup-"+[Guid]::NewGuid().ToString()+".cs")
Set-Content $cs $src -Encoding utf8
$net="$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319"
$argsList=@('/nologo','/codepage:65001','/platform:x64','/optimize+','/win32icon:Pulse.ico',
'/resource:installer\ui\Setup.xaml,layout','/resource:brand.png,logo',"/resource:$engine,engine",
'/r:System.Windows.Forms.dll','/r:System.Xaml.dll','/r:System.Drawing.dll',
"/r:$net\WPF\WindowsBase.dll","/r:$net\WPF\PresentationCore.dll","/r:$net\WPF\PresentationFramework.dll")
& "$net\csc.exe" @argsList /target:exe /define:TEST /out:CheckSetup.exe $cs
if ($LASTEXITCODE) {throw 'Test compilation failed'}
& "$net\csc.exe" @argsList /target:winexe /out:Pulse-Setup-x64.exe $cs
if ($LASTEXITCODE) {throw 'Compilation failed'}
Remove-Item $cs
$hash=(Get-FileHash Pulse-Setup-x64.exe).Hash.ToLowerInvariant()
"$hash  Pulse-Setup-x64.exe" | Set-Content Pulse-Setup-x64.sha256 -Encoding ascii
if (!$env:GITHUB_ACTIONS) {return}
$dir="$env:LOCALAPPDATA\Programs\Pulse"
if(Test-Path $dir){throw 'Use a clean runner'}
foreach($pass in 'Install','Repair'){
  $env:CAPTURE_DIR="$PWD\preview\$pass"
  .\CheckSetup.exe
  if ($LASTEXITCODE) {throw "$pass failed"}
  if ((Get-FileHash "$dir\Pulse.exe").Hash -ne (Get-FileHash .\Pulse.exe).Hash){throw 'Wrong payload'}
  if ((Get-FileHash "$dir\PulseCapture\PresentMon.exe").Hash -ne (Get-FileHash .\installer\PresentMon.exe).Hash){throw 'Missing capture tool'}
  $runKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
  if ((Get-ItemProperty $runKey).PulseGamingDashboard -ne ('"'+$dir+'\Pulse.exe" --startup')) {throw 'Startup preference failed'}
  if ((Get-ItemProperty HKCU:\Software\PulseGamingDashboard).RunInBackground -ne 1) {throw 'Tray preference failed'}
  if (!(Test-Path (Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'Pulse.lnk'))) {throw 'Desktop shortcut missing'}
  if (!(Test-Path "$env:CAPTURE_DIR\3.png")) {throw 'Missing review'}
}
$u=Start-Process "$dir\unins000.exe" -ArgumentList '/VERYSILENT','/NORESTART' -PassThru -Wait
if($u.ExitCode -or (Test-Path "$dir\Pulse.exe")){throw 'Uninstall failed'}
