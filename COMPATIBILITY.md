# Device compatibility

HLMT works with devices through open standards rather than vendor
integrations:

- **SNMP polling** (v1, v2c, v3) for graphs, using standard MIBs:
  SNMPv2-MIB (up/down, uptime), HOST-RESOURCES-MIB and UCD-SNMP-MIB (CPU,
  memory, disk), IF-MIB (interface traffic and link state), plus
  SYNOLOGY-*-MIB for Synology temperatures and disk/RAID health.
- **Syslog** (UDP, RFC 3164 and RFC 5424) for events, sorted by
  [parsers](parsers/) and HLMT's built-in rules.
- **SNMP traps and informs** (v1, v2c, v3) for link up/down, restarts and
  other notifications.

So most network gear, servers and NAS devices that support SNMP and syslog
can be monitored. How *well* depends on which MIBs the device implements
and what its logs look like, which is what this page tracks.

## Status levels

| Status | Meaning |
|---|---|
| ✅ **Verified** | Tested by the HLMT developer on real hardware or software with a released HLMT version. Details in [device-compatibility/verified/](device-compatibility/verified/). |
| 🟦 **Community-reported** | Reported working (fully or partly) by a community member. **Not tested by the HLMT developer**; results may vary by model and firmware. Details in [device-compatibility/community/](device-compatibility/community/). |
| 🟨 **Starter parsers only** | HLMT ships parsers for this vendor's documented log formats, but no verified or community report exists yet. Parsers don't by themselves mean SNMP polling or traps work. |
| ⬜ **Testing requested** | Not tested yet. Likely to work for standard SNMP and syslog; reports wanted. |

Community-reported results are never shown as Verified. A platform only
moves to Verified after the HLMT developer has tested it.

## Summary

| Vendor / platform | Status | SNMP polling | Syslog | Traps | Parsers |
|---|---|---|---|---|---|
| UniFi Network (gateways, APs, switches) | ✅ Verified | ✅ | ✅ | n/a (UniFi doesn't send traps) | [unifi](parsers/unifi/) |
| UniFi firewall (gateway firewall logs) | ✅ Verified | n/a | ✅ incl. Realtime view | n/a | [unifi](parsers/unifi/) |
| Palo Alto Networks (PAN-OS) | ✅ Verified | To be confirmed | ✅ | Not yet reported | [palo-alto-networks](parsers/palo-alto-networks/) |
| Synology DSM | ✅ Verified | ✅ incl. temperatures, disk/RAID health | ✅ | Not yet reported | [synology](parsers/synology/) |
| Proxmox VE | ✅ Verified | ✅ (net-snmp) | ✅ | ✅ (net-snmp) | [proxmox](parsers/proxmox/) |
| Fortinet FortiGate | 🟨 Starter parsers only | | | | [fortinet](parsers/fortinet/) |
| Cisco ASA / IOS | 🟨 Starter parsers only | | | | [cisco](parsers/cisco/) |
| Unraid | 🟨 Starter parsers only (HLMT also runs on Unraid via its template) | | | | [unraid](parsers/unraid/) |
| Linux (rsyslog, sshd, net-snmp) | 🟨 Starter parsers only | | | | [linux](parsers/linux/) |
| MikroTik | ⬜ Testing requested | | | | |
| pfSense | ⬜ Testing requested | | | | [pfsense](parsers/pfsense/) |
| OPNsense | ⬜ Testing requested | | | | |
| TrueNAS | ⬜ Testing requested | | | | |
| TP-Link Omada | ⬜ Testing requested | | | | |
| Aruba | ⬜ Testing requested | | | | |
| Juniper | ⬜ Testing requested | | | | |
| Check Point | ⬜ Testing requested | | | | |
| QNAP | ⬜ Testing requested | | | | |

Blank cells mean no verified or community result yet.

<!-- Maintainers: when a community report is accepted, add a row (or update
     the status) with 🟦 and link the report file. Only the developer moves
     a platform to ✅. -->

## Report a device

Open a **[Device compatibility report](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=3-device_compatibility.yml)**.
It asks for the vendor, model, firmware, SNMP version, which metrics work,
syslog and trap support, and your HLMT version. Accepted reports are added
to [device-compatibility/community/](device-compatibility/community/) and
the table above as 🟦 Community-reported.

You can also open a pull request adding a file based on
[device-compatibility/TEMPLATE.md](device-compatibility/TEMPLATE.md).

## Known limits

- Graphs need the device to implement the standard MIBs above. Devices
  that only offer vendor-specific MIBs may show up/down and interfaces but
  not CPU, memory or disk.
- Temperatures and disk/RAID health are currently read only for Synology
  (device type **NAS**).
- UniFi devices don't send SNMP traps; use syslog instead.
- Syslog is received over **UDP** only.
