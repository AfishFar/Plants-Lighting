---
name: security-review
description: Use for defensive review of the lighting dashboard, Go sessions, Nginx TLS, device authentication, provisioning and credential rotation.
---

# Security review

1. Map trust boundaries using [architecture](../../../docs/architecture.md) and [requirements](../../../docs/requirements.md) R14–R18, P02 and P04. Review local artifacts and authorized test fixtures with dummy secrets.
2. Check separate browser and device permissions, salted password storage, rate limits, secure cookie flags, origin and CSRF checks, logout, idle expiry and recovery. Check Unix socket permissions, absence of backend TCP listeners and service privileges (R24).
3. Verify certificate and hostname checks precede token disclosure, renewed certificates remain trusted, revoked tokens fail and reconnects invalidate old command identities. Inspect USB output, errors, snapshots and proxy logs for disclosure without printing secret values.
4. Report each finding with affected ID, evidence location, impact, remediation and a defensive regression test. Label deployment assumptions and untested controls explicitly.
