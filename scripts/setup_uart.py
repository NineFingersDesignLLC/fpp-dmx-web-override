"""Install-time Pi 4 boot configuration. Never run from an HTTP request."""
import fcntl
import struct
import os
import re
import subprocess
import tempfile
from pathlib import Path

BLOCK = b"\n# BEGIN fpp-dmx-web-override UART3\n[pi4]\ndtoverlay=uart3\n[all]\n# END fpp-dmx-web-override UART3\n"


def configure(path, model, pins, claimed, active):
    if not model.startswith("Raspberry Pi 4 Model B "):
        return "Skipped automatic setup. Only Raspberry Pi 4 Model B is supported."
    if active:
        return "UART3 already detected. No boot changes."
    if "TXD3" in pins and "RXD3" in pins:
        return "UART3 pins already assigned. No boot changes."
    if path.is_symlink() or not path.is_file():
        return "No regular Pi boot configuration found. No boot changes."
    before = path.read_bytes()
    if BLOCK in before:
        return "UART3 already configured. Boot entry present."
    if re.search(rb"(?mi)^\s*dtoverlay\s*=\s*uart3\b", before):
        return "Existing UART3 settings preserved. Boot entry present."
    if not before.strip() or b"\0" in before or b"fpp-dmx-web-override UART3" in before:
        return "Boot configuration needs review. No changes."
    for pin in (4, 5):
        if not re.search(rf"(?m)^\s*{pin}:\s+ip\b", pins) or pin in claimed:
            return f"GPIO{pin} in use or unverified. No changes. Check cape and GPIO assignments."
    if re.search(rb"(?mi)^\s*(?:dtoverlay\s*=\s*(?:w1-gpio|pps-gpio|i2c3|spi4)\b|gpio\s*=\s*[45]\b)", before):
        return "Possible GPIO4/5 conflict in boot configuration. No changes."
    backup = path.with_name("config.txt.dmx-backup")
    if backup.exists():
        if backup.is_symlink() or backup.read_bytes() != before:
            backup = path.with_name("config.txt.dmx-backup-" + os.urandom(6).hex())
    if not backup.exists():
        with backup.open("xb") as saved:
            saved.write(before)
            saved.flush()
            os.fsync(saved.fileno())
    if backup.read_bytes() != before:
        raise OSError("Backup verification failed")
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as tmp:
        stage = Path(tmp.name)
        try:
            tmp.write(before + BLOCK)
            tmp.flush()
            os.fsync(tmp.fileno())
            if stage.read_bytes() != before + BLOCK or path.read_bytes() != before:
                raise OSError("Boot configuration changed during setup")
            os.replace(stage, path)
        finally:
            stage.unlink(missing_ok=True)
    os.sync()
    return f"UART3 enabled. Backup saved as {backup.name}. "


def line_name(raw):
    return raw.split(b"\0", 1)[0].decode("utf-8", "replace")


def owners(fd):
    # Linux GPIO v2 GET_LINEINFO. Neither request nor change either line.
    busy = {}
    for pin in (4, 5):
        info = bytearray(256)
        struct.pack_into("=I", info, 64, pin)
        fcntl.ioctl(fd, 0xc100b405, info)
        flags = struct.unpack_from("=Q", info, 72)[0]
        if flags & 1:  # GPIO_V2_LINE_FLAG_USED, independent of direction
            busy[pin] = line_name(info[32:64]) or "reserved (no consumer name)"
    return busy


def pi_owners():
    for device in sorted(Path("/dev").glob("gpiochip[0-9]*")):
        with device.open("rb", buffering=0) as chip:
            info = bytearray(68)
            fcntl.ioctl(chip.fileno(), 0x8044b401, info)
            label = line_name(info[32:64])
            if label in ("pinctrl-bcm2711", "pinctrl-bcm2835", "pinctrl-bcm2835-gpio"):
                return owners(chip.fileno())
    raise ValueError("Pi 4 GPIO controller not identified. No changes.")


def setup():
    model = Path("/proc/device-tree/model").read_text().strip("\0")
    active = any((p / "device/of_node").resolve().name.endswith("201600")
                 for p in Path("/sys/class/tty").glob("ttyAMA*"))
    pins = subprocess.run(["pinctrl", "get", "4-5"], check=True, timeout=5,
                          capture_output=True, text=True).stdout
    if active:
        return "UART3 already detected. No boot changes."
    claimed = pi_owners()
    result = configure(Path("/boot/firmware/config.txt"), model, pins, claimed, active)
    return result + "\nInstall check: " + " ".join(pins.split()) + "; GPIO owners: " + (", ".join(f"GPIO{k} = {v}" for k, v in claimed.items()) or "none")


if __name__ == "__main__":
    try:
        print(setup())
    except (OSError, subprocess.SubprocessError, ValueError) as error:
        print(f"Automatic UART setup incomplete. Check boot access and pinctrl. {error}")
