# System architecture and interfaces

Approved baseline 0.1 · [Concept](system-concept.md) · [Requirements](requirements.md)

## Approved structure

```text
Apple Home ── local HomeKit ─────┐
USB serial configuration ────────┤
Network time ── SNTP ────────────┤
                                 ▼
                      ESP32 control logic ── two outputs ── relay module
                                 │
                        outbound WSS on 443
                                 │
                                 ▼
Browser ── HTTPS on 443 ────── Nginx ── private Go service ── last-known snapshot
```

The ESP32 owns scheduling, overrides, safe mode and the commanded state. The VPS authenticates access and forwards requests. A backend restart has no authority to set outputs. The ESP32 initiates each connection through the home router. The same VPS hostname serves both HTTPS and WSS.

## Internal design

Use one controller task to serialize events from HomeSpan, the clock, the WSS client and the USB configurator. Independent network tasks must allow control progress without connectivity. Feed the watchdog only on evidence of control progress. Track reset causes and consecutive watchdog failures independently of wall time. Use monotonic time for stability timers.

| Priority | Rule |
| --- | --- |
| 1 | Hardware defaults OFF during startup, reset and flashing. Safe mode suppresses all ON actions and scheduled transitions. |
| 2 | In normal mode, block plant activation until time is valid. Room control can operate independently. |
| 3 | Process a due schedule boundary before evaluating a simultaneous web request. Advance the plant revision even on a same-state event. |
| 4 | Serialize accepted manual commands per channel. A fresh manual command following a boundary can override it. |
| 5 | Publish the resulting state to HomeKit and the VPS. Never turn a state notification into a new control request. |

Use UTC internally and Stockholm civil time for scheduling. Track processed boundaries by schedule revision, local date and event type. Apply D-057 and D-058 to skipped and repeated times, including seasonal transitions. A spring gap containing both boundaries ends OFF without a brief ON. Save schedule pairs together in NVS and preserve active overrides as specified in D-042.

## Interface contracts

| Interface | Contract |
| --- | --- |
| Apple Home | [HomeSpan](https://github.com/HomeSpan/HomeSpan) bridge with independent Switch and Lightbulb services. Expose only binary On characteristics for lighting control. Pair using a unique device setup code provisioned locally. Treat the DIY bridge as uncertified. |
| USB | Local actions to provision credentials, read redacted status, replace configuration, edit schedule and explicitly confirm pairing reset. Keep secrets out of echo and logs. Disconnect the mains plug for servicing. |
| Device WSS | Path /ws/device. Verify certificate chain and hostname before presenting the token in an authorization header. Authenticate every connection. Use a new connection identifier and request a full snapshot on reconnect. Retry with increasing delay capped at 30 s plus jitter. |
| Browser | HTTPS session for login, logout, state, explicit ON/OFF requests and schedule edits. Push updates through an authenticated event stream. Show connection, last contact, each reported output and change time, plant override, next event, clock warning and safe mode. Disable writes on stale connections. |
| Service | Bind Go to loopback under systemd. Nginx forwards WebSocket upgrades and HTTPS requests. Embed static dashboard files in the executable. Store latest snapshot as an atomically replaced private file. Never persist pending commands. |
| Relay module | Two independent binary control outputs. Pin choices, trigger polarity, input voltage and jumper arrangement remain open. No installed contact feedback. |

### Message semantics

Use versioned JSON messages. A snapshot carries connection ID, per-channel revision, commanded values, change times, schedule and revision, override, clock health and fault status. Mark unavailable timestamps unknown. A write carries a unique request ID, connection ID, expected revision, explicit desired value or complete schedule pair, and expiry information. Return applied or rejected with matching ID, reason and current revision. Report applied only after output update or durable schedule save. Discard obsolete responses and refresh on conflict. Keep command expiry separate from the browser acknowledgement timeout.

**Command timing.** The agreed ±5 s scheduling tolerance cannot establish command age against another machine’s clock. Use short-lived device-issued freshness identifiers tied to a monotonic timer. The browser attaches the latest identifier already received before submission. The ESP32 rejects identifiers aged 5 s or more, including across reconnects. Refresh identifiers every second while the dashboard is active. This bounds total command age conservatively and can reject a delayed command early. The browser still times out at 5 s. Heartbeat monitoring remains independent.

### Security and maintenance

Use a maintained password hashing library with Argon2id and a unique salt. Use a separate device token verifier, secure random session identifiers, Secure/HttpOnly/SameSite cookies, origin and CSRF checks, login throttling and administrator-only password recovery on the VPS. Invalidate sessions on reset. Redact authorization headers. Restrict service files to the service account. USB provisioning does not guarantee flash confidentiality against physical access.

Pin compatible HomeSpan and Arduino-ESP32 releases and Go dependencies. Record build versions, available memory during simultaneous HomeKit and TLS activity, reset cause and connection failures. Preserve the previous working executable and firmware image for manual rollback. Keep application logs bounded and separate from user-facing state.

## Unresolved evidence and safety limits

- **Q-023** remains open. Obtain the exact module revision or characterize it with mains disconnected. Verify 3.3 V input compatibility, polarity, coil suppression, and reset behaviour. A 5 V coil label cannot establish those properties.
- **R19 · D-064.** The owner accepted the Micro-USB supply and 5 V header arrangement after a voltage check. This leaves GPIO compatibility and R20 startup behaviour separate from power acceptance.
- **230 V protection** remains unverified. The photograph suggests exposed strands. Keep mains disconnected. The design must address touch protection, conductor retention, strain relief, overcurrent protection, separation of mains from accessible USB and low-voltage circuits, and continuity of protective earth where applicable. Plug type, insulation ratings, allowable spacing, protection ratings and load suitability remain unresolved. No electrical inspection or endurance test is included. This draft cannot establish readiness for mains operation.
- **Deployment** still needs the actual hostname, DNS, Nginx port availability, certificate renewal mechanism and VPS environment confirmed. Verify local 2.4 GHz Wi-Fi and multicast discovery. No server changes have been made.
- **Approved choices** include P01–P04, event ordering, message freshness, dashboard transport, security defaults and storage. Hardware evidence remains pending independently of document approval.
