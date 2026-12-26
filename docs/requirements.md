# Requirements and acceptance criteria

Approved baseline 0.2 · [Decision log](decision-log.md) · [Architecture](architecture.md)

Each R row translates confirmed decisions into an acceptance test. P rows are additional criteria approved with baseline 0.1. D numbers refer to the decision log. R19 records owner acceptance under D-064. The [review matrix](#baseline-02-review-matrix) tracks observed results and open checks. Output state means the controller command. A bench measurement is independent of installed feedback.

**Working assumption (D-065).** Both relay inputs are active LOW (LOW = ON, HIGH = OFF). Q-023 remains open. R20 applies even while GPIOs are undriven.

## Verification method

| Stage | Method and evidence |
| --- | --- |
| S1 | Automated tests with controlled clocks and simulated messages. Save inputs, expected outcomes and assertions. |
| S2 | During development, keep mains disconnected (D-071). Before direct connection, check both inputs against ESP32 GPIO voltage and current limits. Confirm trigger polarity and capture relay control traces for R20 and R22. |
| S3 | Integration with Apple Home, dashboard, Nginx and ESP32. Record timestamps and redacted logs. |
| S4 | Inject faults using simulation or the isolated bench. Record recovery sequence and reset reason. |
| S5 | Supervised functional commissioning. Record each channel’s observed response. Use simulated loads while mains safety remains unresolved. Mark actual-load commissioning pending. |

For every test record requirement ID, build and board revision, conditions, observation and pass, fail or blocked result. A simulated result cannot close a physical measurement. D-059 and D-060 exclude electrical inspection and endurance testing. Long-term reliability and mains safety remain unverified.

## Controller and time

| ID | Decisions | Acceptance criterion | Stage |
| --- | --- | --- | --- |
| R01 | D-004–007, 017 | With defaults in Stockholm winter and summer, plant output is OFF before 07:00, ON from 07:00 and OFF from 17:00. Neither event changes the room output. | S1, S5 |
| R02 | D-007, 011 | Issue manual OFF at noon and ON at 20:00 in separate runs through each interface. OFF persists until next morning and ON through the next morning until 17:00 unless superseded. | S1, S3 |
| R03 | D-041–043 | Both editors accept 07:01–17:02. Reject equal, reversed, malformed and out-of-range times without changing saved values. Only one same-day period is stored. Read back identical times after power cycling. | S1, S3 |
| R04 | D-042 | At 18:00 extend OFF from 17:00 to 20:00. Turn ON immediately in automatic mode. Preserve a manual OFF until the next event or command. | S1 |
| R05 | D-015, 016, 018 | Restart with both channels ON and time unavailable. Both start OFF. A new room ON command changes only the room output. Plants remain OFF until time is valid. Once time is valid, verify plants follow the saved period at noon and at night with previous overrides cleared. | S4 |
| R06 | D-055 | Against an independent reference, absolute ON and OFF timing error ≤5 s with synchronization and ≤60 s through 24 h without synchronization while powered. Check boundary logic with simulated time. Physical 24 h accuracy remains unverified without drift evidence. | S1, S2 |
| R07 | D-016, 044, 056 | Simulate 48 h without Wi-Fi after synchronization. Observe two daily cycles, warning after 24 h and automatic time retry. No accuracy guarantee beyond 24 h. No physical lighting buttons. | S1, S4 |
| R08 | D-057, 058 | Jump 16:58 to 17:03 and apply OFF once. Skip a whole period and apply only its final event. Jump backwards across OFF after manual ON and preserve ON at the repeated event. Repeat with Stockholm clock changes. | S1 |
| R09 | D-039 | Stall lighting control and observe watchdog reset within 10 s, recorded cause and R05 recovery. Disconnect Wi-Fi and VPS separately for 60 s without a watchdog reset. | S4 |
| R10 | D-040 | Trigger three consecutive watchdog resets with healthy intervals under 300 s. Verify OFF on both channels, rejected ON requests, suspended schedule and connected fault report. A further reset restarts the 300 s recovery interval. After 300 healthy seconds apply R05. | S4 |

## Interfaces and operations

| ID | Decisions | Acceptance criterion | Stage |
| --- | --- | --- | --- |
| R11 | D-011–014, 051, 052 | Pair once using HomeSpan on Arduino-ESP32. Verify one switch and one light independently while WSS is connected and with VPS disconnected. Record whether Siri’s general lights command leaves the switch unchanged. | S3 |
| R12 | D-019, 020, 054 | Ping every 5 s. Suppress pongs for 15 s or close the connection. At timeout or close mark offline, disable controls and reject requests. Reconnect automatically and enable only after authentication and fresh output states. Observe zero replayed commands. | S3, S4 |
| R13 | D-021, 022 | Show Pending until matching applied confirmation. Drop confirmation and observe Unconfirmed at 5 s plus a state request and zero command retries. No claim of physical lamp feedback. | S3, S4 |
| R14 | D-023, 024 | Reject a delayed request superseded on its channel even by a same-state event. A change on the other channel alone does not invalidate it. Reject requests aged 5 s or more. Late confirmation never reverses execution. | S1, S4 |
| R15 | D-025–027 | Only the owner account can access dashboard data and controls. Reject invalid login, missing or revoked device token and invalid server certificate or hostname. Verify a replacement random 256-bit token works and secrets are absent from logs and Git. | S1, S3 |
| R16 | D-045–049, 072, 075 | Verify HTTPS and WSS on lighting.mintech64.pro via Nginx on 443, valid certificate, successful renewal dry run and throttled repeated login failures. Verify systemd launches the native Go executable directly under a dedicated non-root account and the backend is unreachable directly from outside. Demonstrate boot start, crash restart, log rotation and rollback. | S3, S4 |
| R17 | D-050 | Restart backend with controller offline. Verify timestamped last-known states, last change per channel, schedule and last contact survive. No historical event list. Reconnect and verify fresh controller data replaces snapshot without output writes. | S4 |
| R18 | D-028, 029, 041, 053 | Set Wi-Fi, VPS address, token and schedule over USB. Verify persistence through restart and routine USB firmware update including HomeKit pairing. Cancel pairing reset with no changes, then confirm and verify only pairings clear. No dashboard reset or OTA update path. | S2, S3 |

## Hardware and commissioning

| ID | Decisions | Acceptance criterion | Stage |
| --- | --- | --- | --- |
| R19 | D-001, 008, 032, 035, 064 | Power the AZ-Delivery ESP32-WROOM-32 development board via Micro-USB from the 5 V, 2 A adapter and supply the dual relay module from the board’s 5 V pin and GND. Accepted on the owner’s reported multimeter voltage check. No further power-path verification required. | S2 · owner accepted |
| R20 | D-038, 071 | Capture both channels during power-up, reset, brownout reset and USB flashing. Previously energized coils release on reset. Zero unintended relay activations before a permitted command. | S2, S4 |
| R21 | D-009, 030–034 | Confirm design record specifies one dry indoor enclosure, one mains plug and two independently single-pole switched outlets. Demonstrate all four ON/OFF combinations with isolated test loads. Record actual-light results separately if available. | S2, S5 |
| R22 | D-066, 067, 071 | With mains disconnected and scheduling inactive, start with both channels OFF. Command each channel ON then OFF separately. Only GPIO 25, IN1 and relay 1 shall change for plant commands. Only GPIO 26, IN2 and relay 2 shall change for room commands. | S2 |

## Shared VPS deployment

Apply R15, R16 and P02 alongside R23–R25. Use the [shared host constraints](architecture.md#shared-vps-constraints-d-072) for D-072 through D-075. Record the following evidence during deployment.

- **R16 and R25.** Verify a dedicated lighting site and certificate, DNS-01 with a separate zone-scoped token readable only by root, and the existing Certbot timer and reload hook. Limit the renewal dry run to the lighting certificate. Confirm existing certificates, shared Nginx maps and zone-wide Cloudflare settings are unchanged.
- **R23.** Compare redacted service health, listeners, firewall policy, disk and memory before and after the change and rollback. Include PhotoPrism indexing peaks in the resource review. Preserve Docker workloads, NAS connectivity and the NAS guard. Avoid host restarts and package reinstalls.
- **R24 and R15.** Confirm the VPN cannot reach a lighting TCP listener. Verify Go rejects unauthorized lighting operations even when requests arrive through the permitted socket.

| ID | Decisions | Acceptance criterion | Stage |
| --- | --- | --- | --- |
| R23 | D-072 | Compare before deployment, after deployment and after rollback. Require zero new public ports, unchanged firewall rules and existing site configurations, and no new failures in existing web, VPN, database, NAS and guard checks. Record any pre-existing failures separately. Require a passing Nginx syntax check before each reload and a finite lighting log retention limit. | S3, S4 |
| R24 | D-073 | At startup and after service restart, confirm Go listens only on a Unix domain socket. Verify dashboard and device WebSocket access through Nginx, zero Go backend TCP listeners and a permission denial for an unrelated unprivileged user connecting to the socket. | S3, S4 |
| R25 | D-074 | Verify proxied DNS and effective Full (strict) TLS for lighting.mintech64.pro. Through Cloudflare, confirm authenticated dashboard updates and a successful authenticated WebSocket upgrade on /ws/device (HTTP 101). From outside Cloudflare, direct origin requests with the lighting hostname and TLS SNI must reach neither endpoint, even with spoofed forwarding headers. | S3 |

## Additional approved criteria

| ID | Acceptance criterion | Stage |
| --- | --- | --- |
| P01 | Under healthy local Wi-Fi and VPS connectivity, each of ten commands per channel appears in Apple Home and the open dashboard within 2 s of ESP32 application. | S3 |
| P02 | Through Cloudflare, verify two independent client addresses have separate failure counters and forged forwarding headers cannot reset a counter. Reject unauthenticated writes and forged cross-site requests. After five failed logins per source in 60 s throttle further attempts for 60 s. Invalidate sessions on logout, password reset and 30 min inactivity. | S1, S3 |
| P03 | Reject stale schedule revisions and expired edits. Interrupt a save and verify that the recovered schedule is either the complete old pair or the complete new pair. | S1, S4 |
| P04 | When time uncertainty prevents proving a request is under 5 s old, reject it. With an unavailable clock, block plant ON until synchronized. Verify local room commands still work outside safe mode. | S4 |

## Baseline 0.2 review matrix

Updated 25 December 2026. The criteria, decisions and required stages above remain unchanged. P01–P04 retain approval under D-061. **Partial** means a subset was observed on the physical ESP32 with relay outputs disabled. **Open** means the required physical or integration evidence is still missing, even where simulation passed.

The subsequent [VPS verification](vps-verification-2026-12-25.md) records
backend deployment and simulated device results for R15–R17, R23–R25 and P02.
The physical and live-browser checks listed there remain open.

See the [physical test report](esp32-dry-run-2026-12-25.md), [serial evidence](evidence/2026-12-25-serial.csv), [simulation results](../firmware/README.md#verification-against-baseline-02) and [architecture](architecture.md). The [controller](../firmware/Lighting/Controller.cpp) owns the schedule and override. The [device layer](../firmware/Lighting/Device.cpp) handles USB, network time and Apple Home. The [remote command interface](../firmware/Lighting/RemoteControl.h) has no live WSS transport.

| ID | Status and evidence | Remaining acceptance checks |
| --- | --- | --- |
| R01 | Partial. S1 winter and summer logic passed. Dry run observed temporary ON/OFF and default winter OFF with Room unchanged, plus ON/OFF during a short WAN outage. | Observe default 07:00 ON, summer boundaries and S5 load response. |
| R02 | Partial. S3 Apple Home OFF then ON, followed by automatic override release at 17:00. Offline HomeKit commands and override release at a temporary scheduled start also passed. | Run separate noon OFF and 20:00 ON cases through the following events on each interface, including same-state events. |
| R03 | Partial. USB accepted the valid pair, rejected five invalid pairs, retained rev 1 through reset and rev 2 through power loss. [Nondefault power-cycle evidence](evidence/2026-12-25-nondefault-power-cycle.log) confirms 07:01–17:02 rev 9 survived 17.5 s USB absence. Original pair restored and read twice at rev 10. | Repeat validation and shared persistence through the dashboard. |
| R04 | S1 passed. Live edits immediately recalculated the automatic state. | The physical run did not repeat the exact 18:00 extension or edit under manual OFF. |
| R05 | Functional dry-run cases passed. [Active-period restart](evidence/2026-12-25-active-restart.log) confirmed both ON with override, both OFF while waiting, then Plants ON automatically and Room OFF after sync. Earlier outside-period restart and pre-sync Room/Plants command checks also passed. | Literal noon/night repetitions were not run. Active/inactive periods were exercised with temporary and default schedules. Electrical startup traces remain separate under R20. |
| R06 | Partial. Three synchronized changes and two short-outage boundaries first appeared within 1 s on the PC. | Establish ±5 s against an independently verified reference and ±60 s after 24 h powered without synchronization. |
| R07 | Partial. S1 simulated two offline cycles and warning. [Short WAN outage](evidence/2026-12-25-offline-home.log) retained local control and one scheduled ON/OFF cycle while Wi-Fi stayed connected. | Verify powered 48 h Wi-Fi outage, 24 h warning, retry and recovery on the board. |
| R08 | S1 passed for clock skips, repeats and both Stockholm clock changes. | No physical clock jumps were exercised. The specified stage is simulation. |
| R09 | Open. Sampled watchdog count stayed zero. | Inject a controller stall, measure reset time and cause, check recovery and separate 60 s Wi-Fi and VPS outages. |
| R10 | Open. S4 state logic simulated. | Induce repeated watchdog resets, verify inhibition, fault report and restart of the 300 s recovery timer. |
| R11 | Partial. S3 local pairing and four independent commands passed without WSS, including [control after original firmware restoration](evidence/2026-12-25-restored-home.log) using the existing pairing. Four independent commands also passed during the observed WAN outage. | Test concurrent WSS, controlled VPS disconnection and Siri general lighting behavior. |
| R12, R13 | Open. No live web transport. | Exercise ping timeout, disconnect, authenticated resync, no replay, matching confirmations and 5 s unconfirmed handling. |
| R14 | S1 controller checks passed. | S4 delayed, superseded and expired requests and late confirmations across the integrated path. |
| R15, P02 | Open. Local Wi-Fi provisioning does not exercise dashboard security. | Verify owner access, tokens, certificates, secret handling, sessions, cross-site defenses and proxy-aware throttling. |
| R16, R23–R25 | Open. No deployment in this run. | Verify TLS renewal, service lifecycle, Unix socket isolation, Cloudflare routing and origin restrictions, coexistence and rollback. |
| R17 | Open. No backend snapshot test. | Restart offline, retain last-known data and reconcile without writes. |
| R18 | Partial. USB upload, Wi-Fi restart, schedule persistence, confirmed pairing reset and re-pairing observed. Single-reset recovery retained schedule rev 4, automatically reconnected Wi-Fi and preserved paired mDNS status. Temporary application upload and original-slot restoration retained Wi-Fi, paired status and schedule rev 4, with flash hashes verified. Post-restoration Apple Home control passed for both channels using the existing pairing, with Wi-Fi and schedule unchanged. Offline schedule test restored rev 8. Subsequent full power cycle retained nondefault pair rev 9, then restored 07:00–17:00 at rev 10. Active-period restart retained temporary rev 11, then restored the original pair at rev 12. | Test Wi-Fi replacement, VPS settings and token, reset cancellation and complete configuration retention. Verify USB-only restrictions. |
| R19 | S2 owner accepted under D-064. | No additional power-path checks required. Acceptance does not cover R20 or Q-023. |
| R20 | Open. Dry-run resets and flashing supplied no electrical traces. | Capture both channels during startup, reset, brownout and flashing. Check coil release and unintended pulses. |
| R21 | Open. All four commanded combinations observed. | Verify enclosure and outlet design, isolated loads and S5 commissioning. Actual loads blocked while mains safety remains unresolved. |
| R22 | Open. S1 pin mapping simulated. | Resolve Q-023, then verify GPIO 25/26, IN1/IN2 and coil isolation with mains disconnected. |
| P01 | Open. Serial receipt times alone cannot establish client latency. | Measure both clients for ten commands per channel under healthy connectivity. |
| P03 | S1 stale, expired and failed saves simulated. | S4 interrupt a real save and verify recovery of one complete pair. |
| P04 | Partial. [Delayed-NTP evidence](evidence/2026-12-25-pre-sync.log) shows Room ON/OFF accepted and two Plants ON requests rejected before sync. Plants ON/OFF accepted after sync. S1 exercised unavailable time. | Verify remote request rejection when age under 5 s cannot be established. Local clock checks passed on the instrumented board. |

Latest WSS implementation and physical dry-run results are recorded in
[ESP32 WSS verification](esp32-wss-verification.md). This supplements the older
review matrix for R03, R09, R11–R15, R17–R18 and P03. Unverified checks remain open.
