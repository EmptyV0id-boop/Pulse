$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$version = (Get-Content VERSION -Raw).Trim()
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid version' }

function Invoke-Installer([string]$File, [string[]]$Options) {
    $process = Start-Process -FilePath $File -ArgumentList $Options -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "$File exited with $($process.ExitCode)" }
}

$compiler = Join-Path $env:RUNNER_TEMP 'InnoSetup'
$tool = Join-Path $env:RUNNER_TEMP 'innosetup-6.7.4.exe'
Invoke-WebRequest 'https://github.com/jrsoftware/issrc/releases/download/is-6_7_4/innosetup-6.7.4.exe' -OutFile $tool
$sig = Get-AuthenticodeSignature $tool
if ($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'Pyrsys B\.V\.') {
    throw "Unexpected Inno Setup signature $($sig.Status) $($sig.SignerCertificate.Subject)"
}
$quiet = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-')
Invoke-Installer $tool ($quiet + @('/CURRENTUSER', "/DIR=`"$compiler`""))
& "$compiler\ISCC.exe" "/DPulseVersion=$version" 'installer\Pulse.iss'
if ($LASTEXITCODE -ne 0) { throw 'Setup compilation failed' }

# Exercise the real per-user package on an isolated GitHub-hosted runner.
$setup = (Resolve-Path '.\Pulse-Setup-x64.exe').Path
$dir = Join-Path $env:LOCALAPPDATA 'Programs\Pulse'
$program = Join-Path $dir 'Pulse.exe'
$link = Join-Path ([Environment]::GetFolderPath('Programs')) 'Pulse.lnk'
$desktop = Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'Pulse.lnk'
$reg = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\PulseGamingDashboard_is1'
$runKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
if ((Test-Path $dir) -or (Test-Path $reg) -or (Test-Path $link) -or (Test-Path $desktop)) { throw 'Expected a clean runner' }
Invoke-Installer $setup $quiet
if ((Get-FileHash $program).Hash -ne (Get-FileHash .\Pulse.exe).Hash) { throw 'Payload mismatch' }
if ((Get-ItemProperty $reg).DisplayVersion -ne $version) { throw 'Missing Installed apps entry' }
if ((Test-Path $desktop) -or !(Test-Path $link)) { throw 'Unexpected shortcuts' }
$shell = New-Object -ComObject WScript.Shell
if ($shell.CreateShortcut($link).TargetPath -ne $program) { throw 'Invalid Start shortcut' }
if ((& $program --pulse-version | Out-String).Trim() -ne $version) { throw 'Wrong installed version' }
if (!(Test-Path $runKey)) { New-Item -Path $runKey -Force | Out-Null }
Set-ItemProperty $runKey PulseGamingDashboard '"C:\Portable\Pulse.exe" --startup'
Set-Content "$dir\PresentMon.exe" 'user-owned placeholder'
Invoke-Installer $setup ($quiet + '/TASKS=desktopicon')
if (!(Test-Path $desktop)) { throw 'Missing desktop shortcut' }
if ((Get-ItemProperty $runKey).PulseGamingDashboard -ne "`"$program`" --startup") { throw 'Startup migration failed' }
Invoke-Installer "$dir\unins000.exe" $quiet
if ((Test-Path $program) -or (Test-Path $link) -or (Test-Path $desktop) -or (Test-Path $reg)) { throw 'Uninstall failed' }
if ((Get-ItemProperty $runKey).PulseGamingDashboard) { throw 'Startup entry left behind' }
if (!(Test-Path "$dir\PresentMon.exe")) { throw 'Removed a user file' }
# Only remove the exact fixture on this initially empty CI runner.
if ((Get-Content "$dir\PresentMon.exe" -Raw).Trim() -ne 'user-owned placeholder') {throw 'Unexpected fixture'}
Remove-Item "$dir\PresentMon.exe"
if (Test-Path $dir) { [System.IO.Directory]::Delete($dir, $false) }
