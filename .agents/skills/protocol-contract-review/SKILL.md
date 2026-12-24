---
name: protocol-contract-review
description: Use when reviewing ESP32, Go backend or browser changes affecting WebSocket messages, state synchronization, timeouts or schedule edits.
---

# Protocol contract review

1. Read the [interface contracts](../../../docs/architecture.md) and [requirements](../../../docs/requirements.md) R11–R17, P01, P03 and P04. Compare each producer and consumer for field types, units, version, authentication, connection identity and rejection handling.
2. Trace one accepted command from browser to controller and back. Check output confirmation, revision updates, same-state events, cross-channel independence and stale replies. Check that only durable schedule saves are acknowledged.
3. Test missing pongs, explicit close, reconnect with a stale snapshot, duplicate IDs, expired freshness identifiers, delayed acknowledgements and lost responses. Distinguish command expiry from browser timeout. Confirm no automatic replay.
4. Return a compatibility table and a minimal redacted message sequence for each mismatch. Identify absent implementations as pending and preserve ESP32 authority.
