# Palo Alto Networks parsers

**Covers:** PAN-OS firewalls using the default syslog CSV format.

**Status:** starter parsers shipped with HLMT. This platform has been tested by the HLMT developer (see [COMPATIBILITY.md](../../COMPATIBILITY.md)), but not every parser has been checked against every model and firmware version. Test them against your own logs.

## Files

- [`palo-alto-networks-starter.json`](./palo-alto-networks-starter.json): 8 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Palo Alto: traffic blocked | Firewall block | tag |
| Palo Alto: traffic allowed | firewall | hide |
| Palo Alto: URL filtering | Web filter | hide |
| Palo Alto: threat detected | Threat | tag |
| Palo Alto: failed admin login | auth | tag |
| Palo Alto: admin login | login | tag |
| Palo Alto: GlobalProtect VPN | VPN | tag |
| Palo Alto: config change | Config change | tag |

## Sending logs to HLMT

In PAN-OS: create a **Syslog Server Profile** (*Device → Server Profiles → Syslog*) pointing at HLMT on UDP `514` with the **BSD** format, then add it to the **Log Forwarding** profile on your security rules and to *Device → Log Settings* for System and Config logs. Commit.

## Notes

- These parsers expect the **default** CSV log format. Custom log formats need custom patterns.
- Field positions in PAN-OS CSV logs can change between major versions; test with your version's logs.

## Contributing

Improvements and parsers for other Palo Alto Networks log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
