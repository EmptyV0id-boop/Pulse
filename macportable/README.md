# Pulse for Apple silicon · 1.5.0 beta 3

Network history labels distinguish Mbps from MB/s in the tiles and chart title. Storage map shows folder paths relative to the selected scan root, keeps sizes aligned, and shows full paths on hover. Readings and CSV headers are unchanged.

Hardware history keeps **Done** visible while you scroll. Click or drag the chart, then use the arrow keys to inspect readings. Page Up/Down move ten samples; Home/End select the endpoints. Improved history hints and storage map keyboard selection.

Choose **Compact view** in Settings for a denser dashboard. Press **Space** to pause or resume readings. The CPU and GPU charts now show recent averages and peaks. Top apps keeps keyboard focus on the same app when the list changes.

On your phone, drag through a detail chart to inspect readings at a moment in time. Return to live readings when ready. Reopen your dashboard while connected to load the update.

Download **Pulse-Mac-arm64.zip**, extract it and drag **Pulse.app** into Applications. Requires an Apple silicon Mac and macOS 14 or later. No developer tools, separate browser or helper service required.

This build has an ad hoc signature. It has no Developer ID or Apple notarization. Review the source and checksum before opening. If macOS blocks the first launch, follow [Apple's guidance](https://support.apple.com/en-us/102445) only if you trust the app.

- Native Mac window with an embedded WebKit dashboard. Phone sharing is optional and off by default. Pulse makes read-only requests to Streamlabs Desktop on the local loopback address (127.0.0.1 port 28194). Selecting Updates contacts GitHub only when checking or downloading a release.
- CPU and GPU charts, estimated unified memory, thermal state, network and disk throughput. Missing driver counters show a dash.
- Top apps shows main processes by physical memory footprint. Quit asks for confirmation.
- Storage map reads file sizes in a folder you choose. The animated map shows logical file sizes, which can differ from space used on disk. Links are skipped and inaccessible files may be omitted.

The interface and archive are tested separately. Hardware readings and launch on physical Macs remain unverified. Game FPS, frame times and separate VRAM readings are unavailable. Streamlabs output FPS measures the stream or recording.

## Review preview: Compare periods

In Hardware history, choose **Compare periods** to hold the selected moment and compare the 15 seconds ending there with the previous 15 seconds. See sample averages, coverage counts and the largest measured change in CPU, GPU or memory use. Each metric needs eight distinct timestamped readings per period without gaps over four seconds. Missing or stale readings stay unavailable; the comparison does not diagnose a cause. GPU and source timestamps are approximate. Temperature, game and stream signals are excluded for now. Choose Latest or close the dialog to clear the comparison. No report is saved automatically.

Choose **Save report** to save a local text file using the Mac save dialog with the same comparison, UTC period boundaries, the held chart moment, reading counts, longest gaps and eligible timestamped samples (including samples from periods with too little coverage for an average). No extra readings are collected and the report is not uploaded. Reports contain numeric metrics and timestamps, not app names or folder paths.

The summary ranks only CPU, GPU and memory averages with enough readings in both periods, and states how many are comparable. The table shows coverage gaps. On Mac, GPU and other readings share an approximate collector timestamp, not independently verified sensor times. Reports also list the collector and chart observation times for each eligible reading. Averages are unweighted and depend on the held history window; the timestamps cannot prove sensor freshness. Network and disk values are average sampled rates, not totals.

## New in 1.4.2

Hardware headings return to their full names when the phone unfolds and space allows. Pulse checks the space in each card again after resizing, reopening or rotating, even when the underlying readings stay the same. Reopen the mobile dashboard with the host online once to load the fix.

## New in 1.4.1

The Mac app and phone dashboard use the actual chip name in place of the CPU and GPU headings. Icons distinguish the two parts of the chip. Unified memory shows its capacity. A single disk shows its model when available, and multiple disks show a count because their readings are combined. Reopen the phone dashboard with the host online to refresh it.

## New in 1.4.0

The mobile dashboard now shows hardware details when you tap CPU, GPU, Memory or Disk activity. On Apple silicon, Pulse shares the chip model, active core count, unified memory capacity and drive models reported by macOS with paired and linked dashboards. To see PC hardware on a Mac-hosted dashboard, update Windows Pulse to 1.20 or later and reopen the phone page.

## New in 1.3.2

The phone dashboard now keeps the same top edge while reconnecting, showing the pairing form or reading live stats. On unfolded landscape screens with a wide side status strip, Pulse clears leftover top spacing while keeping the side reserved. Reopen the phone dashboard with the host online to refresh the saved page.

## New in 1.3.1

Open **Settings → Open at login** to enable menu-bar monitoring at sign-in. Approve Pulse in Login Items if prompted. With both settings on, every launch starts quietly. Use **Pulse → Show Pulse** in the menu bar to open the dashboard. Closing the window keeps sampling even with mobile sharing off. Choose **Quit Pulse** to stop until the next launch. Turn off **Open at login** to prevent future automatic starts.

## New in 1.3.0

- Open **Settings** to turn on **Keep running in the menu bar**. Close the window to continue serving readings while your Mac is awake. Use the Pulse menu to show the dashboard or quit. **Open at login** may require approval under System Settings → General → Login Items.
- Top apps now includes Mac app icons. Paired viewers can see app names, icons and memory usage. Quitting apps remains a desktop action.
- Connect your Mac and phone to Tailscale. Select **Devices → Enable mobile** and follow any Serve approval prompt. Pulse uses private HTTPS on port 8443. The Mac’s Tailscale DNS name may appear in public certificate logs.
- Already have a phone dashboard? Update its host to Windows 1.19 or Mac 1.3 and reopen the dashboard. On the Mac select **Add Mac to existing dashboard → Get device code**. On the phone tap **Switch device → Add device** and enter a nickname, the Mac’s Pulse address and the code. This grants read-only access to an additional dashboard. **Revoke access** removes that link.
- For a new primary dashboard, scan the QR code, add the page to your Home Screen, then choose **Get phone code** on your Mac and enter it on the phone. This replaces any previous primary pairing. The Mac dashboard shows battery, cooling, core loads, unified memory, network, disk and Streamlabs readings as available. A directly paired phone can also set up the optional Scriptable widget.
- **Choose folder** lets your directly paired phone request scans and see folder names and sizes within your selection. Access ends when you stop sharing, change pairing or quit. **Disable & unpair** turns off mobile access.

## New in 1.2.1

The title bar now matches the dashboard. The native window controls and drag area stay above scrolling content.

## New in 1.2

- Open **Details** on a card for 1, 5 or 15 minutes of history. Choose a metric, drag across the graph or use **Go to peak**. Switching cards keeps the same moment while monitoring continues. **Set baseline** compares a sample with another moment. **Latest** returns to live data. Closing Details clears the baseline.
- CPU adds a per-core grid and user and system load. GPU adds renderer and tiler utilization when supported. Memory tracks compressed, wired and swap usage. Battery and cooling add charge, power flow, temperatures and fan histories.
- Network shows per-interface rates and observed transfer totals. Disk activity adds operations per second and average operation times where supported. Totals can miss traffic during pauses, counter resets or sleep.
- The Streamlabs Desktop card appears if the local API responds. Select a skipped or dropped frame event to inspect the surrounding readings. Availability depends on the installed Streamlabs version.
- Choose **Runs** for a 30, 60 or 120 second capture. Compare equal-length runs, inspect their charts or export a CSV. Keep Pulse open and visible while recording. Pausing or a long sampling gap interrupts capture. Up to six runs are held in memory until you quit.
- **Export CSV** opens the Mac save panel. Chart exports cover the selected card and visible window. Run exports include metrics across cards. Times use UTC. No app names or folder paths are exported.

## Build

On Linux with Go 1.24.4, Python 3 with Pillow, zip tools and rcodesign 0.29.0 on PATH, run `bash macportable/build.sh` at the repository root. This Apple silicon build uses AppKit, WebKit, Go and purego. The separate SwiftUI implementation lives under mac/.

## New in 1.1

- Battery charge, cycle count, estimated health (full charge versus design capacity), temperature and power going into or out of the battery. The health estimate can differ from System Settings. Battery watts exclude power going directly to the computer.
- CPU and GPU temperatures average available chip sensors. Peak values track the highest sampled average since launch. Fan speeds are read-only. Sensor availability varies by model and macOS version. Zero RPM is distinct from a missing reading. Low Power Mode appears when active.
- Use Updates → Check for updates to find later Apple silicon betas. The app checks the GitHub release digest, validates the bundle layout and asks macOS to verify its signature and identifier. These checks rely on the Pulse GitHub repository and do not provide Apple notarization. Installation needs a writable Applications folder and your confirmation. Active scans end on restart. An older build without Updates needs a manual install.
