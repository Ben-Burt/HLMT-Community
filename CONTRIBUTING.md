# Contributing to HLMT Community

Thanks for helping make HLMT better. You don't need to be a developer to
contribute: compatibility reports, sample logs and guide fixes are just as
valuable as parsers.

> **This repository doesn't contain the HLMT application's source code.**
> HLMT is proprietary software. This repository holds community resources
> only: parsers, compatibility reports, guides, examples and public release
> notes. Bugs and feature requests for the application itself are welcome
> as [issues](https://github.com/Ben-Burt/HLMT-Community/issues/new/choose).

## Ways to contribute

| You want to... | Do this |
|---|---|
| Report a bug in HLMT | [Bug report](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=1-bug_report.yml) |
| Suggest a feature | [Feature request](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=2-feature_request.yml) |
| Say how HLMT works with your device | [Device compatibility report](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=3-device_compatibility.yml) |
| Ask for a parser | [New parser request](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=4-parser_request.yml) |
| Get help installing or configuring | [Support request](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=5-support.yml) or [Discussions](https://github.com/Ben-Burt/HLMT-Community/discussions) |
| Share a parser | Pull request to [`parsers/`](parsers/README.md) |
| Improve or add a guide | Pull request to [`guides/`](guides/) |
| Report a security problem | **Privately**, see [SECURITY.md](SECURITY.md) |

## Pull requests

1. Fork the repository and create a branch.
2. Make your change. Keep each pull request to one parser set, one device
   report or one guide.
3. Fill in the pull request template, including the model, firmware and
   HLMT version you tested with.
4. The **Validate parsers** check runs automatically on parser files. Fix
   any errors it reports; read any warnings (usually unsanitised samples).
5. A maintainer reviews every contribution by hand. They may ask for
   changes, edit for consistency, or decline contributions that don't fit.

### Parsers

Read [parsers/README.md](parsers/README.md) first. In short:

- Use the exported HLMT format (`"format": "hlmt-parsers"`, `"version": 1`).
- Test in HLMT with **Try it** and **Test against recent events**.
- Include sanitised `sample` lines that match.
- Put files in the vendor's folder, or `parsers/other/`.
- Name parsers `"<Vendor>: <what it matches>"`.

### Compatibility reports

Use the issue form, or copy
[device-compatibility/TEMPLATE.md](device-compatibility/TEMPLATE.md) into
`device-compatibility/community/`. Community reports are always listed as
**community-reported**; only the HLMT developer marks a platform as
verified.

### Guides

Write for someone setting HLMT up for the first time. Use plain language,
give menu paths and commands, and say which firmware or software version
you used. Don't document unreleased HLMT features.

## What not to submit

- **Anything sensitive:** passwords, SNMP community strings, API tokens,
  licence keys, setup codes, `secret.key`, `hlmt.db`, settings exports,
  public IP addresses, host names, domains, email addresses, MAC addresses
  or serial numbers. See [sanitising](parsers/README.md#sanitising-sample-logs).
- **Executable content:** scripts, binaries or archives in `parsers/`.
  Parser files are data only.
- **HLMT application code**, decompiled or reverse-engineered material, or
  anything taken from the HLMT application other than what you export
  through its own Export buttons.
- **Material you don't have the right to share**, such as vendor
  documentation copied verbatim, or other people's logs.

## Licence of contributions

This repository's community resources are licensed under the
[MIT licence](LICENSE). By submitting a contribution (a pull request, or
content in an issue such as a parser or sample logs intended for
inclusion) you confirm that:

- it's your own work, or you have the right to submit it; and
- you license it under the MIT licence, so anyone, including the HLMT
  developer, may use, modify and redistribute it. For example, a community
  parser may be added to HLMT's built-in starter pack.

Contributors are credited in the commit history and, where a parser is
added to the starter pack, in HLMT's release notes where practical.

The MIT licence here does **not** apply to the HLMT application. See
[NOTICE.md](NOTICE.md).

## Code of Conduct

Everyone taking part must follow the [Code of Conduct](CODE_OF_CONDUCT.md).
