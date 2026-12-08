# Linux parsers

**Covers:** Any Linux system or appliance that sends syslog (Debian, Ubuntu, Proxmox, Unraid, Synology, UniFi OS...).

**Status:** starter parsers, written from the vendor's documented log formats and shipped with HLMT. Test them against your own logs. For tested devices, see [COMPATIBILITY.md](../../COMPATIBILITY.md).

## Files

- [`linux-starter.json`](./linux-starter.json): 4 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| SSH: login | login | tag |
| SSH: failed login | auth | tag |
| Time sync | Time sync | hide |
| Scheduled jobs (cron) | Cron | hide |

## Sending logs to HLMT

With rsyslog: `echo '*.* @<hlmt-ip>:514' > /etc/rsyslog.d/90-hlmt.conf` and `systemctl restart rsyslog`. On systems that only have systemd-journald, install rsyslog first (`apt install rsyslog`); it reads the journal and forwards it.

## Notes

- *Time sync* and *Scheduled jobs (cron)* hide routine noise. Edit or disable them if you want to see those lines.

## Contributing

Improvements and parsers for other Linux log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
