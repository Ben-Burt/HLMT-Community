# Troubleshooting

Can't find your answer? Search [issues](https://github.com/Ben-Burt/HLMT-Community/issues)
and [discussions](https://github.com/Ben-Burt/HLMT-Community/discussions), or
open a [support request](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=5-support.yml).

## Where are HLMT's logs?

- Proxmox LXC: `pct exec <container-id> -- journalctl -u hlmt -n 100 --no-pager`
- Docker / Unraid: `docker logs hlmt` (Unraid: the container's **Logs** icon)

Sanitise logs before posting them.

## I can't find the setup code

It's printed by the Proxmox installer, logged at start-up (`docker logs hlmt`,
or `journalctl -u hlmt | grep setup_code`) and saved as `setup-code` in the
data folder until the first account exists. A new code is made each time
HLMT starts without an account.

## Test connection fails

- Check SNMP is turned on on the device and allows HLMT's address.
- v1/v2c: the community must match exactly.
- v3: the error says whether the user, authentication or decryption is
  wrong. On UniFi, use the same password for both and try Encryption
  *None* if decryption fails.
- Check nothing between HLMT and the device blocks UDP 161.

## Events show up under the wrong address or as *unknown*

- *unknown* means the sender's IP doesn't match a device. Add the device
  with that address; earlier events are linked to it automatically.
- On Docker, if every event comes from the Docker host or a `172.x`
  address, use host networking. See [install-docker.md](install-docker.md#host-networking).

## No syslog or traps arriving

- *Settings → Services*: are the listeners on, and on the ports you expect?
- With Docker, are the UDP ports mapped (`514:514/udp`, `162:162/udp`)?
- Is a firewall on the host or network blocking UDP 514/162?
- Is the device **paused**? Paused devices' logs are ignored.

## Graphs are slow to appear after a restart or update

On a big database the first page loads after a restart can be slow while
the database warms up, and the first start after an upgrade may build
indexes in the background. Device pages keep retrying until graphs appear.
This normally settles within a few minutes.

## Settings can't be saved right after an update

While HLMT builds new indexes after an upgrade, admins see a yellow
*HLMT is indexing events after an update* banner and saves are refused
straight away (nothing is changed). Try again once the banner is gone.

## One device is flooding HLMT with logs

Some devices send far more syslog than you'd expect (a UniFi access point
with debug logging can send around 100 messages a second).

**Spot it:** on the **Events** page, pick the last 15 minutes and
*Everything*; the sender filling page after page is the one. The
**HLMT health** card shows the log rate, and *Settings → Database*
estimates growth per day.

**Quick fix:** **Pause** the device on the **Devices** page.

**Cut it,** best first:

1. Send logs from fewer devices. With UniFi, point only the gateway (or the
   Network app's SIEM / activity logging) at HLMT, not every AP and switch.
2. Turn down the device's log level, and untick logging on firewall rules
   you don't need to watch.
3. Make a parser that matches the noisy lines with **Don't store it**
   (`"action": "drop"`). Hiding doesn't save space; dropping does.

The database size limit in *Settings → Database* (20 GB by default)
deletes the oldest events early if needed.

## Forgot the password or lost two-factor

See [install-proxmox.md](install-proxmox.md#forgot-the-admin-password) or
[install-docker.md](install-docker.md#useful-commands).
