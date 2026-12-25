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
