# Updating HLMT

Updating keeps your devices, history, parsers, accounts and settings.

## Proxmox LXC: from the dashboard

**Settings → Updates** (admins) checks for new releases twice a day and when
you click **Check now**. When one is available, the sidebar shows an
**Update** link and Settings lists each newer release with its notes.
**Install** then:

1. downloads the release for this machine (amd64 or arm64) from
   `downloads.hlmt.io` and checks it against the release's signed
   `SHA256SUMS`. A release with an edited or unsigned checksum file is
   refused and nothing changes;
2. backs up the database while HLMT keeps running (untick **Back up the
   database first** to skip this);
3. swaps in the new version and restarts HLMT, usually in under a minute;
4. if the new version doesn't start, puts the old version and the database
   backup back automatically.

Backups are listed under **Settings → Updates → Database backups**; delete
them once you're happy with the update.

You can also update from the Proxmox host:

```sh
bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)" -- --update <container-id>
```

### If an update gets stuck

On the Proxmox host:

```sh
pct exec <container-id> -- journalctl -u hlmt-update -n 30 --no-pager
pct exec <container-id> -- systemctl status hlmt --no-pager
```

To cancel a stuck update (HLMT keeps running the old version):

```sh
pct exec <container-id> -- bash -c 'systemctl stop hlmt-update; rm -f /var/lib/hlmt/update/request /var/lib/hlmt/update/status.json'
```

To go back to the previous version by hand:

```sh
pct exec <container-id> -- bash -c 'systemctl stop hlmt-update hlmt; mv /usr/local/bin/hlmt.prev /usr/local/bin/hlmt; systemctl start hlmt'
```

## Docker

```sh
docker compose pull && docker compose up -d
```

The dashboard's Updates page shows these commands for Docker installs.

## Unraid

Docker tab → **Check for Updates** → **Apply Update**.

## Upgrading from v0.3.0 or older

From v0.4.0 updates come from `downloads.hlmt.io` instead of GitHub. Installs
on v0.3.0 or older need **one** manual update to v0.4.0 (Proxmox: the
`--update` command above; Docker and Unraid: pull the new image). After
that, updates work from the dashboard again.

## Release notes

See [CHANGELOG.md](../CHANGELOG.md).
