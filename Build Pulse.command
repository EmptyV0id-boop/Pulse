#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ "$(uname -s)" != Darwin ]]; then echo "Run this on a Mac."; exit 1; fi
if ! xcode-select -p >/dev/null 2>&1; then
    echo "Install Apple's Command Line Tools from the system prompt, then run Build Pulse again."
    xcode-select --install
    exit 0
fi
if [[ "$(xcrun --sdk macosx --show-sdk-version | cut -d. -f1)" -lt 14 ]]; then
    echo "Update Apple's developer tools to the macOS 14 SDK or newer."
    exit 1
fi
echo "Checking Pulse hardware and storage code…"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(
    cd mac
    export MACOSX_DEPLOYMENT_TARGET=14.0
    clang -fobjc-arc -framework Foundation -framework IOKit -DPULSE_TEST Reader.m -o "$tmp/test"
    "$tmp/test"
    clang -fobjc-arc -c Reader.m -o "$tmp/Reader.o"
    swiftc -swift-version 5 -import-objc-header Reader.h Monitor.swift Storage.swift Tests.swift "$tmp/Reader.o" -framework IOKit -o "$tmp/checks"
    "$tmp/checks"
)
echo "Building Pulse for Mac…"
bash mac/build.sh
out=$(mktemp -d "$PWD/Pulse-Build-XXXXXX")
ditto -x -k mac/Pulse-Mac-Universal.zip "$out"
codesign --verify --strict "$out/Pulse.app"
echo "Drag the selected Pulse.app to Applications, then open it."
open -R "$out/Pulse.app"
