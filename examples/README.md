# Examples

Sanitised examples to copy and adapt. Replace placeholders such as
`<hlmt-ip>`, `<community>` and `<auth-password>` with your own values, and
never commit your real values back to this repository.

| File | What it is |
|---|---|
| [`parser-template.json`](parser-template.json) | A minimal parser file to start a new parser from |
| [`sample-logs/`](sample-logs/) | Sanitised example syslog lines for each vendor, as used in the starter parsers |
| [`docker/docker-compose.yml`](docker/docker-compose.yml) | Docker Compose file for HLMT |
| [`proxmox/rsyslog-90-hlmt.conf`](proxmox/rsyslog-90-hlmt.conf) | Forward a Proxmox node's (or any Debian host's) syslog to HLMT |
| [`proxmox/snmpd-hlmt.conf`](proxmox/snmpd-hlmt.conf) | net-snmp settings for polling and traps from a Proxmox node |
| [`unraid/HLMT-notify-agent.sh`](unraid/HLMT-notify-agent.sh) | Unraid notification agent that copies notifications to syslog |

All IP addresses, names, MAC addresses and serial numbers in these files
are made up. Public addresses use the documentation ranges `192.0.2.0/24`,
`198.51.100.0/24` and `203.0.113.0/24`.
