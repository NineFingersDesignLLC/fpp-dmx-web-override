# DMX Web Override Bridge for Pi 4 / FPP

> **Hardware compatibility warning** — The current preview requires an external ESP32 gateway. It cannot drive the XLR modules connected directly to the Pi. Skip this build for a Pi-only installation.

## Pi-only FPP hardware requirement

The intended FPP version runs on the Raspberry Pi 4 with two M5Stack U183 modules. Receive show DMX on UART0, apply allowed web overrides locally and transmit DMX on UART3. Preserve show control outside the override. This version must require no external ESP32, gateway IP or ESP32 OTA key. See the [hardware wiring guide](https://github.com/NineFingersDesignLLC/Pi4-Dual-DMX-Enclosure/blob/main/Assembly_and_Wiring.md). Direct UART support is pending.

## Existing gateway preview

Preview 2 for Raspberry Pi OS and Falcon Player 10 on 32-bit ARMv7 or 64-bit ARM. The Pi runs the laptop bridge role for one Ethernet DMX gateway with firmware that supports the signed channel-mask protocol. Enter the same Worker URL, gateway IP, key, and channel ranges you use with the Windows bridge. Stop the Windows bridge for that gateway before starting the Pi bridge.

## Install on FPP 10

In FPP, enable the **Developer** UI level and open **Content Setup → Plugin Manager**. Add the plugin using the [install manifest URL](https://raw.githubusercontent.com/NineFingersDesignLLC/fpp-dmx-web-override/main/pluginInfo.json).

For a manual install, download the [repository ZIP](https://github.com/NineFingersDesignLLC/fpp-dmx-web-override/archive/refs/heads/main.zip). Extract it, rename the extracted folder to `fpp-dmx-web-override`, and copy it to `/home/fpp/media/plugins/`. Run the install hook:

```sh
cd /home/fpp/media/plugins/fpp-dmx-web-override
bash scripts/fpp_install.sh
```

After installation, refresh FPP and open **Status/Control → DMX Web Override Bridge**. Enter the gateway IPv4 address, HTTPS Worker URL, 64-character gateway key, and allowed DMX ranges, such as `154-160,172-180`. Click **Save bridge settings**. The background service reloads the configuration automatically. Leave the key field blank to keep the saved key for the same gateway.

The bridge normally follows scheduled FPP playlists. For a bench test, click **Start 15-minute test override** to run outside the schedule. Click **Return to show schedule** to end the test early. The override expires automatically.

## Update through FPP 10

For a Plugin Manager installation, open **Content Setup → Plugin Manager → Installed**. Open the **DMX Web Override Bridge** details and select **Check for Update**. Keep the dialog open and click **Update** when it appears. Older versions hide the shortcut on the card. Review any privacy changes before continuing.

Update between shows. The install hook restarts the bridge and keeps the saved gateway settings. Refresh FPP when it finishes. No SSH or ESP32 firmware update is needed for this change.

The gateway should report a successful signed connection when the scheduled playlist begins. From your phone, take control and move a configured DMX control inside an allowed range. Test Release and confirm the fixture returns to show control. Channels outside the configured ranges stay under the show source.

The uninstall hook stops and removes the service and executable. The settings file is retained for a reinstall. Remove it manually if you intend to erase the saved gateway key.

## Installer privileges and privacy

FPP displays its developer warning for URL installs. The install hook uses elevated privileges to install the executable and enable a systemd service. The running service uses the `fpp` account.

The bridge reads local FPP scheduler status. During scheduled playback it sends HTTPS control-state requests to your configured Worker and signed override or release packets to your configured Ethernet gateway. The gateway key stays in the owner-only settings file on the Pi. The bridge opens no inbound listener and sends no analytics. Diagnostics go to the local system journal.

Review the [install hook](scripts/fpp_install.sh), [service definition](scripts/fpp-dmx-web-override.service), or [privacy disclosure](pluginInfo.json).

## Standalone Pi OS

Run the binary matching `dpkg --print-architecture` as your normal user. Use `dmx-web-override-bridge-arm64` for `arm64` or `dmx-web-override-bridge-armv7` for `armhf`.

```sh
./bin/dmx-web-override-bridge-arm64 setup
./bin/dmx-web-override-bridge-arm64 run
```

Set weekly hours and the show time zone under **Bridge schedule** in Cloudflare Admin. The bridge checks for schedule edits every 15 minutes and uses the downloaded hours to start and stop locally. If scheduling is disabled in Admin, it runs continuously. Use Ctrl+C to stop the bridge and release the gateway. Standalone settings default to `~/.config/dmx-web-override/bridge.json`.

## Scope

The preview provides an FPP settings page, a standalone setup prompt, one gateway per bridge process, FPP-scheduled playback or Cloudflare-managed weekly hours, channel filtering, and an FPP service and status menu page. It uses the existing Ethernet gateway for physical DMX output. Direct Raspberry Pi UART/XLR output is outside this preview.

## Related repositories

- [Cloudflare and gateway project](https://github.com/NineFingersDesignLLC/DMX-Control)
- [Windows bridge](https://github.com/NineFingersDesignLLC/dmx-web-override-windows)
