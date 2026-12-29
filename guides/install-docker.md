# Install with Docker

The HLMT image is public at `ghcr.io/hlmt-io/hlmt` for **amd64** and
**arm64** (a Raspberry Pi 4 or 5 works). Everything HLMT keeps is in one
folder inside the container, `/data`.

Installs that use the first address, `ghcr.io/ben-burt/hlmt`, keep getting
every release. To switch, change the image name and update as usual.

## Docker Compose

Copy [examples/docker/docker-compose.yml](../examples/docker/docker-compose.yml)
into a new folder, then:

```sh
docker compose up -d
docker logs hlmt        # shows the one-time setup code
```

## docker run

```sh
docker run -d --name hlmt --restart unless-stopped \
  -p 8080:8080 -p 514:514/udp -p 162:162/udp \
  -v hlmt-data:/data ghcr.io/hlmt-io/hlmt:latest
```

Open `http://<docker-host>:8080`, enter the setup code from `docker logs
hlmt` and create the admin account. Then point your devices' syslog at
`<docker-host>` UDP 514 and traps at UDP 162. See
[First steps](first-steps.md).

Suggested size: 1 to 2 cores, 1 GB RAM and 10 GB free for the volume.

## Ports

To use different ports on the Docker host, change only the left-hand
number, e.g. `"5514:514/udp"`, and point your devices at that. Leave the
syslog and trap ports under **Settings → Services** as they are: changing
them there moves the port *inside* the container.

## Host networking

If events show up under your Docker host's address or a `172.x` address
instead of each device's own IP (Docker Desktop, rootless Docker and some
firewall setups hide the sender), use `network_mode: host` instead of
`ports:`. Ports 514 and 162 still work: HLMT keeps only the right to use
low ports when it drops root. Don't start the container with `user:` or
`--user`; that skips the folder setup.

## Folder permissions (PUID / PGID)

HLMT starts as root only long enough to create `/data` and give it to the
`PUID`/`PGID` user and group (65532 by default), then runs as that user.
If you bind-mount a host folder (Synology, TrueNAS, Unraid), set `PUID` and
`PGID` to the owner you want for the files (`PUID=0` keeps HLMT running as
root). If it still can't write, for example on NFS that refuses `chown`, it
stops with *can't write to the data folder /data as user …* and says what
to change.

## Environment variables

| Variable | What it does |
|---|---|
| `TZ` | Time zone for logs, e.g. `Australia/Sydney` |
| `PUID`, `PGID` | User and group that own `/data` and run HLMT |
| `HLMT_TRUSTED_PROXIES` | Reverse proxy addresses to trust (comma-separated). See [reverse-proxy-https.md](reverse-proxy-https.md) |
| `HLMT_SECURE_COOKIES` | `auto`, `always` or `never` |
| `HLMT_TLS`, `HLMT_TLS_CERT`, `HLMT_TLS_KEY` | Serve HTTPS directly (`HLMT_TLS=self-signed`, or a certificate and key) |
| `HLMT_HTTP_ALLOW` | Only allow the dashboard from these networks (comma-separated CIDRs) |
| `HLMT_SECRET_KEY_FILE` | Keep `secret.key` somewhere other than `/data`, e.g. a Docker secret |

## Updating

```sh
docker compose pull && docker compose up -d
```

Your devices, history, parsers, accounts and secret key are kept in the
`/data` volume. `latest` follows the newest build; version tags are also
published if you'd rather update on your own schedule.

## Useful commands

```sh
docker logs -f hlmt                          # logs
docker exec hlmt hlmt -reset-password admin  # forgot the password
docker exec hlmt hlmt -reset-2fa admin       # lost two-factor codes
```

`docker ps` shows the container as *healthy* once the dashboard answers.

**Back up the whole `/data` volume**, not just `hlmt.db`: see
[Backups and the secret key](backups.md).
