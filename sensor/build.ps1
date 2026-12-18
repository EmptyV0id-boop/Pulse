$ErrorActionPreference = "Stop"
$work = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -Path $work -ItemType Directory | Out-Null
try {
  $zip = Join-Path $work 'lhm.zip'
  Invoke-WebRequest 'https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/download/v0.9.6/LibreHardwareMonitor.zip' -OutFile $zip
  if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne '086d9f1b5a99e643edc2cfaaac16051685b551e4c5ac0b32a57c58c0e529c001') { throw 'Unexpected LibreHardwareMonitor archive' }
  Expand-Archive $zip -DestinationPath $work
  $out = Join-Path $PSScriptRoot 'PulseSensors.exe'
  $compiler = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
  $flags = @('/nologo','/target:winexe','/platform:x64','/optimize+',"/out:$out","/reference:$work\LibreHardwareMonitorLib.dll")
  Get-ChildItem -Path $work -Filter '*.dll' | Where-Object { $_.Name -notmatch '^(Aga\.|OxyPlot|Microsoft.Win32.TaskScheduler)' } | ForEach-Object {
    $flags += "/resource:$($_.FullName),$($_.Name)"
  }
  $service = Join-Path $work 'PulseCpuSensors.exe'
  $serviceFlags = @($flags | Where-Object { $_ -notlike '/out:*' })
  & $compiler @serviceFlags /define:SERVICE /reference:System.ServiceProcess.dll "/out:$service" "$PSScriptRoot\Reader.cs" "$PSScriptRoot\Service.cs"
  if ($LASTEXITCODE -ne 0) { throw 'Service compile failed' }
  & $compiler /nologo /target:winexe /platform:x64 /optimize+ /reference:System.ServiceProcess.dll "/out:$PSScriptRoot\PulseSensorSetup.exe" "/resource:$service,PulseCpuSensors.exe" "$PSScriptRoot\Setup.cs"
  if ($LASTEXITCODE -ne 0) { throw 'Service setup compile failed' }
  & $compiler @flags "$PSScriptRoot\Reader.cs"
  if ($LASTEXITCODE -ne 0) { throw 'Sensor compile failed' }
  $p = Start-Process -FilePath $out -ArgumentList 'test' -PassThru
  if (!$p.WaitForExit(30000) -or $p.ExitCode -ne 0) { throw "CPU library test failed ($($p.ExitCode))" }
} finally {
  Remove-Item -LiteralPath $work -Recurse -Force
}
