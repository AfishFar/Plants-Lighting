---
name: requirements-traceability
description: Use when planning or reviewing lighting changes, mapping tests to requirements, or checking coverage gaps.
---

# Requirements traceability

1. Read [requirements](../../../docs/requirements.md) and [decisions](../../../docs/decision-log.md). Extract the current R and P rows and resolve their decision references. For a full audit include every row. For a change list affected behaviours, consumers and failure paths.
2. Trace each affected ID to a design section, implementation location if available, test and verification stage. Check the reverse direction for changes without an approved requirement. Flag conflicting decisions or missing evidence.
3. Return a matrix with ID, change, file or section, check, stage, result and evidence. Distinguish planned, blocked, failed and observed passes. Keep unimplemented rows visible. Propose edits separately when the baseline needs owner approval.
