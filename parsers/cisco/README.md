# Cisco parsers

**Covers:** Cisco ASA firewalls and IOS / IOS-XE routers and switches.

**Status:** starter parsers, written from the vendor's documented log formats and shipped with HLMT. Test them against your own logs. For tested devices, see [COMPATIBILITY.md](../../COMPATIBILITY.md).

## Files

- [`cisco-starter.json`](./cisco-starter.json): 10 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| Cisco ASA: connection denied | Firewall block | tag |
| Cisco ASA: connection built/torn down | firewall | hide |
| Cisco ACL denied (IOS) | Firewall block | tag |
| Cisco: interface down | link_down | tag |
| Cisco: interface up | link_up | tag |
| Cisco: login | login | tag |
| Cisco: failed login | auth | tag |
| Cisco ASA: VPN session | VPN | tag |
| Cisco: config change | Config change | tag |
| Cisco: restarted | reboot | tag |

## Sending logs to HLMT

IOS: `logging host <hlmt-ip>` and `logging trap informational`; add `log` to ACL entries you want to see. ASA: `logging enable`, `logging host <interface> <hlmt-ip>` and `logging trap informational`. For SNMPv3 informs from IOS, HLMT's engine ID is shown under **Settings → Services** (`snmp-server engineID remote <hlmt-ip> <engine-id>`).

## Notes

- ASA *Built/Teardown* session logs are hidden by default, as there's one per connection.
- Message IDs covered are listed in each parser's description.

## Contributing

Improvements and parsers for other Cisco log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
