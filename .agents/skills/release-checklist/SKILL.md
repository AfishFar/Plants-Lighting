---
name: release-checklist
description: Use when preparing a lighting controller release, assessing deployment readiness, or planning firmware and VPS rollback.
---

# Release checklist

1. Identify the candidate revision, board, pinned dependencies, artifacts and previous working versions. Read [verification stages](../../../docs/requirements.md), [deployment contracts](../../../docs/architecture.md) and [open risks](../../../docs/decision-log.md).
2. Collect build and test evidence by requirement and stage. Check firmware update preservation of NVS and HomeKit, safe startup and pairing reset isolation. Check Go rollback, systemd recovery, Nginx renewal, WSS compatibility and snapshot recovery without replay.
3. Document release order, prerequisites, stop conditions, rollback artifacts and post-rollback checks. Keep deployment and flashing separate from readiness review. USB servicing requires mains disconnected.
4. Return ready, blocked or unverified per component with evidence and outstanding actions. Separate simulation from actual-load results. Preserve D-059 exclusions and flag unresolved mains risks. A software verdict cannot establish electrical safety.
