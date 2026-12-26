package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"
)

// The command is constant. No strings from the phone enter PowerShell.
const inventoryScript = `
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
$ErrorActionPreference = 'SilentlyContinue'
$c = Get-CimInstance Win32_Processor -Property Name,NumberOfCores,NumberOfLogicalProcessors | Select-Object -First 1
$g = @(Get-CimInstance Win32_VideoController -Property Name | ForEach-Object { $_.Name })
$m = @(Get-CimInstance Win32_PhysicalMemory -Property Manufacturer,PartNumber,Capacity,SMBIOSMemoryType,ConfiguredClockSpeed | ForEach-Object {
 [PSCustomObject]@{Maker=[string]$_.Manufacturer;Part=[string]$_.PartNumber;Bytes=[uint64]$_.Capacity;Type=[int]$_.SMBIOSMemoryType;Rate=[int]$_.ConfiguredClockSpeed}
})
$d = @(Get-CimInstance -Namespace root\Microsoft\Windows\Storage -ClassName MSFT_PhysicalDisk -Property Model,Size,MediaType,BusType | ForEach-Object {
 [PSCustomObject]@{Model=[string]$_.Model;Bytes=[uint64]$_.Size;Media=[int]$_.MediaType;Bus=[int]$_.BusType}
})
if (!$d.Count) {
 $d = @(Get-CimInstance Win32_DiskDrive -Property Model,Size | ForEach-Object {
  [PSCustomObject]@{Model=[string]$_.Model;Bytes=[uint64]$_.Size}
 })
}
[PSCustomObject]@{CPU=[string]$c.Name;Cores=[int]$c.NumberOfCores;Threads=[int]$c.NumberOfLogicalProcessors;GPUs=$g;Modules=$m;Drives=$d} | ConvertTo-Json -Depth 4 -Compress
`

func readInventory() *hardwareSpecs {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	b, err := hidden(ctx, filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", inventoryScript).Output()
	var s hardwareSpecs
	if err != nil || json.Unmarshal(b, &s) != nil || s.CPU == "" && len(s.Modules)+len(s.GPUs)+len(s.Drives) == 0 {
		return nil
	}
	return &s
}
