# System architecture and interfaces

Approved baseline 0.2 · [Concept](system-concept.md) · [Requirements](requirements.md)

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
Browser ── HTTPS on 443 ──── Cloudflare ── TLS ── Nginx ── Unix socket ── Go ── last-known snapshot
```

The ESP32 owns scheduling, overrides, safe mode and the commanded state. The VPS authenticates access and forwards requests. A backend restart has no authority to set outputs. The ESP32 initiates each connection through the home router. The dashboard uses https://lighting.mintech64.pro and the ESP32 connects to wss://lighting.mintech64.pro/ws/device.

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
| Service | Run the native Go executable directly under systemd (D-075) with a Unix domain socket as its only listener (D-073). Nginx forwards WebSocket upgrades and HTTPS requests. Embed static dashboard files in the executable. Store latest snapshot as an atomically replaced private file. Never persist pending commands. |
| Relay module | Plant lighting uses GPIO 25 → IN1 → relay 1. Room lighting uses GPIO 26 → IN2 → relay 2 (D-066, D-067). Assume both inputs are active LOW (LOW = ON, HIGH = OFF) per D-065. The jumper remains installed as last year (D-068). Its function and input voltage limits remain unverified. No installed contact feedback. |

### Message semantics

Use versioned JSON messages. A snapshot carries connection ID, per-channel revision, commanded values, change times, schedule and revision, override, clock health and fault status. Mark unavailable timestamps unknown. A write carries a unique request ID, connection ID, expected revision, explicit desired value or complete schedule pair, and expiry information. Return applied or rejected with matching ID, reason and current revision. Report applied only after output update or durable schedule save. Discard obsolete responses and refresh on conflict. Keep command expiry separate from the browser acknowledgement timeout.

**Command timing.** The agreed ±5 s scheduling tolerance cannot establish command age against another machine’s clock. Use short-lived device-issued freshness identifiers tied to a monotonic timer. The browser attaches the latest identifier already received before submission. The ESP32 rejects identifiers aged 5 s or more, including across reconnects. Refresh identifiers every second while the dashboard is active. This bounds total command age conservatively and can reject a delayed command early. The browser still times out at 5 s. Heartbeat monitoring remains independent.

### Security and maintenance

Use a maintained password hashing library with Argon2id and a unique salt. Use a separate device token verifier, secure random session identifiers, Secure/HttpOnly/SameSite cookies, origin and CSRF checks, login throttling and administrator-only password recovery on the VPS. Invalidate sessions on password reset. Regular sessions expire after ten minutes of inactivity. Optional remembered sign-ins last at most 30 days from login, survive backend restarts, and are revoked by logout or password reset. Store their token hashes and protected metadata in the private state directory. For P02, derive the login source from CF-Connecting-IP only after verifying the Cloudflare peer. Nginx must overwrite client-supplied forwarding headers before passing the verified address to Go. Redact authorization headers. Restrict service files to the service account. USB provisioning does not guarantee flash confidentiality against physical access.

Pin compatible HomeSpan and Arduino-ESP32 releases and Go dependencies. Record build versions, available memory during simultaneous HomeKit and TLS activity, reset cause and connection failures. Preserve the previous working executable and firmware image for manual rollback. Keep application logs bounded and separate from user-facing state.

## Shared VPS constraints (D-072)

The owner’s handoff reports Ubuntu 24.04.4 LTS, native Nginx 1.24 on ports 80 and 443, active UFW and an existing Certbot timer and reload hook. Treat these as a snapshot. Recheck before deployment.

### SSH access reference

The owner-provided handoff lists the VPS at <178.104.13.151>, SSH port 22, username `root`, and RSA key authentication. It gives the local private key path as `C:\Users\afshi\.ssh\id_rsa`. Example Windows PowerShell command:

```powershell
ssh -i "$HOME\.ssh\id_rsa" root@178.104.13.151
```

Treat the IP and local path as owner-provided handoff details and verify they remain current before use. The private key itself and any passphrase must never be copied into this repository, shared through logs, or placed on the VPS. Prefer a restricted deployment account for routine work when available, with root SSH reserved for authorized administration.

| Shared resource | Handoff snapshot and deployment considerations |
| --- | --- |
| Capacity | 2 vCPUs, 3.7 GiB RAM (1.7 GiB available), 2 GB swap and 38 GB disk (10 GB free). PhotoPrism indexing and thumbnail generation can reduce headroom. |
| Firewall | UFW denies incoming and routed traffic by default and allows outgoing traffic. Existing public rules include TCP 22, 80 and 443 and UDP 51820 for IPv4 and IPv6. General web rules permit direct origin traffic. Enforce Cloudflare restrictions within the lighting site. Provider firewall status is unknown. |
| Existing services | Preserve PhotoPrism on loopback 2342, Docker-internal MariaDB on 3306, the Python app on loopback 45173, X-UI/Xray listeners and dynamic VPN routes, and the WireGuard link to NAS storage. No lighting port reservation is needed. |
| Host Nginx | Workers run as `www-data`. Use a separate site under `/etc/nginx/sites-available/` with a link in `sites-enabled/`. Preserve `conf.d/cloudflare-geo.conf` and `conf.d/proxy-connection-map.conf`. |
| Certificate management | Check `certbot.timer` and `/etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh`. The handoff reports pre-existing expired VPN certificates. Record current status separately and leave unrelated certificates untouched. |

- Keep the non-root Go systemd service and embedded dashboard. Use a dedicated service identity, private state and bounded logs. Check headroom during PhotoPrism indexing. The handoff reports 2 vCPUs, 1.7 GiB available RAM and 10 GB free disk.
- Add only a dedicated lighting site in Nginx. Preserve default routing, existing virtual hosts and shared maps. Reuse `$proxy_connection` for WebSocket upgrades and `$from_cloudflare` after confirming it checks the actual peer IP against current Cloudflare ranges independently of forwarded headers. Test with `nginx -t` before graceful reload, including rollback. Avoid VPS restarts.
- Do not reinstall Nginx, Docker, UFW or Certbot. Leave firewall rules, PhotoPrism, MariaDB, X-UI/Xray, WireGuard, NAS mounts and guard, and the existing Python app untouched. Leave unrelated certificates and renewals alone.
- Use a separate Let's Encrypt certificate for the lighting hostname via Certbot HTTP-01 webroot (D-076). Serve only the ACME challenge from the dedicated webroot on port 80 through Cloudflare. Reuse the timer and reload hook. Scope renewal testing to the lighting certificate. No DNS token is needed.
- **D-074 · Approved DNS routing.** Proxy the lighting A record through Cloudflare to the VPS with Full (strict) TLS and restrict only this site's origin access to Cloudflare. Support device WSS and browser event streaming without interactive challenges on the device endpoint. Avoid zone-wide changes. Proxying places Cloudflare in the TLS trust path for device and browser credentials.
- **D-073.** Restrict socket access to the lighting service and Nginx worker identities. Keep the socket directory writable only by the service or systemd. The VPN forwards to local TCP ports, so the backend must never fall back to TCP. Go must authenticate and authorize every control operation independently of the proxy and reject unauthenticated device connections.

## Unresolved evidence and safety limits

- **D-069.** Last year the owner connected ESP32 GPIOs directly to IN1 and IN2 with jumper wires. The electrical limits of those inputs remain unknown.
- **Q-023** remains open. Retain the existing module and jumper position for development (D-071). Direct GPIO control is conditional on 3.3 V compatibility. Obtain the exact module revision or characterize it with mains disconnected. Verify 3.3 V input compatibility, polarity, coil suppression, and reset behaviour. A 5 V coil label cannot establish those properties.
- **R19 · D-064.** The owner accepted the Micro-USB supply and 5 V header arrangement after a voltage check. This leaves GPIO compatibility and R20 startup behaviour separate from power acceptance.
- **230 V protection** remains unverified. The photograph suggests exposed strands. Keep mains disconnected. The design must address touch protection, conductor retention, strain relief, overcurrent protection, separation of mains from accessible USB and low-voltage circuits, and continuity of protective earth where applicable. Plug type, insulation ratings, allowable spacing, protection ratings and load suitability remain unresolved. No electrical inspection or endurance test is included. This baseline cannot establish readiness for mains operation.
- **Deployment** has HTTPS/WSS, renewal dry-run and origin-denial evidence. Effective Cloudflare Full (strict) verification remains open. Local Wi-Fi and HomeKit multicast discovery succeeded in the [physical dry run](esp32-dry-run-2026-12-25.md). See dashboard-verification.md for subsequent deployment and physical integration evidence.
- **Approved choices** include P01–P04, event ordering, message freshness, dashboard transport, security defaults and storage. Electrical measurements and load commissioning remain pending.
