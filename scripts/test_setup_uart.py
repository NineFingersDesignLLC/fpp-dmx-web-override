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

    def test_gpio_labels_and_consumers(self):
        from setup_uart import claimed_pins
        unused = " gpio-516 (GPIO4               )\n gpio-5   (GPIO5     )"
        self.assertEqual(claimed_pins(unused), set())
        self.assertEqual(claimed_pins(" gpio-516 (GPIO4 |button ) in hi"), {4})
        self.assertEqual(claimed_pins(" gpio-5 ( |fan ) out lo"), {5})
        self.assertEqual(claimed_pins(" gpio-517 (GPIO5 ) in lo"), {5})
