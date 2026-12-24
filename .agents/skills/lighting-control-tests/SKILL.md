---
name: lighting-control-tests
description: Use for lighting scheduler, override, Stockholm time, restart, watchdog and safe-mode test design or regression testing.
---

# Lighting control tests

1. Derive expected results from [requirements](../../../docs/requirements.md) R01–R10, R20, P03 and P04 and the [decision log](../../../docs/decision-log.md). Use independently controlled wall and monotonic clocks in simulation.
2. Exercise just before, at and after both boundaries, invalid edits, changes under override and restart with invalid time. Include Stockholm spring gaps and autumn repeats, forward jumps across both events and a manual override between duplicate OFF events.
3. Simulate loss of synchronization past 24 hours, a stalled control loop versus network loss, and three watchdog resets. Check recovery just below and at 300 healthy seconds and restart the interval with another fault.
4. Assert ordered output transitions, override state and room independence. Report input timeline, expected and actual trace, ID and evidence per case. Run available tests within scope. Mark physical drift and reset pulses unverified without measurements.
