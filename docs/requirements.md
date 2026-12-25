# Requirements and acceptance criteria

Approved baseline 0.1 · [Decision log](decision-log.md) · [Architecture](architecture.md)

Each R row translates confirmed decisions into an acceptance test. P rows are additional criteria approved with baseline 0.1. D numbers refer to the decision log. R19 records owner acceptance under D-064. Other tests remain pending. Output state means the controller command. A bench measurement is independent of installed feedback.

## Verification method

| Stage | Method and evidence |
| --- | --- |
| S1 | Automated tests with controlled clocks and simulated messages. Save inputs, expected outcomes and assertions. |
| S2 | Low-voltage bench tests with mains disconnected. Capture relay control traces on the actual board. |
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
| R05 | D-015, 016, 018 | Restart with both channels ON and time unavailable. Both remain OFF until valid time or a new room command. Once time is valid, verify plants follow the saved period at noon and at night with previous overrides cleared. | S4 |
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
| R16 | D-045–049 | Verify HTTPS and WSS on one Nginx hostname on 443, valid certificate, successful renewal dry run and throttled repeated login failures. Go backend runs non-root under systemd, unreachable directly from outside. Demonstrate boot start, crash restart, log rotation and rollback. | S3, S4 |
| R17 | D-050 | Restart backend with controller offline. Verify timestamped last-known states, last change per channel, schedule and last contact survive. No historical event list. Reconnect and verify fresh controller data replaces snapshot without output writes. | S4 |
| R18 | D-028, 029, 041, 053 | Set Wi-Fi, VPS address, token and schedule over USB. Verify persistence through restart and routine USB firmware update including HomeKit pairing. Cancel pairing reset with no changes, then confirm and verify only pairings clear. No dashboard reset or OTA update path. | S2, S3 |

## Hardware and commissioning

| ID | Decisions | Acceptance criterion | Stage |
| --- | --- | --- | --- |
| R19 | D-008, 032, 035, 064 | Power the ESP32 via Micro-USB from the 5 V, 2 A adapter and supply the dual relay module from the board’s 5 V pin and GND. Accepted on the owner’s reported multimeter voltage check. No further power-path verification required. | S2 · owner accepted |
| R20 | D-038 | Capture both channels during power-up, reset, brownout reset and USB flashing. Previously energized coils release on reset. Zero unintended relay activations before a permitted command. | S2, S4 |
| R21 | D-009, 030–034 | Confirm design record specifies one dry indoor enclosure, one mains plug and two independently single-pole switched outlets. Demonstrate all four ON/OFF combinations with isolated test loads. Record actual-light results separately if available. | S2, S5 |

## Additional approved criteria

| ID | Acceptance criterion | Stage |
| --- | --- | --- |
| P01 | Under healthy local Wi-Fi and VPS connectivity, each of ten commands per channel appears in Apple Home and the open dashboard within 2 s of ESP32 application. | S3 |
| P02 | Reject unauthenticated writes and forged cross-site requests. After five failed logins per source in 60 s throttle further attempts for 60 s. Invalidate sessions on logout, password reset and 30 min inactivity. | S1, S3 |
| P03 | Reject stale schedule revisions and expired edits. Interrupt a save and verify that the recovered schedule is either the complete old pair or the complete new pair. | S1, S4 |
| P04 | When time uncertainty prevents proving a request is under 5 s old, reject it. With an unavailable clock, block plant ON until synchronized. Verify local room commands still work outside safe mode. | S4 |
