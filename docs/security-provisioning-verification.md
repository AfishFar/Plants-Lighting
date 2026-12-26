# Security and provisioning verification

These tests used the replacement ESP32 with the dry-run output driver and the
deployed lighting backend. Relay outputs remained disabled throughout.

| Requirement | Physical or live observation | Result |
| --- | --- | --- |
| R15 | Password reset invalidated a live session and rejected the previous password. Replacement owner login succeeded. | Passed |
| R15 | Device-token rotation disconnected the actual ESP32. The previous token returned HTTP 401. USB provisioning of the new 256-bit token and restart restored authenticated WSS. | Passed |
| R15 | A temporary dry-run diagnostic using NetworkClientSecure connected to the valid hostname with the production trust root, rejected a connection addressed by IP with the wrong hostname, and rejected the legitimate endpoint under an unrelated test CA. Probes sent no device token. | Passed at the ESP32 TLS-client boundary |
| R15 | Both original and replacement delivery credentials were absent from tracked files and Git history. Current credentials were absent from checked application logs and snapshot. Verifier was root:lighting 0640 and delivery file root:root 0600, inaccessible to the service. | Passed for audited secrets and files |
| P02 | Forged Origin and CSRF token returned HTTP 403. Logout invalidated the live session. | Passed |
| P02 | The real idle test was stopped at owner request. Inactivity expiry was changed to 10 minutes under D-077. | Timed verification deferred by owner |
| R18 | Wi-Fi credentials were replaced with a temporary non-existent network and persisted through restart. Restoring working credentials over USB restored actual Wi-Fi and WSS. This did not test association to a second functioning access point. | Passed for replacement/persistence/restoration |
| R18 | Pairing-reset request was canceled by status, then CONFIRM was rejected. Confirmed reset removed the HomeKit controller list while preserving Wi-Fi credentials, SRP verifier, device token, setup marker and schedule. | Passed |
| R18 | Original pairing/configuration was restored from a private NVS snapshot. After temporary diagnostic and normal firmware application-only updates, stored pairing and security values were retained. Owner verified Room ON/OFF in Apple Home without re-pairing. | Passed |
| R03, R18 | Malformed USB Wi-Fi/token/hostname/schedule/reset commands were rejected. Post-restoration live dashboard channel and schedule tests passed. | Passed for exercised cases |

The password and device token were intentionally left rotated. Current delivery
values are in the root-only VPS delivery file and a private copy under the
owner's local PlantsLighting application-data directory. No values are in this
report. HomeKit setup code and pairing identity were preserved after the reset
test.

The temporary diagnostic was built from the current source with relay GPIOs
disabled. The normal application was restored and its flash hash verified.
An initial restoration failed to enter download mode and succeeded on retry.
No persistent diagnostic firmware or backend fault mode remains.

Logical NVS comparisons excluded HomeSpan's expected REBOOTS counter. Reapplying
Wi-Fi changed unused string-buffer bytes while preserving the decoded credential
values. Schedule revisions advanced only during deliberate dashboard edit/restore
tests. Final values are 07:00–17:00, with both channels commanded OFF.

Original-board watchdog incidents, alternate-access-point association,
instrumented end-to-end latency and electrical commissioning are outside these
results. Cloudflare effective Full (strict) verification still lacks settings
access. Earlier report entries remain chronological and are superseded by these
specific observations.
