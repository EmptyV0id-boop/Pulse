# Pulse

A portable Windows x64 gaming dashboard with live frame graphs, hardware readings and Streamlabs Desktop statistics.

[Download the latest Windows ZIP](https://github.com/EmptyV0id-boop/Pulse/releases/latest/download/Pulse-Windows-x64.zip) · [All releases](https://github.com/EmptyV0id-boop/Pulse/releases) · [Setup guide](START-HERE.txt)

## Getting started

Extract the ZIP to a writable folder and open Pulse.exe. Pulse launches a local dashboard in Edge or your default browser. The app is unsigned. Review the source or build locally if you prefer. Keep Windows security features enabled.

Already using an earlier version? Quit through Settings, extract the new version into a fresh folder, and copy your trusted PresentMon.exe into it. No other monitoring software is bundled.

- Windows counters provide CPU, RAM, disk and network readings.
- NVIDIA GPU data comes from nvidia-smi. CPU temperature and package power use an embedded LibreHardwareMonitorLib helper. It starts with Pulse and exits when the local connection closes. No CSV logging or standalone monitoring window is necessary. See [notices](NOTICES.md). Ryzen sensors may require an installed PawnIO driver and Windows approval. The reader uses normal permissions first. Optional elevation applies only to the CPU helper for this session. Previous CSV and loopback readings are fallbacks.
- The optional PresentMon console app supplies frame intervals for Geometry Dash, Roblox, Minecraft and Fortnite. Auto follows the foreground supported game.
- Streamlabs Desktop connects automatically on this PC through its local TCP interface. Pulse only queries status and performance. No token, stream key or Remote Control setup is needed. Some builds omit skipped frames.

## Updates and privacy

Pulse checks this repository's latest stable release on startup unless disabled in Settings. GitHub receives a normal HTTPS request including the client's IP and Pulse version. The app sends no sensor data to GitHub. You choose when to install. Release notes appear as plain text.

Updates trust the public repository and GitHub's HTTPS release metadata. Pulse checks the asset name, URL, size, SHA-256 digest, Windows architecture and version. The digest is not an independent publisher signature. Protect repository and workflow access. Only install software you trust.

Pulse keeps the last executable as Pulse.exe.previous. If launching the replacement fails, Pulse attempts to restore the previous file. For a later failure, quit Pulse, rename the broken executable and rename the backup to Pulse.exe. Updates replace only the executable. Download a new ZIP for matching documentation and checksum files.

## Building

Use Go 1.24.4 or newer. On x64 Windows with .NET Framework 4.8, first run `./sensor/build.ps1` in PowerShell to build and test the helper from the pinned upstream archive. Then run these commands from the repository root in Git Bash.

```sh
go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o Pulse.exe .
```

The release workflow runs on main when VERSION changes. Use a new numeric major.minor.patch version and update RELEASE.md in the same commit. A release requires passing tests and Windows vet/build checks. The tests use synthetic readings and temporary files. Verify hardware and the update cycle on Windows.
