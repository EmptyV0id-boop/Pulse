# Pulse for Mac · 1.0 beta

Requires macOS 14 or newer on Apple silicon or Intel. Extract Pulse-Mac-Universal.zip and drag Pulse.app to Applications. This community build has a local ad hoc signature and no Apple notarization. Check the SHA-256 digest against the release before opening. To build directly from a reviewed checkout on a Mac with Xcode installed, run `bash mac/build.sh`.

- Use Compact view to reduce spacing and chart height. Press Space to pause or resume. The CPU and GPU cards show averages and peaks for up to 60 recent samples.
- See CPU and GPU load on fixed 0–100% charts, the active app, thermal state, estimated memory use, network throughput and disk activity. GPU and disk readings depend on driver counters. Network rates cover active en interfaces.
- Top apps lists up to eight accessible foreground-capable apps by main process footprint. Helper processes are excluded. Quit sends a normal quit request after confirmation.
- Choose a folder in Storage map. The read-only scan counts logical sizes by path, including hidden files. Shared files or APFS clones may count more than once. Unreadable paths, symbolic links and offline iCloud placeholders may be skipped. Select a category to filter and a folder to reveal it in Finder. Scanning continues if you close the sheet until you stop it or exit Pulse.
- Measurements stay in memory. Pulse requires no helper, account or administrator privileges. The Releases link opens GitHub. Updates are manual.

This beta does not include Windows game capture, FPS, benchmarks, sessions, Streamlabs integration, CPU temperature or watts, per-app GPU memory or the Windows updater.
