# Protocol reply revision verification

R13, R14, P03 and P04 are affected. Every accepted or rejected well-formed
command reply includes currentRevision for the affected output or schedule.
The controller task captures it after the decision. Rejected requests preserve
the current revision. Applied commands and durable schedule saves report the
new revision. A snapshot remains the complete authoritative state.

The shared C++ codec host test verifies output and schedule applied/conflict
replies and expired requests with revision zero. The Go integration harness
checks forwarding of revision zero through the authenticated event stream.
Omitted revisions from older firmware remain compatible and appear as null.

This change is local source and test work. The board remains on its previously
verified dry-run firmware with relay outputs disabled. No flashing or deployment
was performed for this correction. Physical verification of the new field is
pending a coordinated firmware/backend update.

Validation passed for the C++ codec assertions, full Go suite, Go vet, and selected faultinject-build integration tests. Arduino-ESP32 compilation passed at 1,642,555 bytes of code and 61,416 bytes of static RAM. The image contains DRY RUN and lacks GPIO BENCH.

The correction was subsequently deployed and flashed to the replacement ESP32.
A complete private 4 MiB backup and application-partition check preceded writing
only the application at 0x10000. Esptool verified the flashed hash. Startup
reported DRY RUN, both channels OFF, safe=0, watchdogs=0 and saved schedule
revision 8. Wi-Fi/token configuration and HomeKit bridge provisioning survived.
Live reply results are recorded below.

All six physical reply assertions passed through authenticated browser SSE.
Room applied/rejected replies both carried currentRevision=1, Plants replies
carried 2 and schedule replies carried 9. Applied replies advanced the affected
revision once and stale-revision rejections preserved it. Both outputs ended
commanded OFF and schedule values remained 07:00–17:00. Lighting, Nginx, Docker,
x-ui and WireGuard remained active. Relay outputs stayed disabled.
