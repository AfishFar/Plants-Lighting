# VPS acceptance checks

The approved criteria remain in [requirements](requirements.md). Deployment follows
[architecture](architecture.md) and D-072–075. Record actual observations separately
from simulated tests. Preserve existing service configuration and firewall rules.

| ID | Evidence to collect |
| --- | --- |
| R15 | Invalid login, device token rejection and rotation, browser certificate verification, secret handling |
| R16 | HTTPS/WSS, scoped renewal dry run, systemd lifecycle, log rotation and rollback |
| R17 | Offline restart with last-known snapshot, reconnect without output writes |
| R23 | Before/after/rollback shared-service checks, firewall and site comparison, Nginx syntax validation |
| R24 | Unix-only listener and socket permissions, proxy access, unrelated-user denial |
| R25 | Proxied DNS, effective strict TLS, authenticated device upgrade and dashboard updates, direct-origin denial |
| P02 | Independent source counters, spoofed headers, CSRF, logout, reset and idle expiry |

The simulated device exercises the server contract. ESP32 certificate verification,
freshness enforcement and physical integration require a controller transport.
