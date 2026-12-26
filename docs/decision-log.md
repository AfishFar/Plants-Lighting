# ESP32 lighting control decision log

Baseline 0.2 consolidates the approved 0.1 design and subsequent decisions through D-075. Later decisions supersede earlier ones where explicitly stated. Hardware observations and assumptions remain distinct from test results.

## Confirmed decisions and constraints

| ID | Agreement |
| --- | --- |
| D-001 | Use one AZ-Delivery ESP32-WROOM-32 development board for both lighting channels. The home Wi-Fi router is available at the installation. |
| D-002 | Significant architectural decisions require user approval. Firmware implementation and detailed schematic design are out of scope for this phase. |
| D-003 | After the interview, present the concept, requirements with unique IDs and measurable acceptance criteria, and proposed architecture with hardware and software interfaces for review. Create AGENTS.md only after approval, then propose useful project skills. |
| D-004 | Q-001 resolved. Automatically switch the indoor plant lights daily. Default ON at 07:00 and OFF at 17:00, adjustable under D-041. No light sensors. |
| D-005 | Allow manual on/off control of the plant lights. D-011 records the selected interfaces. |
| D-006 | Independently switch ordinary lighting via Apple HomeKit on the same controller. The plant schedule applies only to the plant lights. |
| D-007 | Q-002 resolved (A). In normal operation a manual plant-light command holds until the next manual command or scheduled event, whichever comes first. Apply each configured ON and OFF event even if the commanded state already matches. See D-015 for restarts. |
| D-008 | Power the ESP32 development board through its Micro-USB port with the existing USB adapter. No separate power supply board is planned. |
| D-009 | Q-003 resolved (A). Both channels independently switch 230 V AC mains, one for the plant lights and one for the ordinary lights. |
| D-010 | Q-004 closed by scope. The user reports that the same relay setup operated these lights successfully last year. Omit load characterization and relay contact sizing from the interview. |
| D-011 | Q-005 and Q-005a resolved. Remote control is essential. Control both lights independently through Apple HomeKit at home and a simple web interface when away. |
| D-012 | Use the existing VPS for the web service. Require no port forwarding on the home router. |
| D-013 | Q-006 resolved (C). The ESP32 initiates a persistent secure WebSocket (WSS) connection to the VPS for commands and state reports. |
| D-014 | The ESP32 runs the daily plant schedule and makes all lighting control decisions, including applying manual commands from HomeKit and the VPS. The VPS provides the web interface and relays requests and state reports. |
| D-015 | Q-007 resolved (A). On controller restart, discard the previous plant-light override and keep the plant lights OFF until local time is valid. Then immediately apply the saved schedule, ON from the configured start inclusive to the end exclusive and OFF otherwise. |
| D-016 | Q-008 resolved (A) for this version. Synchronize the ESP32 clock periodically using network time (SNTP). Omit a battery-backed clock. After synchronization, continue scheduling through temporary network outages while powered. After complete power loss, wait for network time before resuming the plant schedule. |
| D-017 | Q-009 resolved. Use Europe/Stockholm for the plant schedule. Follow local daylight-saving rules automatically so the configured times follow the local clock in both winter and summer. |
| D-018 | Q-010 resolved (A). On every ESP32 restart, including power restoration, keep the room light OFF until a new manual command arrives via HomeKit or the web interface. Do not restore its previous state. |
| D-019 | Q-011 resolved (A). Show connection status. While the ESP32 is disconnected, disable web controls, show timestamped last-known states and reject remote commands for both channels. Never queue or replay them. |
| D-020 | Automatically reconnect and refresh both output states from the ESP32 before enabling web controls. Loss of the VPS connection alone leaves local scheduling and HomeKit operational. |
| D-021 | Q-012 resolved (B). Show Pending when a web command is sent. Show success only after the ESP32 confirms applying that command. After 5 seconds without confirmation, show Unconfirmed and request fresh state without resending the command. |
| D-022 | Exclude physical relay feedback. ON and OFF indicate the output state commanded by the ESP32. Contact position and lamp illumination are unmeasured. |
| D-023 | Q-013 resolved (B). Reject a web command if the ESP32 has processed another manual command or scheduled event for that light since the state the request was based on, even if the output stayed the same. Refresh the browser with the current state. Events on the other channel do not invalidate the request. |
| D-024 | Q-014 resolved (A). Web commands expire 5 seconds after submission, even without a newer event. The ESP32 must reject expired commands. A late confirmation does not undo a command applied within the validity period. |
| D-025 | Q-015 resolved (A). One personal owner account can control both lights through the remote web interface. Local Apple Home permissions are independent. |
| D-026 | Q-016 resolved (A). The owner signs in to the web dashboard with a username and password. This choice applies to browser access only. |
| D-027 | Q-017 resolved (A). Authenticate the ESP32 on each WSS connection with a unique, revocable and replaceable 256-bit random device token independent of the dashboard password. The ESP32 must verify the VPS certificate and hostname before sending the token. Keep credentials out of Git and application logs. |
| D-028 | Q-018 resolved (B). Use a USB serial configurator with both mains circuits safely isolated. Allow the owner to set and replace the Wi-Fi network name and password, VPS address and device token without recompiling. Store these settings in ESP32 nonvolatile storage (NVS) across restarts and power loss. |
| D-029 | Q-019 resolved (A). Use USB only for ESP32 firmware updates in the first version. Routine updates preserve Wi-Fi settings, VPS address, device token and HomeKit pairing. |
| D-030 | Q-020 resolved (A). One 230 V AC mains plug supplies two independently switched outlets, one for each lighting channel. Disconnect the shared plug before USB servicing. |
| D-031 | Q-021 resolved (A). Retain the two existing TONGLING relays for single-pole functional switching, one per outlet. OFF does not provide electrical isolation. |
| D-032 | Q-022 resolved (C). Both TONGLING JQC-3FF-S-Z relays are mounted on one existing two-channel module. |
| D-033 | Q-024 resolved (A). Use a single shared enclosure for the ESP32 and relay module. The enclosure design and protective measures remain unverified. |
| D-034 | Q-025 resolved (A). Install the controller indoors in a dry location away from watering and potential spills. |
| D-035 | Q-026 resolved (C). The owner reports an existing USB adapter rated 5 V DC, 2 A (10 W). |
| D-036 | Q-027 resolved (A). The owner reports that last year's relay module drew power from the ESP32 development board's 5 V/VIN pin. This records the previous installation only. |
| D-037 | Q-028 resolved (A). Retain the USB-powered ESP32 board’s 5 V/VIN pin as the intended supply for the two-channel relay module, subject to electrical verification. |
| D-038 | Q-029 resolved. Hardware must default both relay coils to de-energized when the ESP32 is not driving the outputs. Relays must release on reset and remain OFF without unintended pulses during power-up, reset, brownout reset and USB flashing. Verify this with mains disconnected before relying on the module. |
| D-039 | Q-030 resolved. If lighting control stops making progress, the ESP32 watchdog must trigger a reset within 10 seconds. Record the watchdog reset for diagnostics. Both relays release on reset, plant lighting resumes on valid time and the room light waits for a new command. Wi-Fi or VPS outages alone must never trigger the watchdog. |
| D-040 | Q-031 resolved (B). Three consecutive watchdog resets without five continuous minutes of healthy control between resets trigger temporary safe mode. Keep both relays OFF, reject ON commands from all sources, suspend the schedule and report the fault to the VPS when connected. After five continuous minutes of healthy control, resume the normal restart rules in D-015 and D-018. Another watchdog reset restarts the stability interval. |
| D-041 | Q-032 resolved (D). Allow editing the daily plant ON and OFF times through both the USB serial configurator and the authenticated web dashboard. Keep one schedule on the ESP32 across restarts and power loss. Default to 07:00–17:00 Stockholm time. |
| D-042 | Q-033 resolved (B). During normal operation with valid time, apply a saved schedule immediately. Preserve an active manual override until the next manual command or next event under the new schedule, whichever comes first. Restart and safe mode rules still apply. |
| D-043 | Q-034 resolved (A). Accept one same-day plant lighting period at one-minute resolution. Require ON earlier than OFF. Apply identical validation to USB and web edits. Reject invalid entries, including equal times and overnight periods, without changing the saved schedule. |
| D-044 | Q-035 resolved (A). Omit physical lighting buttons. Loss of home Wi-Fi temporarily removes both manual control paths. The ESP32 continues the plant schedule while powered with valid time. |
| D-045 | Q-036 resolved (B). The owner has a domain available for the VPS. HTTPS still needs to be configured for this project. |
| D-046 | Q-037 resolved (A). The existing VPS runs Nginx. Its current port bindings and certificate management have not been verified. |
| D-047 | Q-038 approved. Reuse Nginx as the public entry point on a dedicated subdomain. Serve the HTTPS dashboard and ESP32 WSS endpoint on TCP 443 using an automatically renewed Let's Encrypt certificate. Proxy to a backend accessible only on the VPS and rate-limit login attempts. |
| D-048 | Q-039 resolved (A). Run the backend as a native Linux service managed by systemd under a restricted non-root account. Start on boot, restart after unexpected failures, rotate diagnostic logs and support updates and rollback. |
| D-049 | Q-040 resolved (A). Use Go for the VPS lighting backend. |
| D-050 | Q-041 resolved (B). Persist only the latest lighting snapshot on the VPS across backend restarts. Include both reported output states, plant schedule, last communication time and last change time for each output. Label cached data as last known until the ESP32 reports fresh data. Never replay the snapshot to the controller. No dashboard event history is required. |
| D-051 | Q-042 resolved (B). Present the plant channel as a HomeKit switch and the room channel as an on/off light. Verify how Siri handles general lighting commands on the owner’s Apple Home setup. |
| D-052 | Q-043 approved. Use HomeSpan in bridge mode with Arduino-ESP32. Pair the ESP32 once over local Wi-Fi to expose the two independent accessories. Verify simultaneous HomeKit and WSS operation on the target board. |
| D-053 | Q-044 resolved (A). Provide a USB-only recovery command requiring explicit confirmation to clear HomeKit pairings. Preserve Wi-Fi settings, VPS address, device token, plant schedule and all other configuration. |
| D-054 | Q-045 resolved (B). The VPS sends WebSocket pings every 5 seconds. Mark the controller offline after 15 seconds without a valid pong or immediately on connection closure. Disable web controls until automatic reconnection, authentication and fresh state synchronization. |
| D-055 | Q-046 resolved (B). Scheduled plant output changes must occur within ±5 seconds of Stockholm reference time when synchronized and ±60 seconds during the first 24 hours without network time after synchronization, with continuous power and no reset. Hardware verification is pending. |
| D-056 | Q-047 resolved (A). After 24 hours without network time, continue scheduling indefinitely on the previously synchronized internal clock while powered without reset. Record a synchronization warning and keep retrying. Timing accuracy beyond 24 hours is unguaranteed. Restart and safe mode rules still apply. |
| D-057 | Q-048 resolved (A). When a forward clock correction skips scheduled events, immediately apply only the most recent missed event and clear the expired override. Preserve manual overrides if no event was crossed. |
| D-058 | Q-049 resolved (A). After a backward clock correction, preserve the current output and any manual override. Process each scheduled event only once per Stockholm calendar date for an unchanged schedule, including during the repeated daylight-saving hour. |
| D-059 | Q-050 scope change. Exclude electrical inspection and endurance testing from the project verification plan. Electrical protection remains a design topic. Mains safety and long-term reliability remain unverified. |
| D-060 | Q-050 approved as revised. Use automated software tests, low-voltage bench tests with mains disconnected, integration tests, fault injection and supervised functional commissioning. Link applicable requirements to measurable checks. |
| D-061 | Owner approved the system concept, requirements including P01–P04 and architecture as baseline 0.1. Hardware verification remains open. |
| D-062 | Owner selected the photographed YuRobot power module to supply both boards. This supersedes the normal power routing in D-008 and D-037. D-035 records an available adapter only. Input source and electrical suitability remain open. |
| D-063 | Owner returned to Option A, superseding D-062 and closing Q-051. Use D-008 and D-037 as the target pending R19 and R20 verification. |
| D-064 | Q-052 closed by owner acceptance. The owner checked the 5 V pin with a multimeter and reported satisfactory voltage. Accept Option A for R19 without further power-path checks, superseding the verification condition in D-037 and D-063. R20 remains separate. |
| D-065 | Owner approved assuming active LOW for both relay inputs (LOW energizes, HIGH releases). Actual polarity remains unverified under Q-023. R20 remains pending. |
| D-066 | Owner approved GPIO 25 for plant lighting and GPIO 26 for room lighting. |
| D-067 | Owner approved GPIO 25 → IN1 → relay 1 for plant lighting and GPIO 26 → IN2 → relay 2 for room lighting. |
| D-068 | Owner confirms the relay jumper has remained installed in the same position since last year. Its electrical function and 3.3 V input compatibility remain unverified under Q-023. |
| D-069 | The owner reports that last year ESP32 GPIOs drove IN1 and IN2 directly through jumper wires without additional components. Prior operation leaves 3.3 V compatibility and reset behaviour unverified (Q-023, R20). |
| D-070 | The owner does not recall whether either relay activated briefly during power-up or reset last year. R20 remains pending. |
| D-071 | Retain the existing two-channel module, jumper position and proposed direct GPIO interface. Verify compatibility and startup behaviour during development with mains disconnected. Q-023 remains open for evidence. |
| D-072 | Use lighting.mintech64.pro on the existing Ubuntu VPS. Preserve all existing services and access controls. Use a dedicated Nginx site and certificate with existing Certbot. See shared VPS constraints in the architecture and R23. |
| D-073 | Q-053 resolved (A). Use a permission-restricted Unix domain socket between Nginx and Go. The backend opens no TCP listener, preventing access through the VPN’s local TCP forwarding. |
| D-074 | Owner approved Cloudflare proxying for lighting.mintech64.pro with Full (strict) TLS and WebSocket support. Restrict the lighting Nginx site to Cloudflare source addresses. Preserve other sites and zone-wide settings. |
| D-075 | After reviewing the VPS handoff, the owner reaffirmed D-048. Deploy the native Go executable directly under systemd with a dedicated non-root account and no Docker dependency. |
| D-076 | Owner requested a simpler Let's Encrypt certificate path. Use Certbot HTTP-01 webroot for the lighting hostname through Cloudflare and the dedicated Nginx challenge location. This supersedes the lighting-only DNS-01 credential plan. Existing certificates and zone settings remain unchanged. |

## User-selected hardware pending electrical verification

- Q-052 photo evidence. Front views show an AZ-Delivery ESP32-WROOM-32 module on a 38-pin DevKitC-style carrier with Micro-USB. The lower-left header beside RST appears marked 5V. Carrier revision, USB routing and available header current remain unverified. R19 is closed under D-064. R20 remains open.
- Q-023 photo evidence. Both TONGLING JQC-3FF-S-Z relays are marked 5 V DC for the coils. A four-pin control connector and a jumper are visible. The exact module model is unresolved.
- Safety observation. Copper strands appear to protrude at the upper screw terminal beside the brown wire in the supplied photo. Keep mains disconnected until a qualified person has checked the terminations, corrected defects and verified mains protection and the enclosure.
- D-064 evidence limits. No numerical reading or load conditions were reported. Available current and stability under combined Wi-Fi and relay load were not demonstrated.
- The coil rating does not establish control input voltage. Input polarity, 3.3 V logic compatibility, coil suppression, reset behaviour and mains isolation remain unverified. Contact suitability for the actual loads and startup currents is unverified.
- Plug type and mains protection remain open. With a reversible plug, the switched conductor may be neutral and the outlet may remain live when OFF. Protective earth, where present, must remain continuous. No electrical safety verification has been completed.

## Remote access context

The user has an iPad and no Apple TV. The remote browser interface requires neither an Apple home hub nor a VPN on the ESP32.

## Open questions

| ID | Decision | Follow-up |
| --- | --- | --- |
| Q-023 | Which two-channel module is installed? Partially identified from the photo. | During development (D-071), verify the board interface from its documentation or low-voltage tests with mains disconnected. Verify both channels stay OFF through power-up and reset before approving the control interface. |

## Approved baseline

See [architecture](architecture.md) for approved design choices and unresolved hardware and deployment details. See [requirements](requirements.md) for test targets. Firmware, backend and dashboard implementation and physical dry-run evidence are recorded in dashboard-verification.md. Electrical commissioning remains open.

## Session inactivity update

D-077. The owner changed dashboard session inactivity expiry from 30 minutes to 10 minutes and deferred the timed test. Apply the limit in both the backend and browser. This supersedes P02's previous interval without changing its other criteria.
