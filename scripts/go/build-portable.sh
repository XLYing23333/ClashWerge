#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/package-common.sh" "$@"
name="clashwerge_${version}_linux_${arch}"
extract_dir="ClashWerge"
package="build/portable-$arch/$extract_dir"
rm -rf "build/portable-$arch"
mkdir -p "$package/lib" "$package/geodata" "$package/examples" "$package/licenses"
install -m 755 "build/bin-$arch/clashwerge" "$package/clashwerge"
gzip -dc "build/assets/$asset" > "$package/lib/mihomo"
chmod 755 "$package/lib/mihomo"
install -m 644 vendor/geodata/geoip.metadb vendor/geodata/geosite.dat "$package/geodata/"
install -m 644 examples/direct.txt examples/global_script.js "$package/examples/"
install -m 644 LICENSE README.md README-CN.md "$package/"
install -m 644 packaging/assets.sha256 "$package/"
# Include dependency notices shared with the deb.
if [[ -d build/deb-$arch/usr/share/doc/clashwerge/licenses ]]; then
  cp -a "build/deb-$arch/usr/share/doc/clashwerge/licenses/." "$package/licenses/"
else
  go list -mod=readonly -m -f '{{.Path}}|{{.Dir}}' all | while IFS='|' read -r module directory; do
    [[ -n "$directory" ]] || continue
    name=${module//\//_}
    for license in LICENSE LICENSE.md LICENSE.txt COPYING; do
      if [[ -f "$directory/$license" ]]; then install -m 644 "$directory/$license" "$package/licenses/$name.txt"; break; fi
    done
  done
fi
cat > "$package/START.txt" <<'START'
ClashWerge Portable (User Mode — No sudo Required)
======================================================
1. Initialize user command (`clashwerge` + `clashtx` alias), shell rc (~/.bashrc, ~/.zshrc/.zshenv), and default LAN+CN / AI rules:
   ./clashwerge init
   source ~/.bashrc   # or: source ~/.zshrc

2. Launch full-screen bilingual TUI:
   clashwerge

3. Optional CLI commands:
   clashwerge subscriptions add NAME URL
   clashwerge subscriptions activate NAME
   clashwerge start
   clashwerge check-ai

User data defaults to ~/.clashwerge. Use --home PATH for an isolated instance.
Only TUN mode (sudo clashwerge mode tun) requires root.
See README.md or README-CN.md for full documentation.
START
tar --sort=name --mtime="@${SOURCE_DATE_EPOCH:-0}" --owner=0 --group=0 --numeric-owner -czf "dist/$name.tar.gz" -C "build/portable-$arch" "$extract_dir"
