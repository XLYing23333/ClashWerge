#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/package-common.sh" "$@"
pkg="build/deb-$arch"
rm -rf "$pkg"
mkdir -p "$pkg/DEBIAN" "$pkg/usr/bin" "$pkg/usr/lib/clashwerge" "$pkg/usr/lib/systemd/system" "$pkg/usr/share/clashwerge/geodata" "$pkg/usr/share/doc/clashwerge"
install -m 755 "build/bin-$arch/clashwerge" "$pkg/usr/bin/clashwerge"
gzip -dc "build/assets/$asset" > "$pkg/usr/lib/clashwerge/mihomo"
chmod 755 "$pkg/usr/lib/clashwerge/mihomo"
install -m 644 vendor/geodata/geoip.metadb vendor/geodata/geosite.dat "$pkg/usr/share/clashwerge/geodata/"
install -m 644 packaging/clashwerge-core@.service "$pkg/usr/lib/systemd/system/"
install -m 644 examples/global_script.js examples/direct.txt "$pkg/usr/share/clashwerge/"
install -m 644 LICENSE "$pkg/usr/share/doc/clashwerge/copyright"
install -m 644 README.md README-CN.md "$pkg/usr/share/doc/clashwerge/"
for script in postinst prerm postrm; do install -m 755 "packaging/$script" "$pkg/DEBIAN/$script"; done
mkdir -p "$pkg/usr/share/doc/clashwerge/licenses"
go list -mod=readonly -m -f '{{.Path}}|{{.Dir}}' all | while IFS='|' read -r module directory; do
  [[ -n "$directory" ]] || continue
  name=${module//\//_}
  for license in LICENSE LICENSE.md LICENSE.txt COPYING; do
    if [[ -f "$directory/$license" ]]; then
      install -m 644 "$directory/$license" "$pkg/usr/share/doc/clashwerge/licenses/$name.txt"
      break
    fi
  done
done
install -m 644 packaging/assets.sha256 "$pkg/usr/share/doc/clashwerge/"
size=$(du -sk "$pkg/usr" | cut -f1)
cat > "$pkg/DEBIAN/control" <<CONTROL
Package: clashwerge
Version: $version
Section: net
Priority: optional
Architecture: $arch
Maintainer: ClashWerge maintainers <maintainers@clashwerge.invalid>
Installed-Size: $size
Depends: ca-certificates, util-linux
Recommends: systemd
Homepage: https://github.com/XLYing23333/ClashWerge
Description: Terminal and Web manager for Mihomo
 Includes the Mihomo core and geodata. No additional language runtime needed.
 Supports private per-user data, system proxy, TUN and optional systemd autostart.
CONTROL
find "$pkg" -exec touch -h -d "@${SOURCE_DATE_EPOCH:-0}" {} +
DPKG_DEB_THREADS_MAX=1 dpkg-deb --root-owner-group -Zxz -z6 --build "$pkg" "dist/clashwerge_${version}_${arch}.deb"
