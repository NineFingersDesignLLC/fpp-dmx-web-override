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
# Run the hardware check on installs and upgrades, never on page views.
if ! result=$("${admin[@]}" /usr/bin/python3 -I "$plugin_dir/scripts/setup_uart.py"); then
    result="Unable to run automatic UART setup. Check Python 3 and the install log."
fi
case "$result" in
    "UART3 enabled."*|*"Boot entry present."*) result="Reboot required. $result" ;;
esac
printf '%s\n' "$result"
report=$(mktemp)
trap 'rm -f -- "$report"' EXIT
printf '%s\n%s\n' "$(cat /proc/sys/kernel/random/boot_id)" "$result" > "$report"
"${admin[@]}" install -m 0644 -o root -g root "$report" /var/lib/fpp-dmx-web-override-setup.txt
"${admin[@]}" systemctl daemon-reload
"${admin[@]}" systemctl enable fpp-dmx-web-override.service
"${admin[@]}" systemctl restart fpp-dmx-web-override.service
