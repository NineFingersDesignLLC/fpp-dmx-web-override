#!/bin/bash
set -euo pipefail

plugin_dir="$(cd -- "$(dirname -- "$0")/.." && pwd)"
case "$(dpkg --print-architecture)" in
    arm64) binary=dmx-web-override-bridge-arm64 ;;
    armhf) binary=dmx-web-override-bridge-armv7 ;;
    *) printf 'This package supports arm64 and armhf FPP images.\n' >&2; exit 1 ;;
esac

admin=()
if [[ $EUID != 0 ]]; then admin=(sudo); fi

"${admin[@]}" install -d -m 0700 -o fpp -g fpp /home/fpp/media/config/plugin.fpp-dmx-web-override
"${admin[@]}" install -m 0755 "$plugin_dir/bin/$binary" /usr/local/bin/dmx-web-override-bridge
"${admin[@]}" install -m 0644 "$plugin_dir/scripts/fpp-dmx-web-override.service" /etc/systemd/system/
"${admin[@]}" systemctl daemon-reload
"${admin[@]}" systemctl enable fpp-dmx-web-override.service
"${admin[@]}" systemctl restart fpp-dmx-web-override.service
