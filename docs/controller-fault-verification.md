# Physical controller fault verification

The replacement ESP32 ran a LIGHTING_FAULT_TEST build with DRY RUN outputs.
A private complete 4 MiB backup preceded application-only flashing. The test
build refuses a simultaneous relay-GPIO build. The normal build excludes its
USB fault commands. Physical observations are separate from host simulation.

## Delayed commands · R14 and P04

The network task delayed receipt-to-controller submission by 2000 ms while
local controller processing continued. A same-channel manual OFF, even with no
output transition, advanced its revision and caused the delayed Room ON to be
rejected with conflict. A Plant event alone left a delayed Room command valid.
A 5500 ms delay caused actual controller rejection with expired, no Room revision
increment and browser Unconfirmed rather than execution. The test script
observed the firmware decision through a test-only serial marker.

## Interrupted saves · R03 and P03

Authenticated backend schedule requests reached the real controller save method.
The host asserted the board's hardware reset while paused before nvs_set_u64,
after nvs_set_u64 and before nvs_commit, and after commit but before returning.
The first recovered 07:00–17:00. The second and third recovered 07:01–17:02.
Every recovered revision matched its complete old or new pair. All interrupted
requests remained unconfirmed. This tests hardware reset at storage-operation
boundaries. It does not inject a supply cut inside a flash programming operation
or force NVS compaction.

## Watchdog and safe mode · R09 and R10

A deliberately stalled controller task stopped feeding the actual task watchdog.
The first three stalls reset in 5.84, 5.83 and 5.83 seconds to the startup marker,
with recorded reset cause 6 and persisted counts 1, 2 and 3. The third reset
entered safe mode with both commanded outputs OFF. Actual ON requests for both
channels were rejected as blocked. Connected backend state reported safeMode
true. A temporary active 00:00–23:59 schedule remained suppressed.

A fourth deliberate stall reset in 5.83 seconds, retained count 3 and restarted
the recovery interval. Full recovery timing and normal firmware restoration are
recorded in the final observations below.

The runner initially needed two corrections, distinguishing the startup banner
from status fields and allowing status retries during reboot initialization.
These were test-runner issues. No production controller defect was identified
in the completed checks.

## Final observations

The fourth reset kept the board in safe mode beyond the third reset's original
300-second deadline. Recovery occurred at 301.0 seconds after the fourth boot
marker, within the runner's polling resolution. Watchdog count cleared to zero,
the active schedule commanded Plants ON, and Room stayed OFF. The runner then
restored 07:00–17:00 and explicitly commanded both channels OFF.

All physical assertions passed on the completed run. The ordinary controller
simulation suite also passed. See [sanitized serial/test evidence](evidence/controller-physical-faults.log).
Tests crossed local midnight. Timing assertions used monotonic elapsed time.

The normal application was restored after the run. Its flashed hash verified.
The board rejected the test-stall USB command and reported DRY RUN, safe=0,
watchdogs=0, bridge=1, wifi=1 and wss=1. Post-restoration dashboard ON/OFF
commands, schedule edits/restoration, logout and mobile checks passed. Both
channels ended OFF with 07:00–17:00 saved. The checked lighting, Nginx, Docker,
x-ui and WireGuard services remained active.
The tests do not establish physical output behavior, NVS power-loss behavior
inside an SDK flash operation, or the cause of the original board's past resets.

Fault-build SHA-256 8308c182513ff7cd7a7e6d8d6045d67b6de0d6d9c1d26235efd6009fca656f75

Normal-build SHA-256 b5ed7dfb937f94c30646740513a7bb40f4bb8ed0ade296f5c0157d13a4ef837f
