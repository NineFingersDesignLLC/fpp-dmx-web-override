#!/bin/bash
set -euo pipefail

admin=()
if [[ $EUID != 0 ]]; then admin=(sudo); fi

unit=/etc/systemd/system/fpp-dmx-web-override.service
if [[ -f "$unit" ]]; then
    "${admin[@]}" systemctl disable --now fpp-dmx-web-override.service
    "${admin[@]}" rm -- "$unit"
    "${admin[@]}" systemctl daemon-reload
fi
"${admin[@]}" rm -f -- /usr/local/bin/dmx-web-override-bridge
