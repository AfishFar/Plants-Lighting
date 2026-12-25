from pathlib import Path
import subprocess, sys, os, time
from serial.tools.list_ports import comports

print("Serial ports", [p.device for p in comports()])
port = input("Enter ESP32 port (e.g. COM4 or /dev/ttyUSB0): ").strip()
if not port:
    sys.exit("No port selected.")
os.chdir(Path(__file__).resolve().parent / "Lighting" / "build" / "esp32.esp32.esp32")
if b"DRY RUN" not in Path("Lighting.ino.bin").read_bytes():
    sys.exit("Expected a dry-run build. No write attempted.")
os.umask(0o077)
tool = [sys.executable, "-m", "esptool", "--chip", "esp32", "--port", port, "--baud", "115200"]
if input("Disconnect mains and relays. Type FLASH to replace firmware on "+port+" with the 4 MB ESP32 dry run: ") != "FLASH":
    sys.exit("Cancelled.")
info = subprocess.check_output(tool + ["flash-id"], text=True)
print(info)
if not any(line.strip().endswith(" 4MB") and "flash size" in line.lower() for line in info.splitlines()):
    sys.exit("4 MB flash not confirmed. No write attempted.")
backup = Path("private-backup-"+str(time.time_ns())+".bin")
subprocess.run(tool + ["read-flash", "0", "0x400000", str(backup)], check=True)
if backup.stat().st_size != 4194304:
    sys.exit("Incomplete backup. No write attempted.")
print("Keep this backup private. It may contain credentials.", backup)
args = Path("flash_args").read_text().split()
subprocess.run(tool + ["write-flash", *args], check=True)
print("Dry run uploaded. Open serial at 115200 baud and send status followed by Enter.")
