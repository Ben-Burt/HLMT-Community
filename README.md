# HLMT Community

**Home Lab Monitoring Tool**

Self-hosted network monitoring, syslog, SNMP and live firewall visibility.

[Website](https://www.hlmt.io) | [Install](https://www.hlmt.io/#install) | [Report a Bug](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=1-bug_report.yml) | [Request a Feature](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=2-feature_request.yml) | [Community Discussions](https://github.com/Ben-Burt/HLMT-Community/discussions)

> This is the community hub for HLMT: parsers, device compatibility,
> guides, bug reports, feature requests and release notes. The HLMT
> application itself is proprietary and its source code isn't published
> here. Download and install it from [www.hlmt.io](https://www.hlmt.io).

## About HLMT

HLMT was created to provide home lab users with network visibility without the complexity of deploying and maintaining multiple monitoring applications.

The free stacks are powerful, but you end up maintaining a monitoring system instead of your lab. HLMT does the few things a home lab needs, and does them out of the box.

### Key Features

- SNMP v1, v2c and v3 monitoring.
- SNMP traps and informs.
- Centralised syslog collection.
- Live firewall traffic visualisation.
- CPU, memory, disk, temperature and interface monitoring.
- Customisable syslog parsers, with a live tester and import/export.
- Device grouping and configurable polling intervals.
- Local data storage.
- Docker, Proxmox and Unraid deployments.
- AMD64 and ARM64 support.
- Multiple user accounts with Admin and Viewer roles, two-factor sign-in and passkeys.

HLMT is free for up to five monitored devices with seven days of history. HLMT Pro, designed for larger home labs, is coming soon. See [www.hlmt.io](https://www.hlmt.io) for current plans.

## What's in this repository

| Folder / file | What it's for |
|---|---|
| [`parsers/`](parsers/README.md) | Syslog parsers in HLMT's import format, by vendor, and how to import, export, create, test and contribute them |
| [`COMPATIBILITY.md`](COMPATIBILITY.md) | Which devices work, clearly split into **verified** and **community-reported** |
| [`device-compatibility/`](device-compatibility/README.md) | Detailed compatibility reports |
| [`guides/`](guides/README.md) | Installation and configuration guides |
| [`examples/`](examples/README.md) | Sanitised sample logs, a parser template, Docker Compose and device configs |
| [`CHANGELOG.md`](CHANGELOG.md) | Public release notes |
| [`tools/validate-parsers/`](tools/validate-parsers/) | The checker that validates submitted parser files |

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

You don't need to be a software developer to contribute. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Device Compatibility

HLMT supports standard SNMP monitoring across a range of network devices, servers and storage platforms.

| Vendor / Platform | Status |
|---|---|
| UniFi Network | ✅ Verified (developer tested) |
| UniFi Firewall | ✅ Verified (developer tested) |
| Palo Alto Networks | ✅ Verified (developer tested) |
| Synology | ✅ Verified (developer tested) |
| Proxmox | ✅ Verified (developer tested) |
| Fortinet | 🟨 Starter parsers available |
| Cisco | 🟨 Starter parsers available |
| Unraid | 🟨 Starter parsers available |
| Linux | 🟨 Starter parsers available |
| pfSense | 🟨 Parsers available, community testing requested |
| MikroTik, OPNsense, TrueNAS, TP-Link Omada, Aruba, Juniper, Check Point, QNAP | ⬜ Community testing requested |

Parser availability does not necessarily indicate full device compatibility. Community-reported results are listed separately and are never shown as verified. Full details: [COMPATIBILITY.md](COMPATIBILITY.md).

Have a device that isn't listed? We'd love to hear from you: open a [device compatibility report](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=3-device_compatibility.yml). It asks for:

- Manufacturer and model.
- Firmware or operating system version.
- HLMT version.
- SNMP version.
- Available monitoring metrics.
- Syslog and SNMP trap functionality.
- Any issues encountered.

## Community Parsers

HLMT supports custom regular expression-based syslog parsers that can classify events, extract fields and filter unwanted messages.

Parsers can be created, tested, imported and exported through the HLMT web interface. This repository has HLMT's 59 starter parsers in the same format, ready to review and build on, and is growing a library of community-contributed parsers across different vendors and platforms.

### Contributing a Parser

1. Create and test your parser within HLMT.
2. Export the parser as a JSON file.
3. Remove any sensitive information from example logs.
4. Submit a pull request, or share it through Community Discussions.
5. Include the vendor, device model, firmware version and example log messages.

Every parser file is checked automatically against HLMT's parser format, and community contributions are reviewed before being added to the parser library. Full guide: [parsers/README.md](parsers/README.md).

## Installation

HLMT supports Docker, Proxmox LXC and Unraid. Full guides: [guides/](guides/README.md).

### Docker

```bash
docker run -d --name hlmt --restart unless-stopped \
  -p 8080:8080 \
  -p 514:514/udp \
  -p 162:162/udp \
  -v hlmt-data:/data \
  ghcr.io/ben-burt/hlmt:latest
```

Open the dashboard at `http://<docker-host>:8080`. The one-time setup code for the first admin account is in `docker logs hlmt`.

### Proxmox

Run the following from the Proxmox host shell:

```bash
bash -c "$(curl -fsSL https://hlmt.io/install/proxmox.sh)"
```

### Unraid

From the Unraid terminal, add the template, then use **Docker → Add Container** and pick **HLMT**:

```bash
curl -fsSL -o /boot/config/plugins/dockerMan/templates-user/my-HLMT.xml \
  https://hlmt.io/unraid/hlmt.xml
```

See [guides/install-unraid.md](guides/install-unraid.md).

## Security and Privacy

HLMT is designed to run locally, with monitoring data and logs stored on your own infrastructure.

Security vulnerabilities should be reported privately to **support@hlmt.io** with **Security** in the subject line. See [SECURITY.md](SECURITY.md).

Please do not disclose security vulnerabilities through public GitHub Issues or Discussions.

When contributing logs, configuration files or screenshots, remove:

- Passwords and API tokens.
- SNMP community strings.
- Licence keys.
- Internal hostnames.
- Sensitive IP addresses.
- Personally identifiable information.

## Development

HLMT is an independently developed application.

Development has been assisted by Claude Code, with the architecture, technical requirements and product direction shaped by professional networking and cybersecurity experience and real-world home lab requirements.

Community feedback plays an important role in improving the application.

## Licensing

The community resources and contributions published in this repository are available under the [MIT licence](LICENSE).

The HLMT application itself is proprietary software and is distributed separately under its own [software licence](https://www.hlmt.io/licence.html).

The MIT licence does not apply to the HLMT application, binaries or container images. See [NOTICE.md](NOTICE.md).

## Support

- General questions: [GitHub Discussions](https://github.com/Ben-Burt/HLMT-Community/discussions)
- Bugs and feature requests: [GitHub Issues](https://github.com/Ben-Burt/HLMT-Community/issues)
- Installation help: [guides](guides/README.md) and [support requests](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=5-support.yml)
- Security disclosures: support@hlmt.io
- General enquiries: hello@hlmt.io

## Get Involved

Running HLMT in your home lab?

Share your experience, tell us what works, report what doesn't and help shape future releases.

---

**HLMT — Enterprise network visibility. Home lab simplicity.**

[www.hlmt.io](https://www.hlmt.io)
