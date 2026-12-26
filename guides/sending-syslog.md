# Sending syslog to HLMT

HLMT listens for syslog on **UDP 514** by default (RFC 3164 and RFC 5424).
Change the port under *Settings → Services* if you need to.

Messages from a device's IP are linked to that device; anything else is kept
under its sender IP (shown as *unknown*). If you add the device later, its
earlier messages are linked to it too.

Messages are tagged by your [parsers](../parsers/README.md) first, then
HLMT's built-in rules (link up/down, firewall, failed login, login,
restart, file access).

## Device setup

Replace `<hlmt-ip>` with HLMT's address (the LXC's IP, or the Docker host).

- **UniFi** (Network app): *Settings → CyberSecure → Traffic Logging*
  (older: *Settings → System → Advanced → Remote Logging*). Turn on
  **Activity Logging (Syslog)** / **SIEM Server**, server `<hlmt-ip>`, port
  `514`. Tick the firewall rules you want logged.
- **Synology** (DSM): *Log Center → Log Sending → Send logs to a syslog
  server*: server `<hlmt-ip>`, port `514`, protocol **UDP**, format BSD or
  IETF.
- **Proxmox VE / Debian / Ubuntu**: with rsyslog (`apt install rsyslog` if
  it's missing):

  ```sh
  echo '*.* @<hlmt-ip>:514' > /etc/rsyslog.d/90-hlmt.conf
  systemctl restart rsyslog
  ```

- **Unraid**: *Settings → Syslog Server*: **Remote syslog server**
  `<hlmt-ip>`, port `514`, protocol **UDP**, **Apply**. See the
  [Unraid parsers](../parsers/unraid/README.md) for forwarding Unraid's own
  notifications.
- **Palo Alto Networks, Fortinet, Cisco, pfSense**: see the setup notes in each vendor's
  folder under [parsers/](../parsers/README.md).

## Firewall logs and the Realtime view

Firewalls and routers get a **Realtime view** (open the device, click
**Realtime view**) showing blocked and allowed traffic live. HLMT reads
iptables-style logs (UniFi, ufw: `SRC=`, `DST=`, `SPT=`, `DPT=`, `PROTO=`,
`[RULE-D-...]`, `DESCR="..."`) by itself. For other firewalls, a parser
that captures `src` and `dst` (and optionally `sport`, `dport`, `proto`,
`action`, `rule`) feeds the view.

Firewall logs can be very busy. They're stored compactly, kept 7 days by
default (*Settings → Database → Firewall logs*), and the dashboard's
**HLMT health** card shows the current log rate.

## Keep the listeners private

Syslog and traps are plain UDP with no sign-in: anything that can reach
ports 514 and 162 can send HLMT events. Keep those ports on a network only
your devices use, block them from other VLANs, and never forward them from
the internet.

## Too many logs?

See [Troubleshooting → One device is flooding HLMT](troubleshooting.md#one-device-is-flooding-hlmt-with-logs).
