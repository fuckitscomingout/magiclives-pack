#!/bin/bash
# Builds FleshCraft Setup for Windows (x64) and macOS (Apple Silicon + Intel) into dist/.
# Needs Go, go-winres (github.com/tc-hib/go-winres) and rcodesign (apple-codesign) on PATH.
#   ./build.sh            build
#   go test ./...         logic tests
set -euo pipefail
cd "$(dirname "$0")"
VER=$(grep -oE 'launcherVersion *= *"[0-9.]+"' main.go | grep -oE '[0-9.]+')
OUT=dist
rm -rf "$OUT" && mkdir -p "$OUT"
export CGO_ENABLED=0
FLAGS="-trimpath -buildvcs=false"

# Windows: icon, manifest and version info come from winres/winres.json
sed -i -E "s/\"(file_version|product_version)\": \"[0-9.]+\"/\"\1\": \"$VER.0\"/; s/\"(FileVersion|ProductVersion)\": \"[0-9.]+\"/\"\1\": \"$VER\"/" winres/winres.json
go-winres make --in winres/winres.json --arch amd64 --out rsrc
GOOS=windows GOARCH=amd64 go build $FLAGS -ldflags "-s -w -H windowsgui" -o "$OUT/FleshCraft-Setup.exe" .
rm -f rsrc_windows_amd64.syso

# macOS: one universal program inside "FleshCraft Setup.app", ad-hoc signed like before
GOOS=darwin GOARCH=arm64 go build $FLAGS -ldflags "-s -w" -o "$OUT/mac-arm64" .
GOOS=darwin GOARCH=amd64 go build $FLAGS -ldflags "-s -w" -o "$OUT/mac-amd64" .
APP="$OUT/FleshCraft Setup.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
python3 tools/lipo.py "$APP/Contents/MacOS/FleshCraft Setup" "$OUT/mac-arm64" "$OUT/mac-amd64"
chmod 755 "$APP/Contents/MacOS/FleshCraft Setup"
sed "s/@VER@/$VER/g" mac/Info.plist > "$APP/Contents/Info.plist"
cp assets/FleshCraft.icns "$APP/Contents/Resources/FleshCraft.icns"
rcodesign sign "$APP" >/dev/null
(cd "$OUT" && python3 ../tools/zipapp.py FleshCraft-Setup-Mac.zip "FleshCraft Setup.app")
rm -f "$OUT/mac-arm64" "$OUT/mac-amd64"
ls -l "$OUT"
