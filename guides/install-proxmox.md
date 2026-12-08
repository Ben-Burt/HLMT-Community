# Install on Proxmox VE

The installer creates an unprivileged Debian LXC container on your Proxmox
host and installs HLMT in it from the public HLMT image. No GitHub account
or token is needed.

## Install

On the Proxmox host's shell, as root:

```sh
bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)"
```

> As with any script piped from the internet, you can download it first
> and read it: `curl -fsSL -o proxmox.sh https://hlmt.io/install/proxmox.sh`.

The script shows the settings it will use (container ID, storage, network
and so on) and lets you accept or change them. It takes a few minutes and
prints, at the end:

- the dashboard address, `http://<container-ip>:8080`;
- the one-time **setup code** you need to create the admin account.

Then continue with [First steps](first-steps.md).

### Presetting settings

Any setting can be preset with an environment variable to skip its
question. Add `-y` to accept the defaults for the rest:

```sh
CTID=120 CT_IP=192.168.1.50/24 CT_GW=192.168.1.1 CT_CORES=2 CT_RAM=2048 CT_DISK=16 \
  bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)" -- -y
```

Available settings: `CTID`, `CT_HOSTNAME`, `CT_CORES`, `CT_RAM`, `CT_DISK`,
`CT_STORAGE`, `TMPL_STORAGE`, `CT_BRIDGE`, `CT_IP` (`dhcp` or CIDR),
`CT_GW`, `CT_VLAN`, `DEBIAN` (13, falls back to 12), `HLMT_TAG` (image tag,
default `latest`).

## How big?

A lab of under 20 devices needs little: 2 cores, 2 GB RAM and 16 GB of disk
is plenty. The **HLMT health** card on the dashboard tells you if it's
getting tight.

## Where things are inside the container

| What | Where |
|---|---|
| Program | `/usr/local/bin/hlmt` |
| System settings | `/etc/hlmt/config.yaml` (you rarely need to edit it) |
| Database and secret key | `/var/lib/hlmt/hlmt.db` and `/var/lib/hlmt/secret.key` |
| Logs | `journalctl -u hlmt -f` |

Run commands inside the container from the Proxmox host with
`pct exec <container-id> -- <command>`.

## Forgot the admin password?

```sh
pct exec <container-id> -- runuser -u hlmt -- hlmt -config /etc/hlmt/config.yaml -reset-password admin
```

It prints a new random password and signs out every browser. Works for any
username. If you've lost two-factor codes as well:

```sh
pct exec <container-id> -- runuser -u hlmt -- hlmt -config /etc/hlmt/config.yaml -reset-2fa admin
```

## Updating

From the dashboard: **Settings → Updates → Install**. Or from the Proxmox
host:

```sh
bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)" -- --update <container-id>
```

See [Updating HLMT](updating.md).
