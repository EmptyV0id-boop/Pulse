# Pulse for Apple silicon · 1.5.0 beta 1

Already using Pulse? Choose **Updates → Check for updates → Install and restart**. For a new installation of 1.5.0, use the [1.5.0 disk image](#drag-and-drop-alternative) or [download Pulse.app as a ZIP](https://github.com/EmptyV0id-boop/Pulse/releases/download/mac-v1.5.0-beta.1/Pulse-Mac-arm64.zip) and drag the extracted app into Applications.

## Pulse Setup

The guided installer currently includes **1.4.5**. Use **Updates** after installation to get **1.5.0**.

[Download Pulse Setup for Apple silicon](https://github.com/EmptyV0id-boop/Pulse/releases/download/mac-v1.4.5-beta.1/Pulse-Setup-Mac-arm64.zip) · [ZIP checksum](https://github.com/EmptyV0id-boop/Pulse/releases/download/mac-v1.4.5-beta.1/Pulse-Setup-Mac-arm64.zip.sha256)

1. Unzip the download and open **Pulse Setup.app**.
2. Choose **All users** for `/Applications` or **Just me** for `~/Applications`. Choose **Just me** if you lack permission to write to the shared folder.
3. Select **Install Pulse**, then **Open Pulse**. The installer includes the app and works offline.

Setup leaves an existing Pulse.app in place. If you already have Pulse, use **Updates** inside the app. Both Setup and Pulse are ad hoc signed and lack Apple notarization.

## Drag-and-drop alternative

[Download Pulse-Setup-1.5.0-arm64.dmg](https://github.com/EmptyV0id-boop/Pulse/releases/download/mac-v1.5.0-beta.1/Pulse-Setup-1.5.0-arm64.dmg) · [DMG checksum](https://github.com/EmptyV0id-boop/Pulse/releases/download/mac-v1.5.0-beta.1/Pulse-Setup-1.5.0-arm64.dmg.sha256)

1. Open the disk image in Finder.
2. Drag **Pulse** onto the **Applications** folder in the installer window.
3. Eject the Pulse disk and open **Pulse** from Applications.

The updater uses its own separate Pulse-Mac-arm64.zip archive.

Requires an Apple silicon Mac and macOS 14 or later. No developer tools, separate browser or helper service required.

This build has an ad hoc signature. It has no Developer ID or Apple notarization. Review the source and checksum before opening. If macOS blocks the first launch, follow [Apple's guidance](https://support.apple.com/en-us/102445) only if you trust the app.

- Native Mac window with an embedded WebKit dashboard. Phone sharing is optional and off by default. Pulse makes read-only requests to Streamlabs Desktop on the local loopback address (127.0.0.1 port 28194). Selecting Updates contacts GitHub only when checking or downloading a release.
- CPU and GPU charts, estimated unified memory, thermal state, network and disk throughput. Missing driver counters show a dash.
- Top apps shows main processes by physical memory footprint. Quit asks for confirmation.
- Storage map reads file sizes in a folder you choose. The animated map shows logical file sizes, which can differ from space used on disk. Links are skipped and inaccessible files may be omitted.

The interface and archive are tested separately. Hardware readings and launch on physical Macs remain unverified. Game FPS, frame times and separate VRAM readings are unavailable. Streamlabs output FPS measures the stream or recording.

## New in 1.5.0

- Choose **Settings → Display → Compact view** to shorten the charts and reduce spacing. The preference stays on this Mac.
- Press **Space** on the dashboard to pause or resume. CPU and GPU load graphs show their average and peak over up to 60 recent samples. Top apps keeps focus on the same app as its position changes.
- After updating, reopen the phone dashboard while connected. Tap a card and drag across the graph to inspect a reading. Tap **Back to live** to return to the latest sample. If a second computer loses its pairing, choose **Reconnect** and enter a new device code.

## New in 1.4.5

The Settings gear matches the toolbar height. In Devices, choose **Replace paired phone** only when you want to disconnect the current phone. Choose **Add Mac to existing dashboard** to switch between computers from the same phone.

## New in 1.4.4

Click the gear, choose **Pulse → Settings…** or press **⌘,** to manage startup and menu bar monitoring. Devices now opens directly to phone pairing and sharing.

## New in 1.4.3

Devices has separate Mobile and Background tabs. Storage scans and connection settings expand on demand. Existing pairings are preserved.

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
- Already have a phone dashboard? Update its host to Windows 1.19 or Mac 1.3 and reopen the dashboard. On the Mac select **Devices → Add Mac to existing dashboard → Get device code**. On the phone tap **Switch device → Add device** and enter a nickname, the Mac’s Pulse address and the code. This grants read-only access to an additional dashboard. **Additional dashboard → Revoke access** removes that link.
- For a new primary dashboard, choose **Pair a phone**, scan the QR code, add the page to your Home Screen, then choose **Get phone code** on the Mac and enter the code on your phone. This replaces any previous primary pairing. The Mac dashboard shows battery, cooling, core loads, unified memory, network, disk and Streamlabs readings as available. A directly paired phone can also set up the optional Scriptable widget.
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

[Build from source and view technical notes](macportable/README.md)
