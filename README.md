# DMX Web Override · Pi 4 direct UART preview

Bench build for FPP 10 on Raspberry Pi 4 (armhf or arm64). Two M5Stack U183 modules handle the XLR connections. No ESP32, OTA key, Windows relay or separate gateway is used. Physical timing and FPP hardware installation still require verification.

## Pi setup

1. Follow the [assembly and wiring guide](https://github.com/NineFingersDesignLLC/Pi4-Dual-DMX-Enclosure/blob/main/Assembly_and_Wiring.md). Check your module revision. Connect F48 to IN (UART0 RX, GPIO15, header 10) and OUT (UART3 TX, GPIO4, header 7) to a test fixture.
2. Make sure both hardware UARTs are available. Typical Pi 4 boot configuration uses enable_uart=1, dtoverlay=disable-bt and dtoverlay=uart3 on separate lines. Disabling Bluetooth frees UART0 and disables onboard Bluetooth. Disable the serial login console and release competing FPP serial outputs. Reboot after overlay changes. The plugin does not modify boot settings. Device numbers can vary. Verify the actual ports before enabling output.
3. In FPP Developer UI, Content Setup → Plugin Manager, install from this URL

https://raw.githubusercontent.com/NineFingersDesignLLC/fpp-dmx-web-override/main/pluginInfo.json

4. Refresh and open Status/Control → DMX Web Override Bridge. Pick the two ports, leave Advanced settings collapsed for the shared development service and enter only the absolute DMX channel ranges visitors may control. Save. The service reads direct.json in the plugin configuration directory. Older bridge.json credentials are ignored. Saving a change can briefly interrupt output.
5. Feed continuous 512-slot DMX with start code 0. Verify the show controls the fixture before testing web commands. With the beam directed into an empty test area, start the 15-minute override and change one permitted dimmer. Check an excluded channel stays under F48 control. Return to schedule and verify show values resume. Manually started playback alone does not enable web access.

## Service selection

Advanced settings defaults to https://dmx-control.jasonrapp7.workers.dev. Existing custom origins are preserved. Clear the URL and save to reset. The Pi lists Linux serial ports each time the page opens. It cannot identify a connected DMX module or verify wiring. Select different ports for IN and OUT.

The default service is shared for development. Do not connect independent customer shows to it. Before commercial rollout, separate the service URL from installation identity. Pair each Pi with a revocable credential, scope visitor sessions and commands to the authenticated installation on the server, and reject unpaired or mismatched requests without falling back to the shared feed. Test two installations on identical DMX addresses for cross-show leakage before release.

## Behavior and limits

The Pi buffers complete input frames, forwards the latest one at 250000 baud 8N2 and overlays fresh allowed channels from /api/spotlight during scheduled playback or timed testing. Input continues outside the schedule. Web state older than 1.5 seconds is dropped. Keep Pi time synchronized. Loss of input stops output, so fixtures may hold their last look. There is no physical bypass. A stopped or rebooting Pi interrupts the DMX line. No RDM, short frames or standalone scene generation. Linux scheduling can stretch breaks or drop frames under load. Verify with a scope before show use.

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
