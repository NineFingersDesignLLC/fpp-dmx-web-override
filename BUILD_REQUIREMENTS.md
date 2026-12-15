# Raspberry Pi build requirements

This document defines the release criteria for two builds. It does not certify that either build has passed hardware testing. Windows development is out of scope. Preserve the existing Windows bridge.

## Shared DMX engine

Both builds must use the same engine source and regression tests. Keep schedule evaluation, packaging and configuration interfaces separate from DMX processing. Record the engine revision for each release.

- Run on Raspberry Pi 4 with direct DMX IN and OUT via separate RS-485 interfaces. Require no ESP32, OTA key, Windows relay or external show controller for web-only operation.
- Start automatically on boot and restore saved configuration. Provide a local GUI with port selection, allowed channel ranges, Ignore XLR input, test controls and a live input, override and output viewer. Generate phone and admin links from the installation’s configured Worker origin.
- Support channels 1–512 and multiple inclusive, noncontiguous allowed ranges. Only fresh visitor commands may override permitted channels. Preserve every other incoming value, including gaps. A command of zero is valid. Never assume a default fixture.
- By default pass live DMX through at all hours, even when web access is closed or the network is down. Merge web commands while access is enabled. On release, stale commands or loss of web access, resume unmodified live input.
- With fresh permitted commands and no incoming DMX for 250 ms, generate full frames locally at approximately 30 fps. Start uncommanded channels at zero. Resume merging on the first valid returning frame without dropping a fresh command.
- Persist **Ignore XLR input** across reboots. When enabled, leave the input port unopened, allow output-only setup and suppress all pass-through. This option never opens web access.
- When web-only control ends, send three zero frames and stop. Warn operators that zero values can move fixtures. Verify behavior on isolated test equipment before connecting a show.

## Scheduling common to both builds

Web access opens only during a locally active schedule or a manually started 15-minute test. Allow early cancellation and return to the current schedule on cancellation or expiry. Test mode never bypasses channel restrictions.

**Zero off-hours Cloudflare polling.** When neither condition is active, stop bridge requests to Cloudflare, including schedule checks and retries. Evaluate schedules locally. If schedule status is unavailable, keep web access closed except during a valid test. On reopening, require a fresh command. Local monitoring must work without contacting Cloudflare.

## Standalone Raspberry Pi

Run as a background service on Raspberry Pi OS without FPP. Provide a browser-based configuration page on the local network. Store and evaluate a Monday–Sunday schedule on the Pi using local time. Support multiple daily windows and overnight windows. Show the active state and allow schedule edits without SSH or a cloud schedule.

## FPP plugin

Support FPP 10 on Pi 4, including armhf and arm64. Install and upgrade through Plugin Manager and configure through the native FPP interface. Follow locally scheduled FPP playlist playback. Manual playback alone does not open web access. Do not require a second schedule in the plugin or Cloudflare.

## Release checks

Run the shared suite against both builds and record the build, engine revision, hardware and results. Distinguish simulated checks from physical XLR verification.

1. Boot outside hours, open the local viewer and verify zero outbound Worker requests. Check that live DMX passes unchanged.
2. Start a test without an input cable. Verify generated output, allowed channels, gaps and explicit zero values. Reconnect and disconnect a steady source during control. Check physical output and viewer values.
3. Enable Ignore XLR input with a changing source attached. Reboot and verify the input remains ignored. Disable it and verify pass-through resumes.
4. Exercise release, command expiry, network loss, early cancellation and test expiry inside and outside scheduled playback. Verify no stale replay or off-hours retries.
5. On standalone, test multiple windows, midnight rollover and persistence. On FPP, compare manual and scheduled playback and verify an in-place upgrade preserves settings.
