# Restart, schedule persistence and snapshot recovery

Tests used the actual replacement ESP32 with relay outputs disabled. A private
full 4 MiB backup preceded application-only test firmware installation. The
temporary LIGHTING_FAULT_TEST build provided local USB commands. The normal
firmware was restored afterward, its hash verified, and test commands rejected.

## Restart behavior · R05

Both channels were commanded ON before each reset. Startup reported both OFF,
time unavailable and the previous plant override cleared. A local Plant ON
request before synchronization was rejected. A local Room ON request succeeded
while Plants stayed OFF. After synchronization the plant schedule resumed,
retaining only the newly issued Room command.

A separate active-period restart with no new Room command yielded Plants ON
and Room OFF. An inactive-period restart yielded both OFF. These runs used
temporary 00:00–23:59 and 00:00–00:01 schedules at the actual nighttime clock.
They exercise active/inactive decisions, not a literal noon observation.
See [restart evidence](evidence/restart-recovery.log).

## Persistence and validation · R03

The dashboard saved 07:01–17:02 at revision 27. The owner unplugged USB and
reconnected it. The monitor observed USB absence for 20.4 seconds. After boot,
USB status and the authenticated backend readback both retained the complete
pair and revision 27. Equal, reversed, malformed and out-of-range schedules
were rejected by the actual USB editor and deployed API without changing the
saved schedule. The original 07:00–17:00 period was restored at revision 28.

## Backend recovery · R17

Temporary device-token revocation kept the actual ESP32 offline without
changing browser credentials. The complete cached snapshot matched the private
disk file. A backend restart while authentication was blocked retained both
output values, output revisions, change timestamps, schedule/revision,
override, clock health, safe-mode flag and lastContact exactly.

A local Room OFF command was applied while disconnected. After restoring the
original verifier, fresh controller data replaced cached Room ON with OFF.
Room advanced by exactly one revision, while Plant and schedule values and
revisions were unchanged. This demonstrated reconciliation without output or
schedule replay. The temporary verifier was removed in cleanup.
See [snapshot evidence](evidence/snapshot-recovery.log). The suite passed before
and after the contact-timestamp correction.

## Contact timestamp correction

The tests exposed an implementation gap. Valid authenticated device tickets
advanced while lastContact stayed unchanged until an output/schedule snapshot.
The backend now atomically persists the current contact timestamp on each
accepted ticket from a synchronized connection and forwards it in freshness
events. The dashboard updates its contact label without changing output states.
Queued snapshots remain immutable to protect concurrent event-stream readers.

The new regression checks verify timestamp advancement, durable readback,
unchanged output/schedule data and snapshot immutability. All nine Go tests
passed on the VPS and Go vet passed. The focused real-browser contact test
passed, including compatibility with older freshness events without timestamps.
The updated backend and versioned dashboard asset were deployed. Actual ESP32
traffic then advanced lastContact continuously with unchanged outputs.

## Environment and final state

The laptop exhausted its default socket pool while PublicWiFiService held
roughly 14,600 socket entries. Explicit source ports allowed HTTPS and SSH to
continue without changing that service. Windows localhost test-server creation
was blocked by this condition, so the complete Go suite ran as a Linux test
binary on the VPS. The broader browser suite could not start its localhost
server. The changed browser contact behavior was tested using an isolated
request-intercepted page in real Chrome.

Final serial status reported DRY RUN, both channels OFF, override=0,
time=synced, safe=0, watchdogs=0, schedule 07:00–17:00 rev=28, bridge=1,
wifi=1 and wss=1. The updated production backend is running. Existing checked
services were active, and firewall and Nginx-site comparisons were unchanged.
Relay outputs remained disabled throughout.

The real ten-minute inactivity test remains deferred by owner request.


## Reproduction

The restart runner is firmware/tests/physical_restarts.py. It requires the
explicit dry-run fault-test build, a private credentials file, serial port and
log path. It leaves 07:01–17:02 saved and writes the expected schedule beside
the log for a manual USB power-cycle check. Restore the original schedule and
normal firmware after testing.

The backend runner is backend/webtest/snapshot_recovery.py. It additionally
requires authorized root SSH access using the existing local key. It temporarily
replaces only the lighting device verifier and restores it in finally cleanup.
It requires the fault-test USB local command path to create a different
controller state while WSS is disconnected. It does not flash firmware.
