#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

VERSION="$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')"
if [ -d "$ROOT_DIR/../../packages" ]; then
  OUT_DIR="$(cd "$ROOT_DIR/../../packages" && pwd)"
else
  OUT_DIR="$ROOT_DIR/dist/linux-amd64"
fi

rm -rf "$ROOT_DIR/dist"
go tool mygo build -o dist -platform linux/amd64

RAW_DEB="$ROOT_DIR/dist/linux-amd64/raagnix_${VERSION}_amd64.deb"
PKG_DIR="$(mktemp -d)"
trap 'rm -rf "$PKG_DIR" "$ROOT_DIR/dist"' EXIT

dpkg-deb --raw-extract "$RAW_DEB" "$PKG_DIR"
chmod 0755 "$PKG_DIR/DEBIAN"

cat <<'EOF' > "$PKG_DIR/usr/share/applications/raagnix.desktop"
[Desktop Entry]
Name=Raagnix
Comment=A lightweight desktop music player for YouTube Music & Local Audio
Exec=/opt/raagnix/raagnix %U
Icon=raagnix
Terminal=false
Type=Application
Categories=AudioVideo;Audio;Music;Player;
StartupWMClass=raagnix
MimeType=x-scheme-handler/raagnix;audio/mpeg;audio/mp3;audio/ogg;audio/opus;audio/flac;audio/wav;audio/x-wav;audio/aac;audio/mp4;audio/m4a;audio/x-m4a;audio/webm;audio/x-matroska;audio/x-ms-wma;audio/x-vorbis+ogg;
EOF
chmod 0644 "$PKG_DIR/usr/share/applications/raagnix.desktop"

cat <<'EOF' > "$PKG_DIR/DEBIAN/postinst"
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi
python3 - << 'PYEOF' >/dev/null 2>&1 || true
import configparser, glob, os

audio_mimes = [
    "audio/mpeg", "audio/mp3", "audio/ogg", "audio/opus", "audio/flac",
    "audio/wav", "audio/x-wav", "audio/aac", "audio/mp4", "audio/m4a",
    "audio/x-m4a", "audio/webm", "audio/x-matroska", "audio/x-ms-wma",
    "audio/x-vorbis+ogg",
]
targets = ["/etc/xdg/mimeapps.list"] + glob.glob("/home/*/.config/mimeapps.list")
for path in targets:
    try:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        cp = configparser.ConfigParser(interpolation=None)
        cp.optionxform = str
        if os.path.exists(path):
            cp.read(path)
        if not cp.has_section("Default Applications"):
            cp.add_section("Default Applications")
        for m in audio_mimes:
            cp.set("Default Applications", m, "raagnix.desktop;")
        with open(path, "w") as f:
            cp.write(f, space_around_delimiters=False)
    except Exception:
        pass
PYEOF
exit 0
EOF
chmod 0755 "$PKG_DIR/DEBIAN/postinst"

cat <<'EOF' > "$PKG_DIR/DEBIAN/postrm"
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
exit 0
EOF
chmod 0755 "$PKG_DIR/DEBIAN/postrm"

mkdir -p "$OUT_DIR"
rm -f "$OUT_DIR"/raagnix_*.deb
DEB_PATH="$OUT_DIR/raagnix_${VERSION}_amd64.deb"
dpkg-deb --root-owner-group -Zxz --build "$PKG_DIR" "$DEB_PATH"
echo "Built: $DEB_PATH"
