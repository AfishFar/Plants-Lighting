# Plant and room lighting controller

Approved baseline 0.2 · Personal indoor installation · Based on [decisions D-001 through D-075](decision-log.md)

## Purpose

One ESP32 controls two independent 230 V lighting outlets. The plant lights follow one daily period, initially 07:00–17:00 in Stockholm. The room light responds only to manual commands. The controller regulates operating hours. It cannot measure delivered light, confirm lamp operation or detect welded relay contacts.

## Everyday use

The owner pairs one HomeSpan bridge in Apple Home over local Wi-Fi. The plant channel appears as a switch to reduce accidental overrides from general lighting commands. The room channel appears as a light. Away from home, the owner signs into the dashboard at https://lighting.mintech64.pro on the shared VPS. Cloudflare terminates TLS for both remote connections and establishes a separate TLS connection to Nginx. Neither an Apple home hub nor inbound access to the home router is needed for this web path.

The owner can edit the daily times from the dashboard or USB configurator. The ESP32 stores the schedule and decides the output states. A change to the schedule takes effect immediately unless a manual override is active. The next event under the new schedule ends that override.

**Example.** Turning the plants on manually at 20:00 can leave them on until 17:00 tomorrow. The 07:00 event ends the override but also commands ON. There is no separate night-time cutoff.

## Operating conditions

| Situation | What the owner can expect |
| --- | --- |
| VPS or internet unavailable | Local Apple Home control remains available on working Wi-Fi. Scheduling continues on the synchronized controller. |
| Home Wi-Fi unavailable | Both manual paths are unavailable. No physical buttons are planned. While powered, the controller continues scheduling and warns after 24 hours without time synchronization. |
| Power restored at noon | Both outputs start OFF. With the default schedule the plants switch ON when time becomes valid. The room stays OFF until commanded. |
| Remote status uncertain | The dashboard distinguishes pending commands, unconfirmed results and timestamped last-known states. It never queues offline commands. |
| Repeated control failures | Both outputs stay OFF in temporary safe mode. After five healthy minutes the controller follows normal recovery rules. |

## Physical scope and limits

One dry indoor enclosure houses the controller and existing dual relay module. A shared mains plug feeds both outlets. A 5 V, 2 A adapter powers the ESP32 through Micro-USB. The board’s 5 V pin and GND supply the relay module (D-064). Disconnecting USB power cannot isolate mains. A single-pole OFF command may leave live conductors at an outlet.

**Keep the photographed assembly disconnected from mains.** Possible exposed copper at a terminal, isolation, protection and enclosure suitability remain unresolved. The design review cannot establish safety for mains use. Load sizing, electrical inspection and endurance testing are outside the agreed verification scope.

## Review package

Baseline 0.2 retains the schedule and control rules from 0.1. It consolidates the relay mapping and development checks (D-065–071) and the shared VPS deployment design (D-072–075). See the [decision log](decision-log.md) for the remaining relay evidence under Q-023.

The [requirements](requirements.md) define measurable outcomes and exclusions. The [architecture](architecture.md) describes interfaces and unresolved verification needs. The [physical ESP32 dry run](esp32-dry-run-2026-12-25.md) records subsequent firmware evidence separately from this design review. Detailed schematics and deployment remain outside the review.
