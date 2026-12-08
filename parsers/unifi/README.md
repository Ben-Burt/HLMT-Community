# UniFi parsers

**Covers:** Ubiquiti UniFi gateways (UDM, UCG, UXG), access points and switches, via UniFi Network.

**Status:** starter parsers shipped with HLMT. This platform has been tested by the HLMT developer (see [COMPATIBILITY.md](../../COMPATIBILITY.md)), but not every parser has been checked against every model and firmware version. Test them against your own logs.

## Files

- [`unifi-starter.json`](./unifi-starter.json): 10 parsers from HLMT's built-in starter pack (sample logs sanitised). In HLMT you can also add these from **Parsers → Starter pack**.

| Parser | Category | Action |
|---|---|---|
| UniFi: firewall blocked | Firewall block | tag |
| UniFi: firewall allowed | firewall | hide |
| UniFi: threat detected (IDS/IPS) | Threat | tag |
| UniFi: Wi-Fi client joined or left | Wi-Fi client | tag |
| DHCP lease handed out | DHCP | hide |
| UniFi: Wi-Fi client roamed | Client roam | tag |
| UniFi: client connected or disconnected | Client connection | tag |
| UniFi: device offline | Device offline | tag |
| UniFi: device online | Device online | tag |
| UniFi: other device event | UniFi device | tag |

## Sending logs to HLMT

In UniFi Network: *Settings → CyberSecure → Traffic Logging* (older versions: *Settings → System → Advanced → Remote Logging*). Turn on **Activity Logging (Syslog)** / **SIEM Server**, set the server to your HLMT address and port `514`, and tick the firewall rules or policies you want logged. UniFi devices don't send SNMP traps.

## Notes

- HLMT reads UniFi firewall logs (`SRC=`, `DST=`, `[RULE-D-...]`, `DESCR="..."`) by itself for the Realtime view, so the firewall parsers mainly add categories and fields.
- Client roam and client connect/disconnect events get their own informational categories, so a phone moving between access points isn't shown as a device going offline.
- *DHCP lease handed out* matches dnsmasq, so it also works on many other routers.

## Contributing

Improvements and parsers for other UniFi log types are welcome. See [parsers/README.md](../README.md) for the format, testing and sanitising, and include the model and firmware you tested with.
