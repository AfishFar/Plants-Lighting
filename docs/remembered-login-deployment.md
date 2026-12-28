# Remembered login deployment

The latest origin/feature/remembered-login commit 544d5c9 was fetched and checked
out. Existing local decision-log and relay-bench work was carried across unchanged.
The feature was not previously deployed. This deployment used that branch plus
the corrections described below.

P02 now distinguishes regular ten-minute inactivity expiry from an explicit
30-day remembered sign-in. Remembered cookies have a fixed absolute expiry,
survive browser and backend restarts, and are revoked on logout or password reset.
The option is initially unchecked.

## Corrections before deployment

The original browser still invoked ten-minute idle logout for remembered users.
The backend now tells it whether the authenticated session is remembered.
The original backend could accept an active in-memory session after its remembered
30-day record expired. Remembered records are now checked first on every lookup.
Capacity is bounded and expired records are pruned. Logout restores its in-memory
records when durable storage fails, allowing a retry. Atomic file replacement
syncs the parent directory on Linux. A JSON null store loads as an empty map.
The checkbox layout and JavaScript/CSS cache versions were corrected.

## Verification

The full Go suite and vet passed locally. The Linux suite passed on the VPS.
Additional remembered-session tests passed for absolute expiry despite an active
session, durable logout across reload and password-reset revocation.
Real Chrome checks with a controlled clock verified that remembered users stay
signed in beyond ten minutes while regular users expire. No real-time idle wait
or thirty-day elapsed-time test was run.

Through Cloudflare, an actual browser login produced a Secure, HttpOnly,
SameSite Strict persistent cookie. The private file stored no raw cookie token
and had mode 0600. Reopening the browser context and restarting the backend
preserved login. Logout remained revoked after another backend restart.
A regular login retained a session cookie and reported remembered=false.
The option was unchecked initially and the mobile login layout had no overflow.

## VPS state

Only the lighting executable was replaced and its service restarted. The
previous executable is retained in /root/lighting-remember-release-20261228/previous.
Remembered metadata is in /var/lib/lighting/remembered.json, owned by lighting
with mode 0600 inside the existing mode-0700 state directory. Preserve that file
during feature updates. The test sign-in was logged out after verification.

Firewall, Nginx-site/shared-map and certificate hashes matched before/after.
Lighting, Nginx, Docker, x-ui, WireGuard and the NAS guard timer remained active,
and MariaDB remained healthy. Nginx syntax validation passed with existing
protocol-option warnings. No Nginx reload was needed.

No firmware was flashed and no lighting commands were sent. The deployment
does not change ESP32 control logic or output configuration.

## Merged work verification

The VPS was verified after merging the feature into work at commit
41a5aa2b823245e5702325dbb852b400254ad690. A fresh detached clean-worktree build
recorded that revision with vcs.modified=false. It was deployed so artifact
provenance matches the merged commit exactly.

The installed file, uploaded artifact and final running process all matched
SHA-256 44bc4b5fcd9f36ed52b893d29717b4ca871baff598ce25ddb29a7aabf1146c95.
The previous executable is retained at /root/lighting-before-work-verification.

Live remembered-login checks again passed browser reopening, backend restart,
private hash persistence and durable logout across another restart. Regular
session-cookie behavior, the initially unchecked option, mobile layout and
logout also passed. Checked Nginx, Docker, x-ui and WireGuard services remained
active. No firmware or lighting commands were changed.

Existing local decision-log and relay-bench files were preserved byte-for-byte
and excluded from the clean build worktree.
