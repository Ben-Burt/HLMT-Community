# SNMP polling

HLMT polls each device over SNMP v1, v2c or v3 (every minute by default)
for its graphs. Turn SNMP on on the device, then add it under
*Devices → Add device* and click **Test connection**.

## What gets collected

| Metric | From | Devices |
|---|---|---|
| Up/down, uptime | SNMPv2-MIB | all |
| CPU % | HOST-RESOURCES-MIB, or UCD-SNMP-MIB CPU counters | all |
| Memory % (excluding buffers/cache) | UCD-SNMP-MIB, or HOST-RESOURCES-MIB | all |
| Disk space % per volume | HOST-RESOURCES-MIB | all |
| Traffic in/out and link state per interface | IF-MIB (64-bit counters on v2c) | all |
| System and disk temperatures, system/disk/RAID health | SYNOLOGY-*-MIB | NAS (Synology) |

Graphs cover 1 hour, 24 hours, 7 days and 30 days (history depends on your
plan: 7 days on Free).

## SNMPv3

Pick **v3** on the device form and enter the user name. *Authentication*
(SHA, SHA-224/256/384/512 or MD5) and *Encryption* (AES, AES-192/256, the
Cisco-style AES-192C/256C, or DES) can each be *None*, giving the three
SNMPv3 security levels. Passwords are at least 8 characters. Saved
passwords are never shown again; leave the boxes blank when editing to keep
them. **Test connection** says which part is wrong: unknown user,
authentication failed, or decryption failed.

## Poll interval

Each device has a **Poll** setting from every 15 seconds to hourly, or
*Default* to follow *Settings → Services*.

## Device setup

Menu names move between firmware versions; these are the usual places.

### UniFi (UniFi Network)

*Settings → System → Advanced → SNMP Monitoring* (on some versions
*Settings → Services → SNMP*). Enable **Version 1/2C** and set the
community. Add the gateway (UDM/UCG/UXG) as *Router* or *Firewall*, switches
as *Switch* and access points as *Access point*.

For SNMPv3, enable **Version 3** and set a user name and password. UniFi
only asks for one password, so in HLMT use *SHA* and *AES* with that same
password for both. If Test connection reports a decryption error, set
Encryption to *None*.

### Synology (DSM)

*Control Panel → Terminal & SNMP → SNMP*. Tick **Enable SNMP service** and
**SNMPv1, SNMPv2c service**, and set the community. For SNMPv3, tick
**SNMPv3 service** instead, set the user, protocol and password, and tick
**Enable SNMP privacy** with its protocol and password. Add it as type
**NAS** to also get temperatures and disk/RAID health.

### Proxmox VE (and other Debian/Ubuntu hosts)

On each node, `apt install snmpd`, then in `/etc/snmp/snmpd.conf` replace
the `agentaddress` line with `agentaddress udp:161` and add
`rocommunity <community> <hlmt-ip>`. Run `systemctl restart snmpd` and add
the node as type **Server**. See
[examples/proxmox/snmpd-hlmt.conf](../examples/proxmox/snmpd-hlmt.conf),
including SNMPv3.

### Anything else

Most routers, switches, firewalls, NAS devices and servers that support
SNMP work for the basics (up/down, interfaces) as long as they implement
IF-MIB; CPU, memory and disk need HOST-RESOURCES-MIB or UCD-SNMP-MIB.
Please [report how it went](../COMPATIBILITY.md#report-a-device).

## Pausing a device

**Pause** (on the Devices page or the device's own page) stops polling and
ignores the device's syslog and traps without removing it. It shows as
*Paused*, not down. **Resume** starts again straight away.
