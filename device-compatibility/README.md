# Device compatibility reports

Detailed reports behind the summary in [COMPATIBILITY.md](../COMPATIBILITY.md).

| Folder | Who tested | How it gets there |
|---|---|---|
| [`verified/`](verified/) | The HLMT developer | Added by the maintainer only |
| [`community/`](community/) | Community members | From [compatibility issues](https://github.com/Ben-Burt/HLMT-Community/issues/new?template=3-device_compatibility.yml) or pull requests, after review |

**Community reports are not verified.** They record what one person saw on
one setup. They're reviewed for completeness and sanitising, not re-tested.

## File naming

`<vendor>-<model>.md`, lowercase with hyphens, e.g.
`community/mikrotik-hex-s.md`. Several reports for the same model go in the
same file, newest first.

## Adding a report

Copy [TEMPLATE.md](TEMPLATE.md) into `community/`, fill it in, and open a
pull request. Or open an issue with the compatibility form and a maintainer
will add it.

Don't include serial numbers, community strings, passwords, public IP
addresses, host names or anything else that identifies your network.
