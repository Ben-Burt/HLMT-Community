# Changelog

Public release notes for the HLMT application. Only changes to the app
itself are listed. Update from *Settings → Updates* (Proxmox) or by pulling
the latest image (Docker, Unraid): see [guides/updating.md](guides/updating.md).

## v0.4.0 (7 December 2026)

- **Updates come from downloads.hlmt.io; no GitHub token needed.** The
  updater reads `https://downloads.hlmt.io/releases.json` and downloads
  release files from there, still checked against the signed `SHA256SUMS`.
  The GitHub token setting is gone from *Settings → Updates* and from
  settings exports. Installs on v0.3.0 or older need one manual update to
  this version (see [guides/updating.md](guides/updating.md#upgrading-from-v030-or-older)).
- **Free plan.** Without a licence key HLMT runs on the Free plan: 5
  devices and 7 days of history, and alert notifications aren't sent.
  Devices over the limit are kept but not polled, older history is hidden
  rather than deleted, and alerts are still logged. *Settings → Licence*
  no longer mentions early access. HLMT Pro, which lifts these limits, is
  coming soon and isn't on sale yet.

## v0.3.0 (7 December 2026)

- **Licence keys.** *Settings → Licence* shows the current plan and accepts
  a licence key. A key is checked once online and swapped for a signed
  token that HLMT then checks offline; it re-checks about weekly and keeps
  working for 30 days if it can't. Removing the licence frees the key for
  another install. Nothing is sent anywhere without a licence key.
- **Reminder to back up `secret.key`.** *Settings → Backup & restore
  settings* shows where `hlmt.db` and `secret.key` are on this install,
  that a full backup needs both, and what happens if the key is lost.

## v0.2.0 (7 December 2026)

> **Upgrade note: back up `secret.key`.** From v0.2.0, saved passwords and
> tokens are encrypted in `hlmt.db` with a key in `secret.key`, made next to
> the database on first start. **Any backup or move of `hlmt.db` must
> include `secret.key` too.** A database restored without its own key won't
> start, and if the key is lost those secrets can't be recovered. See
> [guides/backups.md](guides/backups.md).

- **Device groups and a Devices page.** Devices have their own sidebar
  page. Admins can add, rename, reorder and remove groups (Network,
  Storage, Hypervisors...), and **Group by device type** sets them up in one
  click. A new **Container** device type. The dashboard lists devices by
  group, and chips filter the dashboard, Devices page and Events by group.
- **Faster 7-day graphs**, and adding a device no longer stalls HLMT while
  its earlier logs are linked to it.
- **Saved passwords and tokens are encrypted** (AES-256-GCM) with a key in
  `secret.key`. New `-rotate-key` and `-forget-secrets` commands, and
  `HLMT_SECRET_KEY_FILE` for Docker secrets.
- **Exports with secrets need your password and a passphrase**, and the
  whole file is encrypted with that passphrase.
- **Signed updates.** Releases include a signature of `SHA256SUMS`, and
  *Settings → Updates* refuses a release whose checksums aren't signed by
  the key built into HLMT.
- **Browser security headers and a strict Content-Security-Policy.**
- **Reverse proxy support and built-in HTTPS.** `trusted_proxies`, Secure
  cookies behind a proxy, and HTTPS with your own certificate or a
  self-signed one.
- **Stronger password rules and per-account sign-in backoff** that
  survives restarts.
- **Session list and idle timeout.** See and end your signed-in sessions;
  sessions end after 7 days without use.
- **First-run setup code.** Creating the first admin needs a one-time code
  from HLMT's log.
- **Audit log** under *Settings → Users*, kept 90 days.
- **Only from certain networks:** optional `http.allow` /
  `HLMT_HTTP_ALLOW` limits which networks can open the dashboard.
- **Passkeys** as a sign-in option alongside two-factor codes.
- **A software bill of materials** (`hlmt-sbom.cdx.json`) with each release.
- Tighter file permissions, and the parser test box is admins only.

## v0.1.5 (6 December 2026)

- **Docker works on Unraid and other NAS bind mounts** (`PUID`/`PGID`), plus
  an Unraid template.
- **Unraid starter parsers:** web UI sign-ins, array start/stop, disk
  errors, parity checks and Unraid notifications.
- **Firewall rule names in the Realtime view** from UniFi's `DESCR`, and the
  UniFi starter parsers capture `rule_id` and `rule`.
- **Two-factor sign-in** with authenticator apps and recovery codes.
- **Email and push alerts** (ntfy, Pushover, Gotify, webhooks). *From
  v0.4.0, alert notifications are part of HLMT Pro, which is coming soon.*
- **SNMP informs** are acknowledged in v2c and v3.
- **Realtime view:** the firewall now sits in the centre.
- **Keeps up with much busier firewalls:** syslog is parsed on every CPU
  core, and 30-day graphs use hourly roll-ups.

## v0.1.4 (2 December 2026)

- **Updates:** fast live database backup, and the new version installs
  itself.
- **Back up and restore settings** to a JSON file, with a preview before
  import.

## v0.1.3 (2 December 2026)

- **SNMPv3 traps** are accepted.
- A clear message when settings can't be saved while HLMT is indexing after
  an update.
- **Busy firewall logs stored compactly**, with their own retention, and
  logs are no longer lost while the database is busy.

## v0.1.2 (2 December 2026)

- **Updates** back up the database while HLMT keeps running.
- **Events filters stay quick** on big databases, and searches can't hang
  HLMT.
- **Database size limit** in *Settings → Database*.
- **Earlier events follow a newly added device.**
- **SNMPv3 polling** and a **per-device poll interval**.
- **Pause** monitoring for a single device.

## v0.1.1 (1 December 2026)

- Device graphs keep showing when HLMT is busy.

## v0.1.0 (1 December 2026)

First release.

- SNMP polling and device graphs (CPU, memory, disk, interfaces).
- Syslog and SNMP trap collection, and the Events page.
- Sign-in, multiple user accounts with Admin and Viewer roles.
- Custom regex parsers with a live tester, import/export and a starter
  pack.
- Firewall log parsing and the **Realtime view** for firewalls, with
  filters and flood handling.
- HLMT health on the dashboard.
- Services, ports and theme managed from Settings; light, dark and system
  themes; full-width layout on wide screens.
- Proxmox LXC install and Docker image (amd64 and arm64).
- Check for and install updates from Settings.
