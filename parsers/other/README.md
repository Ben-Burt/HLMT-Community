# Other vendors

Community parsers for vendors and products without their own folder, such as
MikroTik, OPNsense, pfSense, TrueNAS, TP-Link Omada, Aruba, Juniper,
Check Point, QNAP, Home Assistant, Pi-hole or anything else that sends syslog
or SNMP traps.

No parsers here yet. Be the first: see [parsers/README.md](../README.md) for
how to create, test, sanitise and submit one. Start from
[`examples/parser-template.json`](../../examples/parser-template.json).

## Naming

Name files `<vendor>-<what-it-covers>.json`, lowercase with hyphens, e.g.
`mikrotik-firewall.json`, `opnsense-filterlog.json`, `pihole-dns.json`.

Once a vendor has three or more parser files here, maintainers may move them
into a folder of their own.

## Status

Parsers here are **community-contributed** and are reviewed for format,
safety and sanitising before merge. They aren't tested by the HLMT
developer unless the vendor appears as *Verified* in
[COMPATIBILITY.md](../../COMPATIBILITY.md).
