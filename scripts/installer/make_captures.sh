#!/usr/bin/env bash
# Captures de l'interface moderne (serveur de démo Linux + Chromium headless,
# temps réel via CDP). Indicatives : sous Windows, la police sera Segoe UI.
set -euo pipefail
cd "$(dirname "$0")"
TOOLCHAIN="$(cd ../toolchain && pwd)"
export GOCACHE="${GOCACHE:-$TOOLCHAIN/gocache}" GOFLAGS=-mod=mod GOPROXY=off
export CHROME="${CHROME:-$HOME/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome}"
"$TOOLCHAIN/go/bin/go" build -o /tmp/cabinet-installer-demo .
node make_captures.mjs
ls -lh captures/
