# HLMT Community

**Home Lab Monitoring Tool**

Self-hosted network monitoring, syslog, SNMP and live firewall visibility.

[Website](https://www.hlmt.io) | [Installation](https://www.hlmt.io/#top) | [Report a Bug](../../issues/new) | [Community Discussions](../../discussions)

## About HLMT

HLMT was created to provide home lab users with network visibility without the complexity of deploying and maintaining multiple monitoring applications.

The free stacks are powerful, but you end up maintaining a monitoring system instead of your lab. HLMT does the few things a home lab needs, and does them out of the box.

### Key Features

- SNMP v1, v2c and v3 monitoring.
- SNMP traps and informs.
- Centralised syslog collection.
- Live firewall traffic visualisation.
- CPU, memory, disk, temperature and interface monitoring.
- Customisable syslog parsers.
- Device grouping and configurable polling intervals.
- Local data storage.
- Docker, Proxmox and Unraid deployments.
- AMD64 and ARM64 support.
- Multiple user accounts with Admin and Viewer roles.

HLMT is free for up to five monitored devices, with a Pro subscription designed for larger home labs.

## Community

This repository is the official community hub for HLMT.

The aim is to bring home lab enthusiasts together to improve device compatibility, expand log parsing capabilities and help shape the future of HLMT.

You can contribute by:

- Testing HLMT with your network devices.
- Sharing custom syslog parsers.
- Reporting bugs.
- Requesting new features.
- Documenting device compatibility.
- Sharing installation guides.
- Helping other community members.

You don't need to be a software developer to contribute.

## Device Compatibility

HLMT supports standard SNMP monitoring across a range of network devices, servers and storage platforms.

| Vendor / Platform | Status |
|---|---|
| UniFi Network | Developer tested |
| UniFi Firewall | Developer tested |
| Palo Alto Networks | Developer tested |
| Synology | Developer tested |
| Proxmox | Developer tested |
| Fortinet | Starter parsers available |
| Cisco | Starter parsers available |
| Unraid | Starter parsers available |
| Linux | Starter parsers available |
| MikroTik | Community testing requested |
| pfSense | Community testing requested |
| OPNsense | Community testing requested |
| TrueNAS | Community testing requested |
| TP-Link Omada | Community testing requested |
| Aruba | Community testing requested |
| Juniper | Community testing requested |
| Check Point | Community testing requested |
| QNAP | Community testing requested |

Parser availability does not necessarily indicate full device compatibility.

Have a device that isn't listed? We'd love to hear from you.

When submitting a compatibility report, please include:

- Manufacturer and model.
- Firmware or operating system version.
- HLMT version.
- SNMP version.
- Available monitoring metrics.
- Syslog and SNMP trap functionality.
- Any issues encountered.

## Community Parsers

HLMT supports custom regular expression-based syslog parsers that can classify events, extract fields and filter unwanted messages.

Parsers can be created, tested, imported and exported through the HLMT web interface.

This repository aims to build a library of community-contributed parsers across different vendors and platforms.

### Contributing a Parser

1. Create and test your parser within HLMT.
2. Export the parser as a JSON file.
3. Remove any sensitive information from example logs.
4. Submit a pull request or share it through Community Discussions.
5. Include the vendor, device model, firmware version and example log messages.

Community contributions will be reviewed before being added to the parser library.

## Installation

HLMT supports Docker, Proxmox LXC and Unraid.

### Docker

```bash
docker run -d --name hlmt --restart unless-stopped \
  -p 8080:8080 \
  -p 514:514/udp \
  -p 162:162/udp \
  -v hlmt-data:/data \
  ghcr.io/ben-burt/hlmt:latest
```

Open the dashboard at `http://<docker-host>:8080`.

### Proxmox

Run the following from the Proxmox host shell:

```bash
bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)"
```

### Unraid

Installation instructions and the Unraid template are available on the [HLMT website](https://www.hlmt.io).

## Security and Privacy

HLMT is designed to run locally, with monitoring data and logs stored on your own infrastructure.

Security vulnerabilities should be reported privately to **support@hlmt.io** with **Security** in the subject line.

Please do not disclose security vulnerabilities through public GitHub Issues or Discussions.

When contributing logs, configuration files or screenshots, remove:

- Passwords and API tokens.
- SNMP community strings.
- Internal hostnames.
- Sensitive IP addresses.
- Personally identifiable information.

## Development

HLMT is an independently developed application.

Development has been assisted by Claude Code, with the architecture, technical requirements and product direction shaped by professional networking and cybersecurity experience and real-world home lab requirements.

Community feedback plays an important role in improving the application.

## Licensing

The community resources and contributions published in this repository are available under the MIT licence.

The HLMT application itself is proprietary software and is distributed separately under its own software licence.

The MIT licence does not apply to the HLMT application, binaries or container images.

## Support

- General questions: [GitHub Discussions](../../discussions)
- Bugs and feature requests: [GitHub Issues](../../issues)
- Security disclosures: support@hlmt.io
- General enquiries: hello@hlmt.io

## Get Involved

Running HLMT in your home lab?

Share your experience, tell us what works, report what doesn't and help shape future releases.

---

**HLMT — Enterprise network visibility. Home lab simplicity.**

[www.hlmt.io](https://www.hlmt.io)
