# SNMP traps and informs

HLMT receives SNMP traps and informs on **UDP 162** by default, in v1, v2c
and v3. Change the port under *Settings → Services*.

- **v1 and v2c** traps are accepted with any community.
- **SNMPv3** traps are accepted when their user name, passwords and
  protocols match the SNMPv3 settings of a device on the **Devices** page.
  Set the device's trap destination to use the same SNMPv3 user HLMT polls
  it with; there's nothing extra to set up in HLMT. A v3 trap that matches
  no device is dropped, and HLMT logs a warning naming the sender (at most
  once an hour per sender).
- **Informs** (traps the device resends until they're acknowledged) are
  acknowledged straight away in v2c and v3, and saved once even if resent.

`linkDown`/`linkUp` traps are tagged *Link down*/*Link up* and
`coldStart`/`warmStart` as *Restart*.

## Engine ID

The device usually finds HLMT's SNMPv3 engine ID by itself. A few, such as
Cisco IOS, want it typed in:
`snmp-server engineID remote <hlmt-ip> <engine-id>`. HLMT's engine ID is
shown under *Settings → Services* next to the trap listener and stays the
same across restarts and updates.

## Proxmox / net-snmp

Add to `/etc/snmp/snmpd.conf`, then `systemctl restart snmpd`:

```
trap2sink <hlmt-ip> public
iquerySecName internalUser
rouser internalUser
linkUpDownNotifications yes
```

For SNMPv3 traps, use instead of the `trap2sink` line:

```
trapsess -v 3 -u hlmt -l authPriv -a SHA -A <auth-password> -x AES -X <privacy-password> <hlmt-ip>:162
```

Add `-Ci` after `-v 3` (or use `informsink <hlmt-ip> public` for v2c) to
send informs. See [examples/proxmox/snmpd-hlmt.conf](../examples/proxmox/snmpd-hlmt.conf).

## Devices that don't send traps

UniFi devices don't send SNMP traps; use [syslog](sending-syslog.md).
