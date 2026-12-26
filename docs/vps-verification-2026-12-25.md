# VPS verification · 25 December 2026

This report retains chronological observations. For consolidated current status,
use the [current requirements matrix](requirements.md#current-verification-matrix).
Later entries supersede earlier blockers and describe the replacement board.


The native service and lighting-only Nginx site are deployed. Tests used a
simulated device. The ESP32 has no live WSS transport yet. No physical output
was operated.

| Check | Observation | Result |
| --- | --- | --- |
| R15 | Invalid login and missing device token rejected in Go tests. Generated 256-bit device token authenticated over WSS. Credentials are root-only for delivery; verifier is root:lighting 0640. | Partial. ESP32 certificate and hostname rejection and live token rotation remain unverified. |
| R16 | HTTPS 200, authenticated WSS 101, lighting-only renewal dry run passed. Native systemd service runs as lighting, restarted after a forced crash. Logrotate debug check passed. Nginx bootstrap rollback and restoration passed syntax checks before reload. | Partial. Boot start and actual log rotation remain unobserved. |
| R17 | Simulated snapshot persisted across service restart. Simulated command confirmation and fresh-state request passed. Unit tests cover offline rejection. | Partial. A full live reconnect with the ESP32 and confirmation of zero replay remain open. |
| R23 | Existing Nginx file hashes and UFW status hashes matched after deployment and lighting-site rollback. Nginx, Docker, x-ui and WireGuard remained active; PhotoPrism returned 307 and Python returned 200. | Partial. NAS and guard health and VPN traffic were not independently exercised. Existing certbot.service failure preceded deployment. |
| R24 | Socket lighting:www-data 0660; unrelated nobody user denied. Service restarted with Unix socket present. Unit restricts address families to AF_UNIX. | Passed for server isolation. |
| R25 | DNS API showed proxied A to origin. HTTPS login, authenticated WSS 101 and dashboard state update passed through Cloudflare using simulated device. Direct origin with hostname/SNI and forged headers closed without reaching the endpoint. | Partial. Effective Full (strict) setting could not be read with available token. Browser event-stream and ESP32 integration remain open. |
| P02 | Five invalid logins from Windows returned 401, sixth 429 with changing forwarded headers. VPS source independently returned 401. Go tests passed CSRF, cross-origin rejection, logout and idle expiry. | Partial. Password reset invalidation and live dashboard interaction remain to be verified. |

Go tests and vet passed on Windows. The cross-compiled Linux test binary passed
all tests on the VPS. The lighting certificate was issued with HTTP-01 under
D-076. Nginx reported protocol-option warnings during successful validation.
No firewall, unrelated site or certificate configuration was changed.
