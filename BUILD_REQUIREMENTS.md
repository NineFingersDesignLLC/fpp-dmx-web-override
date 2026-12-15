# Raspberry Pi build requirements

This document defines the release criteria for two builds. It does not certify that either build has passed hardware testing. Windows development is out of scope. Preserve the existing Windows bridge.

## Hardware and operator experience across both builds

An operator must be able to switch the same Raspberry Pi 4 Model B and dual U183 assembly between FPP and standalone Raspberry Pi OS without moving a wire, swapping XLR cables or changing fixture addresses. Both builds use the [same assembly and wiring guide](https://github.com/NineFingersDesignLLC/Pi4-Dual-DMX-Enclosure/blob/main/Assembly_and_Wiring.md). The table uses physical header pin numbers with BCM GPIO numbers in parentheses.

| U183 connection | DMX IN · UART0 | DMX OUT · UART3 |
|---|---|---|
| Pi RX | **10 (GPIO15, RXD0)** | 29 (GPIO5, RXD3) |
| Pi TX | 8 (GPIO14, TXD0) | **7 (GPIO4, TXD3)** |
| 5 V | 2 | 4 |
| Ground | 6 | 14 |

Bold entries are the active DMX data paths. Keep the same harness, connector roles and termination guidance. Verify board and harness revisions before wiring. Detect UARTs by hardware identity and verify pin functions. Linux device names can vary. Both installers must check for conflicts, preserve unrelated settings and explain missing ports or required reboots. Never silently substitute a different pin or swap IN and OUT.

Use the same setup order, labels, defaults, field descriptions, validation, status messages and troubleshooting steps. Share UI components where practical. Keep port selection, Ignore XLR input, allowed ranges, Advanced settings, web links, live viewer and test buttons in consistent positions. Display the active schedule source, current access state and test time remaining. Use the same DMX source labels, channel numbering, counters and stale-data indicators.

Limit visible differences to host integration, such as installation, navigation and schedule editing. Preserve equivalent settings and behavior across builds. Document how to transfer common settings when switching OS images. Do not require users to recreate fixture layouts or change the Worker URL for the same installation.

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
6. Run both images on the same Pi and harness without rewiring. Verify UART selection, channel mapping, direct output, pass-through, source changes and release against identical inputs. Compare viewer readings and actual DMX output.
7. Walk through first setup, save, reboot, test, cancel and missing-port recovery on both builds. Record any differences beyond host integration and resolve unintended differences before release.

## Required for every build, including development and cloud releases

Review and update both the liability agreement and privacy policy on every build. Update the dated review record in the build notes even if no substantive text changes. Record reviewer, build identifier, risks and data flows checked, revisions or rationale for unchanged wording, and policy versions. Do not release with an incomplete review.

- Check new hardware, remote access, failure behavior, supervision, third-party risks, warranty exclusions and applicable legal limits.
- Compare both notices and FPP disclosures against actual contacts, logs, cookies, analytics, sharing, payments, retention and deletion. Verify both setup links, visible agreement text, unchecked consent, server validation and the private acceptance record.
- Version published changes together, archive the previous text in Git and obtain renewed agreement where required. Have counsel review before commercial launch or material risk changes.

2026-12-15 · Signup and renewal build · Codex engineering review · Both notices introduced at 2026-12-15.1. Reviewed remote fixture risks, installation responsibility, license contacts, hosting, usage statistics, manual retention and payment placeholder. No payment processor. Legal review pending.
