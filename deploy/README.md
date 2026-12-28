# Lighting backend deployment

The service is a native Go executable. It listens only on
`/run/lighting/backend.sock`. Nginx owns public TLS. The site requires the existing
Cloudflare peer map and WebSocket connection map. Verify that the peer map uses
the actual connection address and that no real-IP rewriting changes it.

## Build and test

From `backend`, run `go test ./...` and `go vet ./...`. Build for Linux amd64
with `CGO_ENABLED=0` and `go build -trimpath -o lighting-server .`. The dashboard
is embedded. Keep build artifacts outside Git.

## Install

Inspect the shared services, listeners, firewall, site files, free space and
certificate timer first. Create a system user and group named `lighting` with
no login shell. Install the executable root-owned under `/opt/lighting`. Generate
credentials with `lighting-server -init-dir /root/lighting-initial` in a private
directory. Install its verifier as `/etc/lighting/auth.json`, owned root:lighting
with mode 0640, in a root-owned directory accessible to the service group.
The separate owner credentials file is root-only. Deliver it through a secure
owner-controlled channel. Never put it in Git or logs.

Install `lighting.service` in `/etc/systemd/system` and the log rotation file in
`/etc/logrotate.d/lighting`. Create `/var/log/lighting` with owner
lighting:www-data and mode 0750 before starting the service, since systemd opens
the output file during startup. Enable and start the service. Confirm the socket
is lighting:www-data, mode 0660, and that unrelated users cannot connect.
The service uses a private state directory and bounded, rotated logs. Optional 30-day device sign-ins are stored as token hashes in /var/lib/lighting/remembered.json. Preserve this private file during updates and rollback. Logout and password rotation revoke these sign-ins.

Create the root-owned `/var/lib/letsencrypt/lighting` webroot and enable the
lighting HTTP bootstrap configuration after `nginx -t`. Issue the certificate
with `certbot certonly --webroot -w /var/lib/letsencrypt/lighting --cert-name
lighting.mintech64.pro -d lighting.mintech64.pro`. Replace the bootstrap with
the full site and validate before reloading. The existing timer and hook handle
renewal. Verify strict TLS and proxied DNS without changing zone settings.

Install `lighting.nginx.conf` as `/etc/nginx/sites-available/lighting.conf` and
link only that site into `sites-enabled`. Run `nginx -t` before every reload,
including rollback. Test renewal with
`certbot renew --cert-name lighting.mintech64.pro --dry-run`.
Never restart unrelated services or modify firewall rules.

## Credential rotation

As root, run `lighting-server -auth /etc/lighting/auth.json -prepare-rotation
password -rotation-dir /root/lighting-rotation` or substitute `device` for
password. The private destination receives a replacement verifier and secret.
Install the verifier to a temporary root:lighting 0640 file in `/etc/lighting`,
then rename it atomically to `auth.json`. Password rotation invalidates sessions
on their next request. Device rotation closes existing connections at the next
heartbeat. Deliver the replacement secret securely. Remove the staging files
after delivery. Provision device tokens over USB with mains disconnected.

## Rollback

Keep the previous binary and site configuration in a root-only release directory.
Stop the lighting service, restore its previous binary and start it again.
If reverting the first deployment, disable the lighting site link and validate
Nginx before a graceful reload, then disable and stop only the lighting service.
Preserve the private snapshot and credentials. Compare shared-service health and
firewall state with the pre-deployment record. No controller commands are replayed.
