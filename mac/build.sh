#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export MACOSX_DEPLOYMENT_TARGET=14.0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
app="$tmp/Pulse.app/Contents"
mkdir -p "$app/MacOS" "$app/Resources"
for arch in arm64 x86_64; do
  clang -arch "$arch" -fobjc-arc -c Reader.m -o "$tmp/Reader-$arch.o"
  swiftc -target "$arch-apple-macosx14.0" -swift-version 5 -O -import-objc-header Reader.h Monitor.swift Storage.swift StorageMap.swift Pulse.swift "$tmp/Reader-$arch.o" -framework IOKit -o "$tmp/Pulse-$arch"
done
lipo -create "$tmp/Pulse-arm64" "$tmp/Pulse-x86_64" -output "$app/MacOS/Pulse"
lipo -verify_arch arm64 x86_64 "$app/MacOS/Pulse"
swiftc Icon.swift -o "$tmp/icon"
(cd "$tmp" && ./icon && iconutil -c icns Pulse.iconset -o "$app/Resources/Pulse.icns")
cat > "$app/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Pulse</string>
<key>CFBundleIdentifier</key><string>io.github.emptyv0id-boop.pulse</string>
<key>CFBundleExecutable</key><string>Pulse</string>
<key>CFBundleIconFile</key><string>Pulse.icns</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>2</string>
<key>CFBundleShortVersionString</key><string>1.0.0</string>
<key>LSMinimumSystemVersion</key><string>14.0</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSDocumentsFolderUsageDescription</key><string>Read file sizes for the storage map you requested.</string>
<key>NSDownloadsFolderUsageDescription</key><string>Read file sizes for the storage map you requested.</string>
<key>NSDesktopFolderUsageDescription</key><string>Read file sizes for the storage map you requested.</string>
</dict></plist>
PLIST
plutil -lint "$app/Info.plist"
codesign --force --sign - "$tmp/Pulse.app"
codesign --verify --strict "$tmp/Pulse.app"
ditto -c -k --keepParent "$tmp/Pulse.app" Pulse-Mac-Universal.zip
shasum -a 256 Pulse-Mac-Universal.zip > SHA256.txt
if [[ "${CI:-}" == true ]]; then
  "$app/MacOS/Pulse" &
  pid=$!
  sleep 5
  kill -0 "$pid"
  kill "$pid"
fi
