# Proxmox parsers

**Covers:** Proxmox VE nodes and clusters.

**Status:** starter parsers shipped with HLMT. This platform has been tested by the HLMT developer (see [COMPATIBILITY.md](../../COMPATIBILITY.md)), but not every parser has been checked against every model and firmware version. Test them against your own logs.

## Files

- [`proxmox-starter.json`](./proxmox-starter.json): 4 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Proxmox: task failed | Proxmox task | tag |
| Proxmox: VM or container started/stopped | VM | tag |
| Proxmox: backup job | Backup | tag |
| Proxmox: cluster and quorum | Cluster | tag |

## Sending logs to HLMT

On each node: `apt install rsyslog` if needed, then `echo '*.* @<hlmt-ip>:514' > /etc/rsyslog.d/90-hlmt.conf` and `systemctl restart rsyslog`. See [guides/sending-syslog.md](../../guides/sending-syslog.md) for SNMP traps from `snmpd`.

## Notes

- SSH logins on Proxmox are covered by the [Linux](../linux/) SSH parsers.

## Contributing

Improvements and parsers for other Proxmox log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
