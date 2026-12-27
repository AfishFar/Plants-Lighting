# Device protocol version 1

The controller connects to `/ws/device` with an Authorization Bearer token after
verifying TLS and the hostname. Browser origins are rejected on this endpoint.
Messages are JSON with `version: 1` and `type`. The server sends `hello` with a
random numeric session and `state_request`. Every device message carries that
session. The device sends a complete `snapshot` before controls become available.

The snapshot contains plant and room objects with `on`, `revision` and
`changedAt` (RFC 3339 or null), a schedule with `start`, `end` and `revision`,
and boolean `override`, `clockValid`, `clockWarning` and `safeMode`.
The server assigns `lastContact` on receipt. State is commanded output only.
Send a `ticket` message each second with the device-issued monotonic ticket.
The controller retains five recent tickets and rejects any aged 5000 ms or more.
Ticket age is checked on the controller, including across sessions.

The server sends `command` with `id`, `session`, `ticket`, `channel` (plant or
room), `on` and `expectedRevision`. A `schedule` message carries the complete
schedule pair and its expected revision. The device returns `applied` or
`rejected` with the matching id and optional reason after applying or durably
saving. On either result the server requests a fresh snapshot. A five-second
timeout requests state without resending the write. Reconnect starts a new
session and never replays commands. WebSocket pings occur every five seconds;
missing pongs for fifteen seconds close the connection.

The current firmware exposes the local validation interface in
`RemoteControl.h`. Its live transport and this wire format still require
integration and hardware verification.

## Browser freshness and integration tests

GET /api/state and state events include an opaque freshness value inside
the state object when a ticket is available. The event stream announces each
new ticket as {"type":"freshness","key":"<opaque value>"}. Include the value
available at submission as "freshness" alongside the explicit "revision" on
both command and schedule POSTs. Each value selects the original device ticket.
The backend retains at most five grants for less than five seconds and clears
them on session replacement. The ESP32 still checks age from actual issuance.
Deploy the embedded client and server together. Refresh older dashboard tabs.

Run from backend with Go installed.

    go test -count=1 -shuffle=on -timeout 60s -v ./...
    go vet ./...

The scripted ESP32 in simulator_test.go uses temporary credentials, isolated
state and loopback TLS. Tests drive ticket issuance, clock advancement, device
decisions and faults explicitly. The suite needs no VPS access or physical board.
The separate live_smoke.py script uses production credentials and is outside
this suite. Running it can replace a connected controller and overwrite state.

| Test | Expected behavior |
| --- | --- |
| TestR12Heartbeat | Suppress pongs, observe repeated pings and offline transition near 15 seconds |
| TestR12SessionTakeover | Replace a connected peer, invalidate pending IDs and old grants, expire the sixth-oldest grant |
| TestR13LostConfirmation | Drop acknowledgement, observe unconfirmed at five seconds, request state once, ignore late reply |
| TestR14P03P04 | Preserve original ticket, accept at 4999 ms, reject at 5000 ms, distinguish channel revisions, reject invalid and stale edits |
| TestR12R17Recovery | Close with pending command, recreate server from disk, report offline, accept fresh snapshot without replay |
| TestR15P02Rotation | Reject absent and wrong tokens, invalidate old sessions and reject replaced device token |
| TestSecurity | Verify throttle, cookie flags, origin, CSRF, logout and idle expiry |
| TestPeriodAndAtomicFile | Check schedule formatting and preservation of old state on failed write |

These are simulated backend checks. They do not measure hardware timing,
exercise firmware storage or verify production browser and proxy behavior.

Replies include currentRevision for the affected output or schedule, captured on the controller task after the decision. Zero is valid. The backend forwards this value. Omitted values from older firmware remain null for compatibility.

Accepted tickets from a ready device update and atomically persist lastContact even when lighting state is unchanged. Freshness events include lastContact for the dashboard. No output revision changes during a contact update.
