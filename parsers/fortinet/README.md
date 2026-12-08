# Fortinet parsers

**Covers:** FortiGate firewalls (FortiOS key=value logs).

**Status:** starter parsers, written from the vendor's documented log formats and shipped with HLMT. Test them against your own logs. For tested devices, see [COMPATIBILITY.md](../../COMPATIBILITY.md).

## Files

- [`fortinet-starter.json`](./fortinet-starter.json): 7 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| FortiGate: traffic blocked | Firewall block | tag |
| FortiGate: traffic allowed | firewall | hide |
| FortiGate: security alert (IPS, AV, web filter) | Threat | tag |
| FortiGate: admin login | login | tag |
| FortiGate: failed admin login | auth | tag |
| FortiGate: VPN tunnel | VPN | tag |
| FortiGate: config change | Config change | tag |

## Sending logs to HLMT

In the FortiOS CLI:

```
config log syslogd setting
    set status enable
    set server "<hlmt-ip>"
    set port 514
    set format default
end
```

Then turn on traffic logging (**Log Allowed Traffic: All Sessions** or **Security Events**) on the policies you want to see.

## Notes

- Traffic logs only appear for policies with logging turned on.
- Allowed traffic is hidden by default because there's a lot of it.

## Contributing

Improvements and parsers for other Fortinet log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
