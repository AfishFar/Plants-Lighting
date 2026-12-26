# Dashboard verification

This report retains chronological observations. For consolidated current status,
use the [current requirements matrix](requirements.md#current-verification-matrix).
Later entries supersede earlier blockers and describe the replacement board.


The responsive dashboard was developed and deployed with a previous executable
retained under /root/dashboard-release/previous. Go tests passed. Browser tests
exercise confirmation ordering, five-second unconfirmed handling without retry,
schedule validation and draft preservation, revision conflicts, stale tickets,
offline state, stream reconnect, clock and safe-mode controls, logout, session
expiry and narrow-screen layout.

The board initially reported DRY RUN and wss=1. During final live browser
verification the controller was offline and COM8 was absent. Live command and
schedule interaction with the physical ESP32 remains blocked by device
availability. No relay outputs were enabled. The deployed dashboard disables
controls while the controller is offline.

Affected criteria are R03, R12–R17, P02–P04 and the shared VPS checks R23–R25.
Simulation cannot close physical integration, Apple Home latency, certificate
negative tests or interrupted firmware storage checks.

A subsequent physical-board attempt detected DRY RUN, wss=1 and safe mode with
watchdogs=3. Browser checks confirmed both ON controls disabled and both OFF
controls available. Full command testing was blocked when serial writes timed
out and Windows returned device-not-functioning error 31 for COM8. A USB device
restart was denied by Windows. The source of the three watchdog resets remains
unresolved. No GPIO-enabled image was installed.

The replacement was subsequently provisioned using Wi-Fi credentials recovered
from the private original-board backup and the existing device token. A fresh
unique HomeKit code was generated and retained outside Git. Physical status
confirmed DRY RUN, safe=0, watchdogs=0, bridge=1, wifi=1, wss=1 and minimum
free heap 86888 bytes.

Live Chrome dashboard tests then passed both channels ON and OFF, confirmed
fresh reported states, schedule 07:01–17:02 and restoration to 07:00–17:00,
mobile layout and logout. A backend restart expired the browser session.
Signing in again restored enabled controls after the physical ESP32 reconnected.
The final tests left both commanded outputs OFF and the original schedule saved.
No relay outputs were enabled. These observations resolve the device-availability
blocker above. Concurrent Apple Home interaction and P01 latency remain unverified.

Concurrent HomeKit and dashboard testing subsequently passed on the replacement
board with relay outputs disabled. Serial status reported DRY RUN, safe=0,
watchdogs=0, bridge=1, wifi=1, wss=1 and minimum free heap 81800 bytes.
Owner-operated Apple Home changes were observed in the live Chrome dashboard in
all four combinations, ON/OFF, ON/ON, OFF/ON and OFF/OFF. Dashboard commands
then set both channels ON and later both OFF, with matching ESP32 confirmations.
The owner confirmed both corresponding states in Apple Home. Final commands
are OFF/OFF. R11 concurrent WSS interaction passed for this run. P01 remains
open because ten commands per channel and device-to-client timing were not
measured. Siri general-lights behavior and controlled VPS-disconnection HomeKit
testing were not exercised in this run.

The subsequent physical integration run completed ten dashboard commands per
channel with Apple Home open. Browser submission-to-confirmed-state elapsed
times were Plants 201–538 ms (median 239.5 ms) and Room 167–330 ms (median
256 ms). The owner observed every Apple Home change within approximately
two seconds. P01 has supporting evidence, but remains partially verified because
device application timestamps and Apple Home receipt timestamps were not
instrumented on a shared timebase.

A controlled lighting-backend outage preserved HomeKit operation. Serial
observed all four combinations with wss=0, bridge=1, wifi=1, safe=0 and
watchdogs=0. The owner confirmed normal response. After backend restoration,
the ESP32 automatically reconnected following its bounded retry delay, and
dashboard channel commands and schedule edits passed again. Schedule was
restored to 07:00–17:00 and both channels OFF. Other checked shared services
remained active. Relay outputs remained disabled throughout.

R11 local HomeKit during VPS disconnection passed. R12 closure and automatic
resynchronization passed. Missing-pong and lost-confirmation fault injection
remain covered by simulation rather than this physical run. Siri results are
recorded separately when available.

The owner confirmed Siri's general lights command operated Room while Plants
remained OFF, then completed the general lights OFF command. This closes the
observational Siri check for R11 on the current Apple Home setup.

Physical ESP32 fault tests passed using an explicitly tagged faultinject backend
build. The normal build compiles both fault controls to false. Root-owned marker
files enabled the faults temporarily. No firmware or GPIO settings changed.

The backend discarded one actual applied confirmation from the ESP32. The
dashboard showed Unconfirmed after its five-second deadline and requested fresh
state. Only one browser command was sent and the room revision advanced once.
The test's final elapsed reading was 6113 ms after an additional one-second
observation interval. Reported state correctly showed ON despite the lost
confirmation. An explicit OFF command then restored the room state.

The backend ignored valid incoming pongs from the physical ESP32, simulating
lost pongs at the server receive boundary. It closed the connection at its
15-second read deadline, showed the controller offline and disabled controls.
Removing the fault allowed automatic reconnect and fresh-state synchronization.
The room remained OFF with the expected revision, establishing zero replay.
This exercises the actual device connection but does not suppress frames on the
ESP32 radio or inject network packet loss.

All marker files were removed. The previous production executable was restored
with matching SHA-256 hashes. Lighting, Nginx, Docker, x-ui and WireGuard were
active. Post-restoration browser command and schedule tests passed and left
both channels OFF with 07:00–17:00 restored. Relay outputs remained disabled.

Run backend/webtest/physical-faults.cjs only after installing a temporary backend
built with -tags faultinject and verifying a physical dry-run device is online.
It uses private VPS credentials through SSH and removes markers on exit.
Restore the normal executable after testing. The script does not perform that
deployment or restoration itself.
