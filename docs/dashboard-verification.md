# Dashboard verification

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
