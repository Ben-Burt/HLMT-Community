# Palo Alto Networks parsers

**Covers:** PAN-OS firewalls using the default syslog CSV format.

**Status:** starter parsers shipped with HLMT. This platform has been tested by the HLMT developer (see [COMPATIBILITY.md](../../COMPATIBILITY.md)), but not every parser has been checked against every model and firmware version. Test them against your own logs.

## Files

- [`palo-alto-networks-starter.json`](./palo-alto-networks-starter.json): 8 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Palo Alto Networks: traffic blocked | Firewall block | tag |
| Palo Alto Networks: traffic allowed | firewall | hide |
| Palo Alto Networks: URL filtering | Web filter | hide |
| Palo Alto Networks: threat detected | Threat | tag |
| Palo Alto Networks: failed admin login | auth | tag |
| Palo Alto Networks: admin login | login | tag |
| Palo Alto Networks: GlobalProtect VPN | VPN | tag |
| Palo Alto Networks: config change | Config change | tag |

The file matches the starter pack in HLMT v0.4.7. In HLMT v0.4.6 and later with HLMT Pro, the threat parser also files threats under **Security**, with the attacker's address and the firewall's own severity.

## If you already have the older parsers

Earlier copies of this file named the parsers `Palo Alto: ...`, and their threat parser didn't file anything under Security.

- **You added them from the starter pack, or had them when you updated to v0.4.6 or later:** there's nothing to do. HLMT renamed them for you, and updated the threat parser unless you had edited it.
- **Your Parsers page still lists `Palo Alto: ...` parsers:** remove those, then import this file. HLMT only skips parsers with the same name and pattern, so importing without removing the old ones leaves you with both, and the old ones, being higher in the list, still win.

## Sending logs to HLMT

In PAN-OS: create a **Syslog Server Profile** (*Device → Server Profiles → Syslog*) pointing at HLMT on UDP `514` with the **BSD** format, then add it to the **Log Forwarding** profile on your security rules and to *Device → Log Settings* for System and Config logs. Commit.

## Notes

- These parsers expect the **default** CSV log format. Custom log formats need custom patterns.
- Field positions in PAN-OS CSV logs can change between major versions; test with your version's logs.

## Contributing

Improvements and parsers for other Palo Alto Networks log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
