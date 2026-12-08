# Synology parsers

**Covers:** Synology NAS running DSM.

**Status:** starter parsers shipped with HLMT. This platform has been tested by the HLMT developer (see [COMPATIBILITY.md](../../COMPATIBILITY.md)), but not every parser has been checked against every model and firmware version. Test them against your own logs.

## Files

- [`synology-starter.json`](./synology-starter.json): 7 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Synology: file access | file_access | hide |
| Synology: sign-in | login | tag |
| Synology: failed sign-in | auth | tag |
| Synology: IP blocked | Firewall block | tag |
| Synology: backup failed | Backup | tag |
| Synology: backup finished | Backup | tag |
| Synology: disk or volume problem | Storage | tag |

## Sending logs to HLMT

In DSM: *Log Center → Log Sending → Send logs to a syslog server*: server = HLMT's address, port `514`, transfer protocol **UDP**, format **BSD** or **IETF** (both work). For SNMP polling, add the NAS in HLMT as type **NAS** to also get temperatures and disk/RAID health.

## Notes

- *Synology: file access* is very chatty and hidden by default. If you don't want per-file logs at all, turn off the SMB/NFS transfer logs in DSM.

## Contributing

Improvements and parsers for other Synology log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
