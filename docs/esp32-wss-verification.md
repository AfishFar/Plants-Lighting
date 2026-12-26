# ESP32 WSS verification

This report retains chronological observations. For consolidated current status,
use the [current requirements matrix](requirements.md#current-verification-matrix).
Later entries supersede earlier blockers and describe the replacement board.


The physical ESP32 on COM8 was flashed with the dry-run application only, after
owner confirmation of mains isolation and a complete private 4 MiB backup.
Relay outputs remain disabled. No relay or lamp operation was tested.

Arduino-ESP32 3.3.6, HomeSpan 2.1.6, WebSockets 2.7.1 and ArduinoJson 7.4.2
produced a 1,642,624-byte application. The image contained DRY RUN and no GPIO
BENCH string. Esptool verified the flashed hash at 0x10000. NVS and partition
tables were preserved. Backup at 460800 baud failed; the complete retry at
115200 baud passed before any flash write.

| Requirement | Observation |
| --- | --- |
| R12, R15 | Physical device authenticated through deployed Cloudflare WSS after time synchronization. Reported wss=1. Firmware uses GTS Root R4 and hostname verification. Negative certificate tests remain open. |
| R13, R14 | Four physical dry-run ON/OFF commands were confirmed in fresh snapshots. Actual C++ codec host tests also passed stale revision rejection and ticket eviction. Physical delayed-command and lost-confirmation injection remain open. |
| R03, R18, P03 | Physical schedule edited to 07:01–17:02 and restored to 07:00–17:00, reaching revision 14. Board restart retained revision 14, Wi-Fi, HomeSpan bridge startup and token, then reconnected. Interrupted NVS saves remain untested. |
| R12, R17 | Backend restart was followed by automatic physical reconnect with unchanged schedule and room state. No queued commands were issued by the test. |
| R09, R11 | Physical status showed watchdogs=0, bridge=1 and wifi=1 while WSS was connected. Minimum free heap was 86060 bytes, then 86184 after restart. Concurrent Apple Home interaction and long-duration reliability remain open. |
| R20, R22 | Outputs disabled in firmware throughout. Electrical startup behavior and GPIO measurements remain unverified. |

Existing host controller tests and the added protocol tests passed. The same
C++ codec/controller host harness connected to the deployed service and passed
snapshot, ticket, room commands, stale revision, schedule, plant OFF and reconnect
checks. Those host results are simulation, distinct from the physical observations.

The final physical status was DRY RUN, plant=1, room=0, override=0,
time=synced, safe=0, watchdogs=0, schedule=07:00–17:00 rev=14,
bridge=1, wifi=1 and wss=1. ON describes the controller command only.
The firmware remains installed for further dry-run development.

Replacement-board installation passed after the owner changed boards and USB
port. COM8 identified an ESP32-D0WDQ6-V3 revision 3.0 with 4 MiB flash.
A complete private backup preceded replacing its preloaded AT firmware layout
with the project layout. The current source compiled using the pinned toolchain,
and esptool verified the flashed 4 MiB merged image hash. Three serial status
reads reported DRY RUN, both channels OFF, safe=0, watchdogs=0, schedule
07:00–17:00 rev=0, bridge=0, wifi=0 and wss=0. This fresh board still requires
Wi-Fi, unique HomeKit code and device-token provisioning. Relay outputs remained
disabled. Prior physical WSS results describe the original board, not this one.
