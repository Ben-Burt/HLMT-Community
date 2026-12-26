# pfSense parsers

**Covers:** pfSense firewall (filter) logs, web UI sign-ins and gateway monitoring.

**Status:** written from Netgate's documented log formats and published sample logs. **Not yet tested on a real pfSense**, so check them against your own logs and please [report how it went](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=3-device_compatibility.yml). For tested devices, see [COMPATIBILITY.md](../../COMPATIBILITY.md).

## Files

- [`pfsense-parsers.json`](./pfsense-parsers.json): 6 parsers. Download it and add it in HLMT with **Parsers → Import**. No HLMT update is needed; it was checked with HLMT v0.4.7. From the next HLMT release the same six parsers are in the built-in starter pack (**Parsers → Starter pack**), and the Realtime view reads pfSense firewall logs even without them.

| Parser | Category | Action |
|---|---|---|
| pfSense: firewall blocked | Firewall block | tag |
| pfSense: firewall allowed | firewall | hide |
| pfSense: web UI sign-in | login | tag |
| pfSense: failed web UI sign-in | auth | tag |
| pfSense: gateway alarm | Gateway alarm | tag |
| pfSense: gateway recovered | Gateway recovered | tag |

## Sending logs to HLMT

1. In HLMT, add pfSense as a device of type **Firewall**, using the IP its logs come from.
2. In pfSense, open **Status → System Logs → Settings** and tick **Send log messages to remote syslog server**.
3. Under **Remote Log Servers**, enter `<hlmt-ip>:514`.
4. Under **Remote Syslog Contents**, tick **Firewall Events**, **System Events**, **General Authentication Events** and **Gateway Monitor Events**, then save.

Either log message format (BSD or syslog) works.

## Notes

- pfSense logs what its default block rule stops. To see traffic your own rules block or allow, tick **Log packets that are handled by this rule** on them.
- The two firewall parsers feed the **Realtime view**, over IPv4 and IPv6.
- Allowed traffic is hidden by default because there's a lot of it.
- pfSense sends a rule's tracking ID, not its name, so it's saved as `rule_id`.

## Contributing

Improvements and parsers for other pfSense logs (OpenVPN, DHCP, DNS...) are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the pfSense version you tested with.
