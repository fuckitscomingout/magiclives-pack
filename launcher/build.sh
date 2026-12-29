#!/bin/bash
# Builds the FleshCraft launcher into dist/: Windows (x64), macOS (Apple Silicon + Intel) and Linux (x64).
# Needs Go, Python 3, go-winres (github.com/tc-hib/go-winres) and rcodesign (apple-codesign) on PATH.
#   ./build.sh            build
#   go test ./...         tests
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
GOOS=windows GOARCH=amd64 go build $FLAGS -ldflags "-s -w -H windowsgui" -o "$OUT/FleshCraft-Launcher.exe" .
rm -f rsrc_windows_amd64.syso

# macOS: one universal program inside "FleshCraft Launcher.app", ad-hoc signed
NAME="FleshCraft Launcher"
GOOS=darwin GOARCH=arm64 go build $FLAGS -ldflags "-s -w" -o "$OUT/mac-arm64" .
GOOS=darwin GOARCH=amd64 go build $FLAGS -ldflags "-s -w" -o "$OUT/mac-amd64" .
APP="$OUT/$NAME.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
python3 tools/lipo.py "$APP/Contents/MacOS/$NAME" "$OUT/mac-arm64" "$OUT/mac-amd64"
chmod 755 "$APP/Contents/MacOS/$NAME"
sed "s/@VER@/$VER/g" mac/Info.plist > "$APP/Contents/Info.plist"
cp assets/FleshCraft.icns "$APP/Contents/Resources/FleshCraft.icns"
rcodesign sign "$APP" >/dev/null
(cd "$OUT" && python3 ../tools/zipapp.py FleshCraft-Launcher-Mac.zip "$NAME.app")
rm -f "$OUT/mac-arm64" "$OUT/mac-amd64"

GOOS=linux GOARCH=amd64 go build $FLAGS -ldflags "-s -w" -o "$OUT/FleshCraft-Launcher-Linux" .
(cd "$OUT" && sha256sum FleshCraft-Launcher.exe FleshCraft-Launcher-Mac.zip FleshCraft-Launcher-Linux | tee SHA256SUMS.txt)
