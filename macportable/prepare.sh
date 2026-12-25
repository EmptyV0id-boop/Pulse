#!/bin/bash
set -eu
cd "$(dirname "$0")"
(cd .. && go run ./internal/branding)
for f in mobile.go viewer.go widget.go phone_transport.go widget.js phone.html phone-worker.js brand.png mobile-180.png mobile-512.png viewer_test.go widget_test.go; do
 cp "../$f" "$f"
done
