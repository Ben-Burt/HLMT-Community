# Backups and the secret key

## The two files that matter

HLMT keeps everything in its data folder:

| Install | Data folder |
|---|---|
| Proxmox LXC | `/var/lib/hlmt/` inside the container |
| Docker | `/data` (the `hlmt-data` volume or the folder you mapped) |
| Unraid | `/mnt/user/appdata/hlmt/` |

- `hlmt.db`: devices, settings, users, graphs and events.
- `secret.key`: the key that encrypts saved passwords and tokens in
  `hlmt.db` (SNMP communities, SNMPv3 passwords, two-factor secrets,
  notification credentials).

**Always back up `hlmt.db` and `secret.key` together.** A database restored
without its own key won't start. If the key is lost, the encrypted secrets
in that database can't be recovered by anyone; HLMT's
`-forget-secrets` command clears them so HLMT can start again, and you
re-enter SNMP secrets and set up two-factor again.

*Settings → Backup & restore settings* shows where both files are on your
install.

## How to back up

- **Proxmox:** back up the whole container (*Backup* in the Proxmox UI or
  `vzdump`). Both files are on the container's own disk.
- **Docker:** back up the whole `/data` volume or folder, ideally with the
  container stopped. If you set `HLMT_SECRET_KEY_FILE`, back that up too.
- **Unraid:** back up `/mnt/user/appdata/hlmt` (the Appdata Backup plugin
  does this, with the container stopped).

## Settings export (moving HLMT)

*Settings → Backup & restore settings → Export settings* downloads a JSON
file of your setup: devices, groups, parsers, services, database settings,
alert rules and users. Graphs and events aren't included.

- A normal export **leaves secrets out** and is safe to keep anywhere.
- **Export with secrets…** asks for your password (and two-factor code)
  again and encrypts the whole file with a passphrase you choose. Keep the
  passphrase somewhere other than the file. It doesn't need `secret.key`.

**Import settings…** shows a preview of what would change and lets you
merge or replace. To move HLMT to a new machine: export with secrets,
install HLMT on the new machine, create the first admin, import the file,
then point your devices at the new address. To keep graphs and events too,
copy the data folder (both files) instead.

**Never share settings exports, `secret.key`, `hlmt.db` or database
backups** in issues or discussions.

## Changing the key

`hlmt -rotate-key` re-encrypts everything with a new key while HLMT is
stopped, keeping the old one as `secret.key.old` for older backups.

Proxmox:

```sh
pct exec <container-id> -- systemctl stop hlmt
pct exec <container-id> -- runuser -u hlmt -- hlmt -config /etc/hlmt/config.yaml -rotate-key
pct exec <container-id> -- systemctl start hlmt
```

Docker Compose: `docker compose stop hlmt`, then
`docker compose run --rm hlmt -rotate-key`, then `docker compose start hlmt`.
