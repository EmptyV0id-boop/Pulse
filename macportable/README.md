# Pulse for Apple silicon · 1.0 beta 3

Download **Pulse-Mac-arm64.zip**, extract it and drag **Pulse.app** into Applications. Requires an Apple silicon Mac and macOS 14 or later. No developer tools, separate browser or helper service required.

This build has an ad hoc signature. It has no Developer ID or Apple notarization. Review the source and checksum before opening. If macOS blocks the first launch, follow [Apple's guidance](https://support.apple.com/en-us/102445) only if you trust the app.

- Native Mac window with an embedded WebKit dashboard. No network server. Data stays on your Mac.
- CPU and GPU charts, estimated unified memory, thermal state, network and disk throughput. Missing driver counters show a dash.
- Top apps shows main processes by physical memory footprint. Quit asks for confirmation.
- Storage map reads file sizes in a folder you choose. The animated map shows logical file sizes, which can differ from space used on disk. Links are skipped and inaccessible files may be omitted.

The interface and archive are tested separately. Hardware readings and launch on physical Macs remain unverified. This beta has manual updates and no Windows-specific sensors, game FPS or Streamlabs integration.

## Build

On Linux with Go 1.24.4, Python 3 with Pillow, zip tools and rcodesign 0.29.0 on PATH, run `bash macportable/build.sh` at the repository root. This Apple silicon build uses AppKit, WebKit, Go and purego. The separate SwiftUI implementation lives under mac/.
