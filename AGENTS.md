# ESP32 lighting controller

Use the approved engineering baseline for project work.

- For scope, operating modes or outage behaviour, read the [system concept](docs/system-concept.md).
- Before changing behaviour or tests, identify affected IDs in the [requirements](docs/requirements.md). Preserve R and P IDs. Report each affected check with evidence or explain why it remains unverified.
- For ESP32, HomeKit, VPS, dashboard or electrical interfaces, consult the [architecture](docs/architecture.md). Keep lighting decisions on the ESP32.
- For unresolved hardware facts or design changes, check the [decision log](docs/decision-log.md). Obtain owner approval for significant architectural changes, then update the log and affected documents together.

Wait for an explicit implementation request before starting firmware or detailed schematics. Keep mains disconnected for bench work and USB servicing. Record simulated results separately from hardware observations. Keep credentials out of source control and logs.
