# ESP32 lighting controller

Use the approved engineering baseline for project work.

- For scope, operating modes or outage behaviour, read the [system concept](docs/system-concept.md).
- Before changing behaviour or tests, identify affected IDs in the [requirements](docs/requirements.md). Preserve R and P IDs. Report each affected check with evidence or explain why it remains unverified.
- For ESP32, HomeKit, VPS, dashboard or electrical interfaces, consult the [architecture](docs/architecture.md). Keep lighting decisions on the ESP32.
- Before VPS, Nginx, Cloudflare or certificate work, read the [shared VPS requirements](docs/requirements.md#shared-vps-deployment) and [host constraints](docs/architecture.md#shared-vps-constraints-d-072). Apply R15–R16, R23–R25 and P02. Preserve existing services and firewall rules. Validate Nginx before reload and scope rollback to lighting. For connection parameters and the local SSH key path, see the architecture’s [SSH access reference](docs/architecture.md#ssh-access-reference). Keep the key and passphrase out of Git.
- For unresolved hardware facts or design changes, check the [decision log](docs/decision-log.md). Obtain owner approval for significant architectural changes, then update the log and affected documents together.

Wait for an explicit implementation request before starting firmware or detailed schematics. Keep mains disconnected for bench work and USB servicing. Record simulated results separately from hardware observations. Keep credentials out of source control and logs.
