# Pulse for Apple silicon · 1.1 beta 1

Download **Pulse-Mac-arm64.zip**, extract it and drag **Pulse.app** into Applications. Requires an Apple silicon Mac and macOS 14 or later. No developer tools, separate browser or helper service required.

This build has an ad hoc signature. It has no Developer ID or Apple notarization. Review the source and checksum before opening. If macOS blocks the first launch, follow [Apple's guidance](https://support.apple.com/en-us/102445) only if you trust the app.

- Native Mac window with an embedded WebKit dashboard. No network server. Hardware data stays on your Mac. Selecting Updates contacts GitHub only when checking or downloading a release.
- CPU and GPU charts, estimated unified memory, thermal state, network and disk throughput. Missing driver counters show a dash.
- Top apps shows main processes by physical memory footprint. Quit asks for confirmation.
- Storage map reads file sizes in a folder you choose. The animated map shows logical file sizes, which can differ from space used on disk. Links are skipped and inaccessible files may be omitted.

The interface and archive are tested separately. Hardware readings and launch on physical Macs remain unverified. This beta has no Windows-specific sensors, game FPS or Streamlabs integration.

## Build

On Linux with Go 1.24.4, Python 3 with Pillow, zip tools and rcodesign 0.29.0 on PATH, run `bash macportable/build.sh` at the repository root. This Apple silicon build uses AppKit, WebKit, Go and purego. The separate SwiftUI implementation lives under mac/.

## New in 1.1

- Battery charge, cycle count, estimated health (full charge versus design capacity), temperature and power going into or out of the battery. The health estimate can differ from System Settings. Battery watts exclude power going directly to the computer.
- CPU and GPU temperatures average available chip sensors. Peak values track the highest sampled average since launch. Fan speeds are read-only. Sensor availability varies by model and macOS version. Zero RPM is distinct from a missing reading. Low Power Mode appears when active.
- Use Updates → Check for updates to find later Apple silicon betas. The app checks the GitHub release digest, validates the bundle layout and asks macOS to verify its signature and identifier. These checks rely on the Pulse GitHub repository and do not provide Apple notarization. Installation needs a writable Applications folder and your confirmation. Active scans end on restart. An older build without Updates needs a manual install.
