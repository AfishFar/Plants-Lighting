# ESP32 lighting firmware · baseline 0.2

**Disconnect the mains plug before USB servicing. Leave the relay module disconnected.** Q-023 remains open. The default build never drives relay GPIOs. All values are software commands.

## Build and test

From this directory, use GNU Make, a Linux C++17 compiler and Arduino CLI 1.3.1. The photographed board is an AZ-Delivery ESP32-WROOM-32 on a 38-pin DevKitC-style carrier. The provisional target is the generic ESP32 Dev Module with 4 MiB flash and the 3 MiB application partition. Confirm board revision, flash capacity and partition layout before hardware use.

```sh
make test
index=https://espressif.github.io/arduino-esp32/package_esp32_index.json
arduino-cli core update-index --additional-urls "$index"
arduino-cli core install esp32:esp32@3.3.6 --additional-urls "$index"
arduino-cli lib install HomeSpan@2.1.6
make build
```

Artifacts go to `build/esp32`. The merged image is for disposable emulator storage. Writing it over an existing installation can erase NVS. Preserve the previous firmware and partition layout for USB updates.

## Control first

Run `make test` independently of Arduino, networking or HomeSpan. The C++ tests drive [Controller](Lighting/Controller.cpp) with injected clocks, storage failures and output traces. [RemoteControl](Lighting/RemoteControl.h) is a host-tested controller interface for future WSS integration. It requires a fresh authenticated session, device-issued monotonic ticket and expected revision. No transport is connected to that interface yet.

### Relay outputs

`make build` produces the dry run in `build/esp32`. The separate `make bench` target builds a GPIO-enabled image in `build/bench`. It can drive both outputs automatically once the clock synchronizes. Keep mains disconnected throughout. Check the bare board with a logic analyzer first. Before connecting either relay input, verify input voltage and current limits, polarity and suppression under Q-023. Leave the existing jumper position unchanged.

| Channel | GPIO | Module | Assumed ON | Assumed OFF |
|---|---|---|---|---|
| Plants | 25 | IN1, relay 1 | LOW | HIGH |
| Room | 26 | IN2, relay 2 | LOW | HIGH |

[RelayOutputs](Lighting/RelayOutputs.h) preloads HIGH on both latches before enabling either pin. Hardware must keep the relays released while pins are undriven. For R22, use a synchronized clock outside the scheduled interval with no boundary due. From both OFF, command plants ON then OFF and room ON then OFF. Record both GPIOs, both inputs and coil activity. Each pair of edges must affect only its assigned channel. Capture R20 reset traces separately.

## Operation

The FreeRTOS lighting task owns both outputs. It processes time before each queued request, publishes a snapshot, then feeds the five-second task watchdog. The Arduino loop handles HomeSpan and serial I/O. Only an SNTP callback establishes valid time after boot. The Stockholm rule reflects current EU daylight-saving dates. The clock continues running offline and reports stale after 24 hours.

Use 115200 baud with LF or CRLF and terminal echo and logging disabled. Keep secrets out of shell history. Send these commands directly over USB.

| Input | Effect |
|---|---|
| `status` | Read commanded states, clock, fault count, reset reason, schedule, bridge, Wi-Fi and free heap |
| `schedule 07:01 17:02` | Replace both daily Stockholm boundaries together. The start must precede the end. |
| `wifi <SSID><TAB><password>` | Use one literal tab between the network name and the 8–63 byte passphrase |
| `code <eight digits>` | Set a unique random HomeKit setup code. Simple sequences and the library default are rejected. |
| `unpair` | With the bridge running, send `CONFIRM` on the next line within 30 seconds. Any other line cancels. |

Restart after saving Wi-Fi and the code. The bridge checks for locally provisioned verification data before starting. Pair once in Apple Home for a Plants switch and Room light. HomeSpan's interactive console and OTA updates are disabled. The provisioning checks depend on HomeSpan 2.1.6 NVS formats. Recheck these before changing dependencies.

## Verification against baseline 0.2

### Physical ESP32 dry run · 25 December 2026

The [physical test report](../docs/esp32-dry-run-2026-12-25.md) records USB installation, schedule persistence, Wi-Fi and time synchronization, Apple Home pairing recovery, independent commands and scheduled transitions. The 17:00 OFF event cleared the plant override. The [requirements matrix](../docs/requirements.md#baseline-02-review-matrix) lists open checks. Relay outputs remained disabled throughout. A temporary build subsequently verified Room control and blocked Plants ON before synchronization. The original application was restored with flash hash verification, retaining Wi-Fi, pairing records and schedule revision 4. See the same report for the instrumentation and evidence limits.

### Host simulation and remaining work

Host simulation uses GCC 14.2 and [controller.cpp](tests/controller.cpp) with independent UTC and monotonic inputs. P and R in the printed traces denote plant and room. Plus means ON and minus means OFF. No board was attached.

| IDs | Implementation and evidence | Result |
|---|---|---|
| R01, R06 | Controller boundaries at winter and summer UTC offsets, one second before and after each transition | S1 passed. S2 drift and S5 loads pending |
| R02, R14 | Manual noon OFF and evening ON, same-state event revision increments | S1 core passed including simultaneous OFF, independent room revision and 4999/5000 ms expiry. Apple Home subset observed. Full interface cases pending |
| R03, R04, P03 | Strict schedule parser, single NVS scalar, simulated failed save, automatic and overridden edits | S1 passed for all 1,036,080 valid schedule pairs, failed saves, stale and expired edits. Interrupted flash writes and web integration pending |
| R05, P04 | Restart at noon and night, room commands before sync, plant ON blocked | S4 simulation passed. Missing ticket rejected in simulation |
| R07, R08 | Two daily cycles without sync, warning at 24 h, forward skips, repeated OFF and both DST transitions | S1 passed. Network retry and physical accuracy pending |
| R09, R10 | Injected reset counts, fourth fault, recovery at 300 seconds | S4 state logic passed. Real watchdog stall, connectivity and VPS report pending |
| R11, R18 | Device bridge and serial setup, input bounds and invalid code checks | Compiled. S1 parser passed. Local pairing and confirmed reset passed on hardware. Siri, reset cancellation, credential replacement and upgrade persistence pending |
| R12–R17, R23–R25, P01–P04 | Remote path including WSS authentication, freshness, acknowledgements and dashboard | Transport and deployment pending. D-072–075 specify wss://lighting.mintech64.pro/ws/device through Cloudflare. No server changes |
| R19 | A 5 V, 2 A adapter powers the ESP32 via Micro-USB. The board’s 5 V pin and GND supply the dual relay module. | S2 accepted by the owner after a multimeter voltage check under [D-064](../docs/decision-log.md). No further power-path checks required. |
| R20 | Simulated startup preloads both outputs HIGH. Q-023 remains open for polarity, 3.3 V compatibility, coil suppression and reset behavior. | S2 and S4 pending. With mains disconnected, verify coil release and zero unintended activations during power-up, reset, brownout and USB flashing. |
| R21 | All four combinations passed on simulated pins | S2 isolated-load checks and S5 commissioning pending. Mains safety remains unverified. |
| R22 | Simulated GPIO 25 LOW then HIGH followed by GPIO 26 LOW then HIGH | S1 mapping passed. S2 physical channel isolation pending |

### Emulator findings

Run `make emulator` with Espressif QEMU 9.2.2 (20260417) on PATH. It compiles a separate DIO image for the 4 MiB model and uses disposable flash. The default dry run and bench targets retain their original flash mode. The former QIO tests failed to initialize 4 MiB flash and produced unreliable storage results on the 16 MiB substitute.

R03 and R05 passed with DIO. Both channels started OFF while waiting for synchronization. The serial editor accepted 07:01–17:02, rejected malformed, equal, overnight and out-of-range edits, and retained revision 1 and both times across an emulated power cycle. This does not measure brownout behavior or interrupted writes.

Run `python3 tests/emulator.py --provision` after the DIO build for the optional R18 checks. Disposable Wi-Fi and HomeKit setup-code writes passed. No physical board, Apple Home session or live network was used.

**R11 / R18 integration blocked in QEMU.** On the provisioned boot the optional test encountered LoadStorePIFAddrError at 0x60033c00. Decoding the DIO ELF showed `wifi_hw_start → esp_phy_enable → esp_phy_load_cal_and_init → register_chipv7_phy`. The fault occurred during Wi-Fi radio initialization before the bridge status and unpair checks. The isolated board subsequently passed local pairing, independent commands and confirmed pairing reset. The emulator issue remains open, as do Siri, upgrade preservation and simultaneous WSS activity.

## Windows USB handoff

With the pinned Arduino core and HomeSpan installed, disconnect mains and relays, close the serial monitor and run from the firmware directory in PowerShell.

```powershell
arduino-cli compile --fqbn esp32:esp32:esp32:PartitionScheme=huge_app --export-binaries Lighting
py -m pip install esptool==5.1.0
py flash.py
```

Continue only after a successful compile. Select the ESP32 COM port. The script checks for a dry run and a 4 MiB device, backs up flash under Lighting/build/esp32.esp32.esp32 and writes the exported segments. Move the private backup outside the project before cleaning or rebuilding. Verify startup with the serial status command. The physical dry run used esptool with a separate backup and the exported segments. The interactive flash.py workflow itself remains untested.

## Device WSS implementation

The default dry-run build now includes a separate network task using WebSockets
2.7.1 and ArduinoJson 7.4.2 with Arduino-ESP32 3.3.6 and HomeSpan 2.1.6.
Install those exact library versions before building. Relay outputs remain disabled
unless the explicit bench macro is enabled.

Provision over USB with mains disconnected using
`vps lighting.mintech64.pro <43-character base64url device token>`.
The command does not echo the token. Configuration is stored atomically in NVS
and takes effect after restart. The approved hostname is deliberately restricted.

TLS uses the public GTS Root R4 certificate in Trust.h, verifies the hostname,
and waits for synchronized time. A future Cloudflare chain change may require
an updated trust store. The controller task alone issues tickets and validates
commands through RemoteControl. The network task handles TLS, reconnect delays,
pings, JSON messages and snapshot publication.

The actual JSON codec can be tested on a host with tests/wire.cpp and
tests/wire.py, using ArduinoJson 7.4.2 headers. This harness uses an in-memory
store and no GPIO. It does not validate ESP32 networking, NVS or HomeKit.

## Physical controller fault tests

Build with compiler.cpp.extra_flags=-DLIGHTING_FAULT_TEST=1 to enable the USB
fault commands used by tests/physical_control_faults.py. The build rejects
simultaneous LIGHTING_BENCH_GPIO. The normal build excludes all test commands,
delays and stalls. Keep mains disconnected and use the dry-run output driver.

The runner requires pyserial, a private owner-credentials file, a log path and
the connected ESP32 port. It exercises actual backend requests, delayed
controller decisions, hardware reset at three save boundaries, four watchdog
resets and the full five-minute safe-mode recovery. It temporarily changes
schedule values and restores 07:00–17:00 with both outputs OFF on success.
It does not flash, back up or restore firmware automatically. Preserve a private
backup first and restore the normal application after the run. A failed run can
leave the test firmware or temporary schedule active and requires cleanup.
