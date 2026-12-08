# Unraid parsers

**Covers:** Unraid servers.

**Status:** starter parsers, written from the vendor's documented log formats and shipped with HLMT. Test them against your own logs. For tested devices, see [COMPATIBILITY.md](../../COMPATIBILITY.md).

## Files

- [`unraid-starter.json`](./unraid-starter.json): 9 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Unraid: web UI sign-in | login | tag |
| Unraid: failed web UI sign-in | auth | tag |
| Unraid: array started or stopped | Array | tag |
| Unraid: disk read or write error | Storage | tag |
| Unraid: parity errors found | Parity check | tag |
| Unraid: parity check | Parity check | tag |
| Unraid: alert (disk disabled, overheating...) | Storage | tag |
| Unraid: warning (SMART, disk space...) | Storage | tag |
| Unraid: notice (parity check result...) | Unraid notice | tag |

## Sending logs to HLMT

In Unraid: *Settings → Syslog Server*: set **Remote syslog server** to HLMT's address, port `514`, protocol **UDP**, and click **Apply**.

Unraid sends its own notifications (disk disabled, SMART warnings, parity results) only to its notification agents, not syslog. To get them into HLMT, add the small agent in [examples/unraid/HLMT-notify-agent.sh](../../examples/unraid/HLMT-notify-agent.sh) and tick **Agents** under *Settings → Notification Settings*. The three *Unraid: alert / warning / notice* parsers then tag them.

## Notes

- SSH logins on Unraid are covered by the [Linux](../linux/) SSH parsers.
- The disk error and parity parsers use the array driver's kernel messages.

## Contributing

Improvements and parsers for other Unraid log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
