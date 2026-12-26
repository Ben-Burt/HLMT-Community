# First steps after installing

## 1. Create the admin account

Open `http://<hlmt-ip>:8080`. The first visit asks for:

- the one-time **setup code**, so nobody else on your network can create
  the first account before you. The Proxmox installer prints it; otherwise
  it's in HLMT's log (`docker logs hlmt`, or `journalctl -u hlmt | grep
  setup_code` in the LXC) and in `setup-code` in the data folder until the
  account exists;
- a username and a password of at least 10 characters that isn't a common
  password.

## 2. Secure your account

- **Two-factor sign-in:** *Settings → Account → Set up two-factor sign-in*.
  Scan the QR code with any authenticator app and keep the 10 recovery
  codes somewhere safe.
- **Passkeys:** once two-factor is on, *Settings → Account → Passkeys* can
  add Touch ID, Windows Hello, a phone or a security key. Browsers only
  allow passkeys over HTTPS with a host name (or `http://localhost`), not on
  a bare IP address. Turn HTTPS on under *Settings → HTTPS* (see
  [reverse-proxy-https.md](reverse-proxy-https.md)).
- **More people:** *Settings → Users*. **Admins** can change everything;
  **Viewers** can look at the dashboard, graphs, events and parsers but
  can't change settings.

## 3. Add your devices

*Devices → Add device*. Pick a device type (Router, Firewall, Switch,
Access point, Server, NAS, Container or Other), enter its address and SNMP
settings, and click **Test connection**. Then tick the interfaces you want
graphed. See [SNMP polling](snmp-polling.md) for how to turn SNMP on for
common devices.

Device groups (Network, Storage, Hypervisors...) are managed on the
**Devices** page; **Group by device type** sets them up in one click.

## 4. Send logs and traps

Point each device's syslog at HLMT's address, UDP 514, and SNMP traps at
UDP 162. See [Sending syslog](sending-syslog.md) and
[SNMP traps](snmp-traps.md).

## 5. Add parsers

*Parsers → Starter pack* adds ready-made parsers for UniFi, Synology,
Proxmox, Unraid, SSH, Fortinet, Cisco and Palo Alto Networks. Community parsers
are in [parsers/](../parsers/README.md).

## Plans

HLMT runs on the **Free** plan without a licence key: up to **5 devices**
and **7 days** of history. Devices over the limit are kept but not polled,
and older history is hidden rather than deleted.

**HLMT Pro** (more devices, 30 days of history, and email and push alert
notifications) is **coming soon** and not yet on sale. See
[www.hlmt.io](https://www.hlmt.io) for current plans and pricing.

## Settings worth knowing

| Where | What |
|---|---|
| *Settings → Services* | Turn the SNMP poller and the syslog and trap listeners on or off, change their ports and the default poll interval. Applied straight away. |
| *Settings → Database* | Database size limit (20 GB by default), firewall log retention and trimming, and the current log rate and growth. |
| *Settings → Backup & restore settings* | Export or import your setup. See [Backups](backups.md). |
| *Settings → Updates* | Check for and install new versions. See [Updating](updating.md). |
| *Settings → Users → Audit log* | Sign-ins, account changes, exports and updates, kept 90 days. |
