#!/bin/sh
# Build and package the AI Desk Keeper desktop app for the OS this runs on.
# Output goes to dist/. Used by CI; also works locally.
#   macOS:   AI-Desk-Keeper-<ver>-macos-universal.dmg (unsigned)
#   Linux:   ai-desk-keeper_<ver>_<arch>.deb and AI-Desk-Keeper-<ver>-linux-<arch>.tar.gz
#   Windows: AI-Desk-Keeper-<ver>-windows-<arch>-setup.exe and .zip (run from Git Bash / MSYS)
set -eu
VERSION="${VERSION:-0.2.0-dev}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"; WORK="$ROOT/dist/app-work"
rm -rf "$WORK"; mkdir -p "$DIST" "$WORK"
LDFLAGS="-s -w -X main.version=$VERSION"
OS="$(uname -s)"
cd "$ROOT"

case "$OS" in
Darwin)
  export MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=1
  GOARCH=arm64 go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/app-arm64" ./cmd/deskkeeper-app
  GOARCH=amd64 go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/app-amd64" ./cmd/deskkeeper-app
  APP="$WORK/AI Desk Keeper.app"
  mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
  lipo -create -output "$APP/Contents/MacOS/AI Desk Keeper" "$WORK/app-arm64" "$WORK/app-amd64"
  ICONSET="$WORK/appicon.iconset"; mkdir -p "$ICONSET"
  for s in 16 32 128 256 512; do
    sips -z $s $s build/icon/appicon.png --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
    d=$((s*2)); sips -z $d $d build/icon/appicon.png --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
  done
  iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/appicon.icns"
  cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>AI Desk Keeper</string>
  <key>CFBundleDisplayName</key><string>AI Desk Keeper</string>
  <key>CFBundleIdentifier</key><string>dev.deskkeeper.app</string>
  <key>CFBundleExecutable</key><string>AI Desk Keeper</string>
  <key>CFBundleIconFile</key><string>appicon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppleEventsUsageDescription</key><string>Opens Terminal so you can sign in to an AI CLI or trust a folder.</string>
</dict></plist>
PLIST
  codesign --force --deep -s - "$APP"
  STAGE="$WORK/dmg"; mkdir -p "$STAGE"; cp -R "$APP" "$STAGE/"; ln -s /Applications "$STAGE/Applications"
  OUT="$DIST/AI-Desk-Keeper-$VERSION-macos-universal.dmg"; rm -f "$OUT"
  hdiutil create -quiet -volname "AI Desk Keeper" -srcfolder "$STAGE" -ov -format UDZO "$OUT"
  echo "built $OUT"
  ;;
Linux)
  ARCH="$(go env GOARCH)"
  CGO_ENABLED=1 go build -tags gtk3 -trimpath -ldflags "$LDFLAGS" -o "$WORK/deskkeeper-app" ./cmd/deskkeeper-app
  CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/deskkeeper" ./cmd/deskkeeper
  PKG="$WORK/deb"
  mkdir -p "$PKG/DEBIAN" "$PKG/usr/bin" "$PKG/usr/share/applications" "$PKG/usr/share/icons/hicolor/256x256/apps"
  install -m 755 "$WORK/deskkeeper-app" "$WORK/deskkeeper" "$PKG/usr/bin/"
  python3 - "$PKG/usr/share/icons/hicolor/256x256/apps/ai-desk-keeper.png" <<'PY' 2>/dev/null || cp build/icon/appicon.png "$PKG/usr/share/icons/hicolor/256x256/apps/ai-desk-keeper.png"
import sys
from PIL import Image
Image.open("build/icon/appicon.png").resize((256, 256)).save(sys.argv[1])
PY
  cat > "$PKG/usr/share/applications/ai-desk-keeper.desktop" <<DESK
[Desktop Entry]
Type=Application
Name=AI Desk Keeper
Comment=Keep AI coding agents reachable from your phone
Exec=deskkeeper-app
Icon=ai-desk-keeper
Categories=Development;Utility;
Terminal=false
StartupWMClass=deskkeeper-app
DESK
  DEBVER="$(echo "$VERSION" | sed 's/-/~/g')"
  cat > "$PKG/DEBIAN/control" <<CTRL
Package: ai-desk-keeper
Version: $DEBVER
Section: devel
Priority: optional
Architecture: $ARCH
Depends: libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0
Maintainer: AI Desk Keeper <noreply@users.noreply.github.com>
Homepage: https://github.com/lets2009/ai-desk-keeper
Description: Keep AI coding agents' Remote Control hosts running
 Desktop app and command (deskkeeper) that start, watch and restart the
 Remote Control hosts of Claude Code, Copilot CLI and Antigravity CLI.
CTRL
  dpkg-deb --root-owner-group --build "$PKG" "$DIST/ai-desk-keeper_${VERSION}_${ARCH}.deb"
  tar -C "$WORK" -czf "$DIST/AI-Desk-Keeper-$VERSION-linux-$ARCH.tar.gz" deskkeeper-app deskkeeper
  echo "built deb and tar.gz"
  ;;
MINGW*|MSYS*|CYGWIN*|Windows_NT)
  ARCH="$(go env GOARCH)"
  (cd cmd/deskkeeper-app && go run github.com/tc-hib/go-winres@v0.3.3 simply --icon ../../build/icon/appicon.png --manifest gui --product-name "AI Desk Keeper" --file-description "AI Desk Keeper")
  go build -trimpath -ldflags "$LDFLAGS -H windowsgui" -o "$WORK/AIDeskKeeper.exe" ./cmd/deskkeeper-app
  rm -f cmd/deskkeeper-app/rsrc_windows_*.syso
  CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/deskkeeper.exe" ./cmd/deskkeeper
  (cd "$WORK" && 7z a -tzip "$DIST/AI-Desk-Keeper-$VERSION-windows-$ARCH.zip" AIDeskKeeper.exe deskkeeper.exe >/dev/null)
  MAKENSIS="$(command -v makensis || true)"
  [ -n "$MAKENSIS" ] || for p in "/c/Program Files (x86)/NSIS/makensis.exe" "/c/Program Files/NSIS/makensis.exe"; do [ -x "$p" ] && MAKENSIS="$p"; done
  if [ -z "$MAKENSIS" ]; then choco install nsis -y --no-progress >/dev/null; MAKENSIS="/c/Program Files (x86)/NSIS/makensis.exe"; fi
  WIN() { cygpath -w "$1"; }
  "$MAKENSIS" -V2 -DVERSION="$VERSION" -DARCH="$ARCH" -DSRC="$(WIN "$WORK")" \
    -DOUT="$(WIN "$DIST/AI-Desk-Keeper-$VERSION-windows-$ARCH-setup.exe")" \
    -DICON="$(WIN "$ROOT/build/icon/appicon.ico")" "$(WIN "$ROOT/build/windows/installer.nsi")"
  echo "built windows zip and installer"
  ;;
*) echo "unsupported OS $OS" >&2; exit 1 ;;
esac
rm -rf "$WORK"
