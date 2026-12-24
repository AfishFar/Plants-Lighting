---
name: esp32-firmware-review
description: Use when reviewing ESP32 lighting firmware, HomeSpan integration, reset behaviour, watchdog handling or memory use.
---

# Esp32 firmware review

1. Read [architecture](../../../docs/architecture.md) and [hardware uncertainties](../../../docs/decision-log.md). Identify the board revision and pinned core and HomeSpan versions from available evidence. Never infer GPIO polarity or VIN capacity from coil markings.
2. Trace output ownership through initialization, clock acquisition, manual requests, safe mode, reset and recovery. Check that network waits cannot block scheduling or feed the watchdog on behalf of stalled control. Review NVS writes and pairing preservation.
3. Inspect resource lifetime across simultaneous HomeKit and WSS reconnects. Look for unbounded allocation, blocking callbacks, races and secrets in logs. Use existing build and test commands when available.
4. Report findings by severity with file and line, [requirement](../../../docs/requirements.md), failure scenario and regression check. Separate missing bench evidence from code defects. If firmware is absent, limit review to design risks.
