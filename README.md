# DMX Web Override · Pi 4 direct UART preview

[Build requirements and release checks for standalone Pi and FPP](BUILD_REQUIREMENTS.md)

Bench build for FPP 10 on Raspberry Pi 4 (armhf or arm64). Two M5Stack U183 modules handle the XLR connections. No ESP32, OTA key, Windows relay or separate gateway is used. Physical timing and FPP hardware installation still require verification.

## Pi setup

1. Follow the [assembly and wiring guide](https://github.com/NineFingersDesignLLC/Pi4-Dual-DMX-Enclosure/blob/main/Assembly_and_Wiring.md). Check your module revision. For show pass-through connect the show controller to IN (UART0 RX, GPIO15, header 10) and OUT (UART3 TX, GPIO4, header 7) to a test fixture.
2. If already installed, use **Plugin Manager → Installed → DMX Web Override Bridge → Check for Update → Update**. Otherwise use the Developer UI level once for **Content Setup → Plugin Manager** to install the unlisted plugin from this URL. Switch back to Basic afterward.

https://raw.githubusercontent.com/NineFingersDesignLLC/fpp-dmx-web-override/main/pluginInfo.json

3. Installation automatically checks for UART3 on Pi 4 Model B. Read the installation result. If enabled, reboot the **whole Pi** through FPP between shows. No SSH or manual boot edit is needed on a stock compatible setup. The installer never reboots automatically.
4. Refresh and open Status/Control → DMX Web Override Bridge. Verify the automatically selected UART0 input and UART3 output, leave Advanced settings collapsed for the shared development service and enter only the absolute DMX channel ranges visitors may control. Save. The service reads direct.json in the plugin configuration directory. Older bridge.json credentials are ignored. Saving a change can briefly interrupt output.
5. For pass-through, feed continuous DMX with start code 0. Verify the show controls the fixture before testing web commands. With the beam directed into an empty test area, start the 15-minute override and change one permitted dimmer. Check an excluded channel continues to follow the incoming DMX signal. Return to schedule and verify show values resume. Manually started playback alone does not enable web access.

## Standalone and automatic switching

Leave **Ignore XLR input** unchecked for normal use. With a fresh web command and no DMX for 250 ms the Pi sends around 30 full universes per second. A complete incoming frame immediately restores pass-through with active overrides. Check **Ignore XLR input** and save to leave the input UART unopened and disable all pass-through. This setting persists after reboot. The FPP schedule or 15-minute test still gates web access. After saving, wait for Connected in the viewer and send a new command.

Standalone uses zero for every uncommanded channel, including channels outside the allowed override ranges. Release, schedule end, cloud error or command expiry during standalone sends three zero frames before stopping. Zero is not a universal safe position. Disconnect unrelated devices and confirm fixture behavior before testing. A crash or power loss cannot guarantee clearing.

Bench check with the beam off. Start the timed test and vary one allowed channel with IN unplugged. Verify Web only, increasing TX and zero on an excluded channel. Connect a steady show pattern and verify that excluded channel follows IN. Enable Ignore and save, then repeat with IN connected. Verify RX stays zero. Release and verify TX stops. Uncheck Ignore and save before show use.

## Boot changes and recovery

Install and Update check the device model, pinctrl, visible GPIO claims and common overlay conflicts. Software cannot detect all external wiring or dormant cape assignments. Reserve GPIO4 and GPIO5 before installation. A conflict or unavailable boot file skips automatic setup. Review the install log, resolve the conflict and use Reinstall to retry. Existing UART3 settings are preserved. UART0, Bluetooth and show controller settings are left alone.

The installer saves a verified copy beside /boot/firmware/config.txt as config.txt.dmx-backup (a unique suffix protects older backups). It appends one marked Pi 4 block. Uninstall keeps the overlay so upgrades and other serial users retain it. To undo it, remove only the BEGIN through END fpp-dmx-web-override UART3 block from the boot file and reboot. Avoid restoring a stale backup over later changes.

## Service selection

Advanced settings defaults to https://dmx-control.jasonrapp7.workers.dev. Existing custom origins are preserved. Clear the URL and save to reset. The Pi lists Linux serial ports each time the page opens. It cannot identify a connected DMX module or verify wiring. Select different ports for IN and OUT.

The default service is shared for development. Do not connect independent customer shows to it. Before commercial rollout, separate the service URL from installation identity. Pair each Pi with a revocable credential, scope visitor sessions and commands to the authenticated installation on the server, and reject unpaired or mismatched requests without falling back to the shared feed. Test two installations on identical DMX addresses for cross-show leakage before release.

## Behavior and limits

The Pi buffers complete input frames, forwards the latest one at 250000 baud 8N2 and overlays fresh allowed channels from /api/spotlight during scheduled playback or timed testing. Input continues outside the schedule. Web state older than 1.5 seconds is dropped. Keep Pi time synchronized. With no fresh command or input, output stops. Fixtures may hold their last look. There is no physical bypass. A stopped or rebooting Pi interrupts the DMX line. No RDM. A new break completes a short packet. An override that extends beyond that packet is skipped in full. Linux scheduling can stretch breaks or drop frames under load. Verify with a scope before show use.

The installer installs the selected binary and service, runs the bridge as fpp with dialout access and preserves configuration across uninstall. Use Plugin Manager for updates. Inspect journalctl -u fpp-dmx-web-override for serial port errors.

## Build

From bridge/ with Go 1.25.5 on Linux

```sh
export GO111MODULE=off CGO_ENABLED=0
go test
go vet
GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../bin/dmx-web-override-bridge-arm64 .
GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o ../bin/dmx-web-override-bridge-armv7 .
```

## UART diagnostics

If a port is missing, open Status/Control → DMX Web Override Bridge. The installation result survives reboot in /var/lib/fpp-dmx-web-override-setup.txt. The pin readings refer to the time of installation. Reboot once through FPP if prompted. If the port remains missing after reboot, capture the warning before retrying setup.

## Live DMX command viewer

Save settings and expand **Live DMX command viewer** on the plugin page. Watch allowed channels or all 512. RX counts complete zero-start-code frames. Serial bytes include Linux break and escape markers. TX counts completed writes, which do not verify reception at the fixture. Web override displays the current allowed command even if the input stops. The viewer samples twice a second and may miss short pulses. Counters restart when ports reopen.

Use **Pause display** to freeze readings without changing playback. Check an excluded channel during the timed test and verify OUT follows IN. The viewer reads a temporary snapshot under /run on the Pi. Anyone with access to the FPP plugin page can read it. No extra Worker requests or DMX history storage.



## Shared show license • FPP and Pi Only

Upgrade through Plugin Manager. Existing development installations keep their original service until you enter a Show ID and activation code. Use a trusted FPP network. Activation needs PHP cURL and HTTPS connectivity. Save settings once, then use the phone and fixture links. The web controls start with the licensed layout. Previous development layouts stay on their original service. The FPP schedule and local allowed channels still apply. The license portal reports the paired software, not online status.

One license supports one paired installation. To move between FPP and standalone Pi, stop the old bridge, choose Transfer installation in the license portal and enter the new code on the destination. The same show ID, fixture layout, PIN and expiry remain. The old installation loses access. Treat direct.json, install.key and backups as private. Never distribute a configured image.
