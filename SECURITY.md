# Security policy

## Reporting a vulnerability

**Please don't report security problems in public issues, discussions or
pull requests.**

Email **[support@hlmt.io](mailto:support@hlmt.io)** with **Security** in
the subject line. Include:

- the HLMT version (*Settings → Updates*, or `hlmt -version`);
- how HLMT is installed (Proxmox LXC, Docker, Unraid);
- what you found and its impact;
- steps to reproduce, or a proof of concept.

Only test against installs you own. Don't access or change other people's
data, and don't run tests that could degrade someone else's service.

You can also use GitHub's **Report a vulnerability** button on this
repository's *Security* tab, which keeps the report private.

## What happens next

- We reply within **7 days** to confirm we've received it.
- We aim to release a fix within **90 days**, sooner for serious problems.
  If a fix needs longer, we'll tell you why and agree a new date.
- The fix is published in a release whose notes describe the problem, and
  we credit you there unless you'd rather we didn't.
- Please keep the details private until the fix is released or 90 days
  have passed, whichever comes first.

## Supported versions

Security fixes go into the latest release only. Update from
*Settings → Updates* (Proxmox) or by pulling the latest image (Docker,
Unraid). Releases are signed, and HLMT refuses an update whose signature
doesn't check out.

## Scope

**In scope:** the HLMT application, its web dashboard, the HLMT container
image, the hlmt.io install scripts and the release downloads.

**This repository** contains community parsers, guides and examples only.
Problems with the parser validator or workflows here can also be reported
the same way.

**Out of scope:** reports from automated scanners with no demonstrated
impact, missing best-practice headers on the marketing website without a
concrete exploit, social engineering, and denial of service through
flooding the syslog or trap ports (these are unauthenticated UDP by design;
keep them on a trusted network).

## Sharing safely in this repository

When you post logs, screenshots or configs anywhere in this repository,
remove passwords, SNMP community strings, API tokens, licence keys, setup
codes, public IP addresses, host names, domains, email addresses, MAC
addresses and serial numbers. Never share `secret.key`, `hlmt.db`,
database backups or settings exports.

If you accidentally post something sensitive, edit it out straight away,
change the exposed secret, and email support@hlmt.io so we can help remove
it from the issue history.
