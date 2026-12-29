# Pulse

[Pulse](https://pulseperformance.app/) monitors your Windows PC or Apple silicon Mac. Track frame times and Streamlabs on Windows, inspect hardware readings on either desktop, or keep a paired dashboard on your phone.

Choose **Settings → Display → Compact view** for a smaller desktop layout. Press **Space** on the dashboard to pause or resume. On Windows, **Ctrl + comma** opens Settings.

**[Download Pulse Setup for Windows x64](https://github.com/EmptyV0id-boop/Pulse/releases/latest/download/Pulse-Setup-x64.exe)** · [Portable ZIP](https://github.com/EmptyV0id-boop/Pulse/releases/latest/download/Pulse-Windows-x64.zip) · [All releases](https://github.com/EmptyV0id-boop/Pulse/releases) · [Setup guide](START-HERE.txt)

## Mac beta

[Mac downloads](https://pulseperformance.app/#download) · [Mac features and setup](INSTALL-MAC.md)

Unzip Pulse Setup, choose a destination and select **Install Pulse**. Or open the optional disk image, drag Pulse into Applications and eject it.

The packaged build requires macOS 14 or later and is ad hoc signed, without Apple notarization. For an existing installation with Updates use Updates → Check for updates → Install and restart.

### Alternate SwiftUI source build

[Mac source and features](mac/README.md) · [Mac build status](https://github.com/EmptyV0id-boop/Pulse/actions/workflows/mac.yml)

To build locally on macOS 14+ with Apple developer tools, run `bash "Build Pulse.command"` from this directory. The script tests the hardware reader, builds a universal application and reveals it in Finder. Drag Pulse.app into Applications.

## Getting started on Windows

Choose **Pulse-Setup-x64.exe** for a normal installation. Quit any existing copy first. The dark setup wizard lets you change folders, add a desktop shortcut and choose whether Pulse starts in the tray at sign-in. The default folder is `%LOCALAPPDATA%\Programs\Pulse`. Setup creates a Start menu shortcut. Setup includes the Intel PresentMon 2.3.1 console in PulseCapture. Pulse uses an existing PresentMon.exe next to Pulse.exe first. Setup preserves saved settings and moves an existing Pulse sign-in entry to the installed copy. Use Windows Settings → Apps → Installed apps to uninstall. Settings, your own PresentMon file and the separately installed sensor service are retained. To remove the service, use Pulse Settings before uninstalling.

Prefer portable use? Extract the ZIP to a writable folder and open Pulse.exe. Pulse launches a local dashboard in Edge or your default browser. The app is unsigned. Review the source or build locally if you prefer. Keep Windows security features enabled.

On first launch Pulse uses Windows PowerShell and the Windows shell to create a **Pulse** shortcut in your personal Start menu. Search for **Pulse** to launch it. The shortcut points to the portable executable and survives in-place updates. If you delete it, use **Settings → Windows → Restore Start menu shortcut** to bring it back. Opening Pulse from a new folder updates its shortcut. Existing unrelated shortcuts are left alone.

The built-in updater works in both layouts. To switch from portable to installed, run Setup once. The old portable folder stays where you left it.

- Windows counters provide CPU, RAM, disk and network readings.
- NVIDIA GPU data comes from nvidia-smi. CPU temperature and package power use an embedded LibreHardwareMonitorLib helper. In session mode it starts with Pulse and exits when the local connection closes. No CSV logging or standalone monitoring window is necessary. See [notices](NOTICES.md). Ryzen sensors may require an installed PawnIO driver and Windows approval. The reader uses normal permissions first. Optional elevation applies only to the CPU helper for this session. Each reading expires independently after six seconds. The normal reader retries up to three times after a disconnect or four consecutive empty samples. See **Settings → Sensor setup** to check status or retry manually. Previous CSV and loopback readings are fallbacks.
- Auto uses the PresentMon console app to follow the last detected game through Alt+Tab. Background indicates the selected game is unfocused. If it stops presenting, FPS clears until frames resume. Play for a few seconds, then click **Auto** to lock onto that game across restarts. Click **Locked** to resume automatic detection. Pulse uses built-in names, local Steam manifests and Windows product details for titles. The heading stays **Performance** until a title is available. FPS capture continues even if the title is unknown. Common desktop apps are filtered, but other animated windows can be detected. Games must expose frame data and an identifiable process to PresentMon.
- Streamlabs Desktop connects automatically on this PC through its local TCP interface. Pulse only queries status and performance. No token, stream key or Remote Control setup is needed. Some builds omit skipped frames.

## Optional Windows CPU sensor service

Open **Settings → Sensors → CPU sensor service → Install sensor service**. Review the prompt and approve the unsigned PulseSensorSetup.exe only if you trust this build. This installs the embedded CPU reader at `%ProgramFiles%\Pulse CPU Sensors\PulseCpuSensors.exe` as the automatic **Pulse CPU Sensors** service. The dashboard stays at normal permissions. Pulse does not install or change PawnIO.

The service runs as LocalSystem for hardware access and keeps sampling when Pulse is closed. It publishes only a timestamp, CPU temperature and package power in local memory readable by interactive users and administrators. It accepts no dashboard commands and opens no network listener. Settings shows service state, driver state and current source. A running service cannot guarantee hardware support or driver access.

Use **Uninstall sensor service** in the same panel to stop and remove it for all users before deleting Pulse. Removal requires Windows approval and leaves PawnIO alone. In-app updates replace only the dashboard and its bundled setup. To replace an installed reader, uninstall and reinstall it from Settings. To keep using session mode, skip installation.

## Windows tray and startup

Open Settings → Windows and enable Run in background and Launch at sign-in. Both are off by default. With both on, Pulse starts directly in the notification area when you sign in to Windows. Leave Pulse.exe in its current folder. To move it, turn off Launch at sign-in first and re-enable it from the new location.

With Run in background enabled, closing the dashboard leaves the collector and any enabled phone link running. Click the Pulse tray icon (it may be under the hidden icons arrow) or open Pulse from Start to bring the dashboard back. Right-click the icon and choose Quit Pulse to stop monitoring and mobile access. The optional CPU sensor service has its own separate lifecycle.

Launch at sign-in alone opens the dashboard. Run in background alone keeps Pulse running once you start it manually. Sign-in startup uses a per-user Windows Run entry. If Windows disables the entry, check Startup apps. When the tray is unavailable at sign-in, Pulse opens the dashboard.

## Mobile dashboard for Windows

1. Install Tailscale on the PC and iPhone from https://tailscale.com/download and sign in to the same personal network on both.
2. In Pulse for Windows choose Settings → Devices → Enable mobile. Approve private HTTPS in Tailscale if prompted. HTTPS certificates publish the PC's Tailscale DNS name in public certificate logs. Stats require pairing.
3. Choose the phone pairing option. Scan the QR code in Camera and open the link in Safari. Choose Share → Add to Home Screen → Open as Web App. Launch Pulse from that icon before pairing.
4. Select Create phone code on the PC and enter it on the phone. A code works once, for up to three minutes and five attempts. Pairing a new browser replaces the previous one. The phone session lasts up to 90 days.
5. Leave the PC awake with Pulse open. Keep Tailscale connected on both devices for Wi-Fi and cellular. Use Keep awake on supported phones while the page is visible. The desktop Pause button pauses only the desktop display.

Tap a dashboard card and drag along its chart to inspect readings. Choose Back to live to return to incoming samples.

Mobile sharing is off by default. Once enabled it starts with Pulse. Disable & unpair stops sharing and revokes the session. Tap a dashboard card to see recent readings. Memory → RAM or VRAM shows the top eight apps. In addition to game title and readings, the paired phone can request app names, process counts and memory use. It requests these every three seconds while Top apps is visible. Disk activity → Storage map lets the paired phone start a read-only scan of a listed PC drive, see category sizes and folder paths, and cancel its own scan. Scanning continues on the PC when you close the panel. A new scan replaces the previous results. The phone cannot change files, control applications, adjust settings or install updates.

Troubleshooting — check Tailscale is signed in, MagicDNS and HTTPS are enabled and Tailscale Serve port 8443 is available. Choose Retry if Pulse started before Tailscale connected. No public port forwarding or Funnel is needed. If you change the PC's Tailscale DNS name, scan the new link.

## Review preview: Compare periods

In desktop Hardware history, select a moment and choose **Compare periods**. Compare two adjacent 15-second periods of CPU, GPU, memory, network and disk readings together. Read the largest measured utilization change and inspect the sample averages and coverage counts. A period needs eight distinct, fresh readings per metric with no gap over four seconds. Missing data stays unavailable. GPU timestamps are approximate; temperature, game and stream metrics are excluded for now. This is descriptive evidence, not a diagnosis, and no report is saved automatically. Latest or closing Details clears the comparison.

Choose **Save report** to request a local text-file download from the browser with the same comparison, UTC period boundaries, the held chart moment, reading counts, longest gaps and eligible timestamped samples (including samples from periods with too little coverage for an average). No extra readings are collected and the report is not uploaded. Reports contain numeric metrics and timestamps, not app names or folder paths.

The summary ranks only CPU, GPU and memory averages with enough readings in both periods, and states how many are comparable. The table shows coverage gaps. Windows GPU readings are assigned by their own approximate timestamps using only observations available through the held chart moment. Reports also list the collector and chart observation times for each eligible reading. Averages are unweighted and depend on the held history window; the timestamps cannot prove sensor freshness. Network and disk values are average sampled rates, not totals.

## Hardware history on Windows

Open Details on any hardware or Streamlabs card. Select a metric and a 1, 5 or 15 minute window. Drag across the graph, use the arrow keys or choose Go to peak. Selecting a moment holds the displayed window across cards while new readings continue in the background. CPU thread loads and network adapter readings follow your selection. Select a Streamlabs loss entry to jump to its sample. CSV exports the displayed window. Choose Latest, change the time range or close Details to release the held window.

- GPU shows NVIDIA clock speeds, fan target, power vs limit and video engine load across applications when supported.
- CPU shows the busiest thread over time and a load grid for up to 64 logical processors.
- Memory shows available RAM and VRAM, usage changes, system commit, cache and page reads.
- Streamlabs lists the five most recent increases in skipped or dropped frames with upload, output FPS and GPU context. Counts are sampled and exclude resets and gaps.
- Network shows active Wi-Fi and Ethernet links, including virtual adapters. Transfer totals cover observed traffic since Pulse started. Link speed is the adapter rate.
- Disk activity shows latency, queue length and operations per second across physical disks. Latency is blank when there are no corresponding operations.

The dashboard keeps 15 minutes of rolling history in memory. A held window can stay available longer, until released. Reloading clears both. Pausing stops history collection. Export CSV saves the selected card's chart metrics and UTC timestamps locally. Missing values are blank.

## Memory by app

Expand **Memory → Top apps** for up to eight apps ranked by private resident RAM or dedicated GPU memory. The list refreshes every three seconds while expanded and visible. Pause freezes the list. A badge such as ×4 means four processes are grouped. The longest bar is the largest app in the list. Pulse uses game labels when available, familiar app names and cleaned process names. Grouping is approximate, especially for shared launchers and Java.

**RAM → Close** asks the selected app's eligible visible windows to close after confirmation. Save work and stop any recording first. There is no force kill. Apps can show save dialogs, minimize to the tray or ignore the request. Pulse checks the window owner, executable and process creation time again before posting WM_CLOSE. The close control checks short window captions locally to avoid closing the dashboard. Captions stay out of the API, reports and logs.

RAM excludes shared pages and system caches. VRAM uses a Windows local memory query for the matching NVIDIA adapter. If direct queries return no usable rows, Pulse tries Windows local memory estimates, then dedicated memory estimates. Pulse first matches the PCI address from NVIDIA to Windows, then falls back to DXGI model or memory matching. It checks the GPU adapter ID, deduplicates process samples and labels the selected source. Windows estimates can overstate usage. Pulse omits groups above the GPU capacity or sampled usage. Protected processes and unsupported drivers can leave gaps, and shared allocations may overlap. No extra permissions are requested.

## Storage map

Open **Disk activity → Storage map**, select a local drive and choose **Scan drive**. The scan reads directory metadata. Select a category tile or legend item to filter the largest locations. **Direct files** counts files immediately inside a folder. **Top-level folders** includes descendants. Select a path to copy it. Cancel to keep partial results. Closing the panel lets the scan continue. The scan can generate disk activity, so avoid running it during benchmarks.

Category sizes use logical file lengths. Common install paths identify games, Windows and apps, then extensions classify other files. Compression, hard links, inaccessible paths and skipped reparse points or offline files can cause totals to differ from actual disk usage. The scan stores summary counts and a bounded list of largest folder paths in memory until another scan or exit. It does not delete files, upload paths or save a scan history.

## Game sessions

Open **Sessions** while playing or after closing a game. Pulse retains up to five recent game processes in memory until you clear sessions or quit Pulse. Switching back to the same process resumes its report. Tracking follows Auto or the locked game, even while the dashboard is paused. Background frames count toward session statistics. Like Auto, it may pick up other animated windows. No session log is written to disk.

The report shows average FPS, total sampled frame time, worst frame, peak CPU and GPU temperatures and peak VRAM. Each refresh-rate bar shows the fraction of individual PresentMon intervals at or below 1,000 ms divided by that rate. This differs from the dashboard's on-target percentage of one-second FPS samples. The five longest intervals over 16.67 ms include approximate capture times and nearby system readings, including Streamlabs live and recording status. Menus, loading and focus changes can affect results. **Copy summary** puts the selected report on the clipboard. **Clear sessions** leaves saved benchmarks intact.

### Frame timeline

In Sessions, drag across the chart or use the arrow keys to inspect the latest 300 recorded samples for the selected session. Each bar shows the longest frame in that sample. Samples typically cover a second. Periods without frame samples are omitted. The dashed line shows the target budget. Teal meets the target, purple exceeds it and orange marks a frame longer than 1/60 second. **Worst in view** selects the slowest frame in the retained window. **Latest** follows new samples. The full-session worst above the chart can be older than this window.

**Export CSV** downloads one row per retained sample with the sample end time in UTC, frame counts, sampled interval duration, average FPS, worst frame, long frame count, CPU and GPU load and temperatures, VRAM and Streamlabs activity. Missing sensor readings are blank. The readings are approximate context and cannot establish the cause of a spike.

Settings supports 60, 75, 90, 100, 120, 144, 165, 180, 200, 240, 280, 360, 480, 500, 540 and 600 Hz. The session report shows the selected target alongside the usual reference rates.

## Benchmarks

Open a game and confirm the FPS display is working. Choose Benchmark, check the displayed game, select a duration and start. Return to gameplay during the five-second countdown. Capture continues with the panel closed or the display paused. Keep Pulse running until the timer ends. Repeat the same scene with different settings to compare.

Pulse pins the selected game's busiest swap chain at the start of capture. Metrics use frame intervals received from PresentMon during that window. Within budget counts intervals at or below 1000 divided by your target in Hz. Long frames exceed 1/60 second. Lows invert the mean duration of the slowest 1% or 0.1% of intervals. A timing warning appears when the summed intervals differ from elapsed time by more than 10%. Changing windows or a game restarting can affect the capture.

Peaks use once-per-second sensor samples. Streamlabs tags mean streaming or recording was detected at least once during the run. Choose a baseline from other runs with the same game, duration and target. The closest older match is selected when available. The Change column subtracts the baseline from the selected value. Budget differences are percentage points. Check timing and Streamlabs warnings before drawing conclusions. Up to 10 summaries persist in %APPDATA%\Pulse\benchmarks.json. Use Export CSV to save them elsewhere or Clear history to remove them. Raw frame samples are not saved.

## Updates and privacy

Pulse checks this repository's latest stable release on startup unless disabled in Settings. GitHub receives a normal HTTPS request including the client's IP and Pulse version. The app sends no sensor data to GitHub. You choose when to install. Release notes appear as plain text.

Updates trust the public repository and GitHub's HTTPS release metadata. Pulse checks the asset name, URL, size, SHA-256 digest, Windows architecture and version. The digest is not an independent publisher signature. Protect repository and workflow access. Only install software you trust.

Pulse keeps the last executable as Pulse.exe.previous. If launching the replacement fails, Pulse attempts to restore the previous file. For a later failure, quit Pulse, rename the broken executable and rename the backup to Pulse.exe. Updates replace only the executable. Download a new ZIP for matching documentation and checksum files.

## Building

Use Go 1.24.4 or newer. On x64 Windows with .NET Framework 4.8, first run `./sensor/build.ps1` in PowerShell to build and test the helper from the pinned upstream archive. Then run these commands from the repository root in Git Bash.

```sh
go run ./internal/branding
go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o Pulse.exe .
```

The release workflow runs on main when VERSION changes. Update RELEASE.md in the same commit. On both platforms use major.minor.patch with a single minor digit. For a feature release after x.9, increment the major number and reset the rest to zero (3.9.2 → 4.0.0). Fixes increment only the patch number. Keep old tags for compatibility. Windows moved from 1.22.0 to 3.2.0. Mac keeps its mac-v prefix and -beta.N suffix. A release requires passing tests and Windows vet/build checks. The tests use synthetic readings and temporary files. Verify hardware and the update cycle on Windows.


### iPhone widgets

Add Pulse snapshots to your iPhone Home Screen or Lock Screen using Scriptable.

1. Install Scriptable, then reopen your paired phone dashboard. If you have a widget from an older release, the widget script is separate. Repeat setup to use the latest layout.
2. Tap the FPS or Waiting for game card. Scroll down and expand iPhone widgets.
3. Tap Generate script, then Copy script. Keep the setup script private.
4. In Scriptable, tap +, paste, name the script Pulse and run it within five minutes. Save the script.
5. Add a Scriptable widget on your Home Screen (small or medium) or Lock Screen (rectangular recommended). Edit the widget and select Pulse.

Keep Tailscale connected and Pulse running on the PC. iOS decides when snapshots refresh. Open your dashboard for live readings. Lock Screen stats can be visible to others. Revoke widget in the same panel disconnects the widget without unpairing the dashboard.


### Mobile device switching

Switch between Windows PCs and Apple silicon Macs from one phone dashboard. Update all hosts to Windows 1.19 or Mac 1.3 or later and connect them to Tailscale.

1. Open Settings → Devices on Windows or Devices on Mac. Enable mobile on the additional computer and choose the existing dashboard option and create a device code. Leave the original dashboard paired.
2. In the original phone dashboard, tap Switch device → Add device. Enter a nickname, the additional computer’s Pulse URL and the six-digit Device code. You can copy the QR link using the iPhone Camera.
3. Tap Switch device and select a saved computer. Repeat for more devices. Edit lets you rename, reconnect or forget a device.

Only the selected computer is polled. Additional links share readings, hardware specs and Top apps. Tap CPU, GPU, Memory or Disk activity for the models and capacities reported by the selected computer. Scans and widget setup stay on the main dashboard. The phone stores each link in this dashboard. Choose Revoke device on the additional computer to withdraw access. Each computer accepts one extra viewing dashboard at a time.
