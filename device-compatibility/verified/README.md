# Verified compatibility

✅ Platforms tested by the HLMT developer with a released version of HLMT.
Only the maintainer adds or changes entries here.

| Platform | Tested with (model / version) | HLMT version | SNMP | Syslog | Traps | Notes |
|---|---|---|---|---|---|---|
| UniFi Network (gateway, APs, switches) | _To be confirmed_ | v0.4.0 | ✅ | ✅ CEF events and firewall logs | n/a | Firewall logs feed the Realtime view with no parser needed |
| Palo Alto Networks PAN-OS | _To be confirmed_ | v0.4.0 | _To be confirmed_ | ✅ default CSV format | | |
| Synology DSM | _To be confirmed_ | v0.4.0 | ✅ | ✅ BSD and IETF | | Add as type NAS for temperatures and disk/RAID health |
| Proxmox VE | _To be confirmed_ | v0.4.0 | v2c, v3 (net-snmp) | ✅ via rsyslog | ✅ v2c, v3, informs (net-snmp) | |

Setup steps for each are in [guides/](../../guides/).
