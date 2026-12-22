#!/usr/bin/env bash
set -euo pipefail

dir="${1:?usage: fix-linux-desktop.sh BUILD_DIR}"
desktop="$dir/raagnix.desktop"
[[ -f "$desktop" ]] || { echo "missing desktop entry: $desktop" >&2; exit 1; }

python3 - "$desktop" <<'PY'
from pathlib import Path
import sys

path = Path(sys.argv[1])
lines = path.read_text().splitlines()
out = []
have_notify = False
have_class = False
for line in lines:
    if line.startswith("Icon="):
        line = "Icon=/opt/raagnix/icon.png"
    if line.startswith("StartupWMClass="):
        line = "StartupWMClass=Raagnix"
        have_class = True
    if line.startswith("StartupNotify="):
        line = "StartupNotify=true"
        have_notify = True
    out.append(line)
if not have_class:
    out.append("StartupWMClass=Raagnix")
if not have_notify:
    out.append("StartupNotify=true")
path.write_text("\n".join(out) + "\n")
PY

shopt -s nullglob
packages=("$dir"/*.deb)
if [[ ${#packages[@]} -eq 0 ]]; then
    exit 0
fi
command -v dpkg-deb >/dev/null || { echo "dpkg-deb is required to update the Linux package" >&2; exit 1; }

for package in "${packages[@]}"; do
    tmp="$(mktemp -d)"
    dpkg-deb --raw-extract "$package" "$tmp/root"
    install -D -m 0644 "$desktop" "$tmp/root/usr/share/applications/raagnix.desktop"
    (
        cd "$tmp/root"
        python3 - <<'PY'
from pathlib import Path
import hashlib

p = Path("DEBIAN/md5sums")
if p.exists():
    entries = [line for line in p.read_text().splitlines() if not line.endswith("  usr/share/applications/raagnix.desktop")]
    digest = hashlib.md5(Path("usr/share/applications/raagnix.desktop").read_bytes()).hexdigest()
    entries.append(f"{digest}  usr/share/applications/raagnix.desktop")
    p.write_text("\n".join(entries) + "\n")
PY
    )
    dpkg-deb --root-owner-group --build "$tmp/root" "$tmp/fixed.deb"
    mv "$tmp/fixed.deb" "$package"
    rm -rf "$tmp"
done
