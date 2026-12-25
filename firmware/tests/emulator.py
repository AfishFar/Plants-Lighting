"""Boot the merged image twice with disposable SPI flash in Espressif QEMU."""
import argparse
import os
from pathlib import Path
import secrets
import select
import subprocess
import tempfile
import time
from contextlib import contextmanager


ROOT = Path(__file__).resolve().parents[1]
IMAGE = ROOT / "build/dio/Lighting.ino.merged.bin"


@contextmanager
def boot(flash):
    args = ["qemu-system-xtensa", "-machine", "esp32", "-icount", "3", "-nographic", "-serial", "stdio",
            "-monitor", "none", "-nic", "none", "-drive", f"file={flash},if=mtd,format=raw"]
    proc = subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            stderr=subprocess.STDOUT, bufsize=0)
    try:
        yield proc
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def expect(proc, text, command=None):
    if command:
        time.sleep(0.15)
        for byte in command.encode() + b"\n":
            proc.stdin.write(bytes([byte]))
            time.sleep(0.01)
    data = b""
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        if not select.select([proc.stdout], [], [], 1)[0]:
            continue
        chunk = os.read(proc.stdout.fileno(), 4096)
        if not chunk:
            break
        data += chunk
        if any(value.encode() in data for value in (ssid, password, code)):
            raise RuntimeError("Provisioning data in serial output")
        if b"assert failed" in data or b"Guru Meditation" in data:
            raise RuntimeError("Emulated CPU fault")
        if b"Rejected" in data and text != "Rejected": break
        if text.encode() in data:
            return
    raise RuntimeError(f"No response matching {text!r}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--provision", action="store_true")
    options = parser.parse_args()
    ssid = secrets.token_hex(4)
    password = secrets.token_hex(6)
    code = "42" + f"{secrets.randbelow(1000000):06d}"
    with tempfile.TemporaryDirectory(dir=ROOT / "build") as directory:
        flash = Path(directory) / "flash.bin"
        # DIO firmware uses the standard 4 MiB virtual flash.
        flash.write_bytes(IMAGE.read_bytes())
        with boot(flash) as proc:
            expect(proc, "then restart.")
            expect(proc, "plant=0 room=0 override=0 time=waiting", "status")
            expect(proc, "schedule=07:00 17:00 rev=0 bridge=0", "status")
            expect(proc, "Saved", "schedule 07:01 17:02")
            for invalid in ["07:01 07:01", "18:00 07:00", "07:00 25:00", "07:00 09:x0"]:
                expect(proc, "Rejected", "schedule " + invalid)
            expect(proc, "schedule=07:01 17:02 rev=1", "status")
            print("R03 R05 USB edits and initial OFF passed", flush=True)
        with boot(flash) as proc:
            expect(proc, "then restart.")
            expect(proc, "schedule=07:01 17:02 rev=1 bridge=0", "status")
            print("R03 schedule retained across reboot", flush=True)
            if not options.provision:
                raise SystemExit(0)
            expect(proc, "Saved.", f"wifi {ssid}\t{password}")
            expect(proc, "Saved.", f"code {code}")
            print("R18 disposable provisioning passed", flush=True)
        with boot(flash) as proc:
            expect(proc, "Disconnect mains")
            expect(proc, "schedule=07:01 17:02 rev=1 bridge=1", "status")
            expect(proc, "Send CONFIRM", "unpair")
            expect(proc, "Rejected", "cancel")
            expect(proc, "Rejected", "CONFIRM")
            expect(proc, "Send CONFIRM", "unpair")
            expect(proc, "Pairing reset requested", "CONFIRM")
            expect(proc, "schedule=07:01 17:02 rev=1 bridge=1", "status")
            print("R03 R18 reboot, bridge startup and unpair confirmation passed")
