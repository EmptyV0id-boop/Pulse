#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
bash prepare.sh
cp ../storage.go storage.go
sed -i '/p := "\/" + strings.ToLower/a\    if strings.Contains(p, ".app/") {return "Apps"}; if strings.Contains(p,"/caches/"){return "Cache \\x26 temp"}' storage.go
sed -i 's/".vhd":/".vhd", ".dmg", ".pkg":/;s/".odt":/".odt", ".pages", ".key", ".numbers":/' storage.go
go mod verify
go test -buildvcs=false .
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go vet -buildvcs=false .
python3 package.py
python3 verify.py
sha256sum Pulse-Mac-arm64.zip > out/SHA256.txt
