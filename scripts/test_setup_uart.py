import unittest
from tempfile import TemporaryDirectory
from pathlib import Path
from unittest.mock import patch
from setup_uart import configure, BLOCK

MODEL = "Raspberry Pi 4 Model B Rev 1.5"
PINS = " 4: ip    pu | hi // GPIO4 = input\n 5: ip    pu | hi // GPIO5 = input"
STOCK = b"init_uart_clock=16000000\ndtoverlay=miniuart-bt\n[pi5]\ndtoverlay=fpp-uart0-nopins\n"

class Setup(unittest.TestCase):
    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = Path(tmp.name) / "config.txt"
        self.path.write_bytes(STOCK)
        self.backup = self.path.with_name("config.txt.dmx-backup")

    @patch("setup_uart.os.sync")
    def test_install_twice(self, sync):
        for _ in range(2):
            configure(self.path, MODEL, PINS, set(), False)
            self.assertEqual(self.path.read_bytes(), STOCK + BLOCK)
            self.assertEqual(self.backup.read_bytes(), STOCK)
        sync.assert_called_once()

    def test_preserve(self):
        for model, pins, claims, active in [
            ("Pi 5", PINS, set(), False), (MODEL, PINS, {4}, False),
            (MODEL, PINS.replace("5: ip","5: op"), set(), False),
            (MODEL, "", set(), False), (MODEL, PINS, set(), True)
        ]:
            configure(self.path, model, pins, claims, active)
            self.assertEqual(self.path.read_bytes(), STOCK)
        for overlay in [b"uart3", b"uart3,ctsrts", b"w1-gpio"]:
            original = STOCK + b"dtoverlay=" + overlay
            self.path.write_bytes(original)
            configure(self.path, MODEL, PINS, set(), False)
            self.assertEqual(self.path.read_bytes(), original)
        self.assertFalse(self.backup.exists())

    @patch("setup_uart.os.replace", side_effect=OSError)
    def test_failed_write(self, replace):
        self.backup.write_bytes(b"older")
        with self.assertRaises(OSError):
            configure(self.path, MODEL, PINS, set(), False)
        self.assertEqual(self.path.read_bytes(), STOCK)
        self.assertEqual(self.backup.read_bytes(), b"older")

    def test_line_info(self):
        import struct
        from setup_uart import owners

        def query(fd, request, info):
            self.assertEqual(request, 0xc100b405)
            pin = struct.unpack_from("=I", info, 64)[0]
            info[:5] = f"GPIO{pin}".encode()
            struct.pack_into("=Q", info, 72, 4 | int(pin in busy))
            if pin == 4 and pin in busy:
                info[32:38] = b"button"

        with patch("setup_uart.fcntl.ioctl", side_effect=query):
            busy = set()
            self.assertEqual(owners(9), {})
            busy = {4, 5}
            self.assertEqual(owners(9), {4: "button", 5: "reserved (no consumer name)"})

    @patch("setup_uart.fcntl.ioctl", side_effect=OSError)
    def test_unreadable_gpio(self, ioctl):
        from setup_uart import owners
        with self.assertRaises(OSError):
            owners(9)
        self.assertFalse(self.backup.exists())
