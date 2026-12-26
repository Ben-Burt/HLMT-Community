# HLMT parser library

Community and starter syslog parsers for [HLMT](https://www.hlmt.io), in the
same JSON format HLMT exports and imports.

> **Test before you rely on them.** Parsers here are either HLMT's starter
> pack (written from each vendor's documented log formats) or community
> contributions. Log formats change between firmware versions, so always
> check a parser against your own logs with **Try it** or **Test against
> recent events** before relying on it. A parser being here doesn't mean
> the device has been tested with HLMT: see
> [COMPATIBILITY.md](../COMPATIBILITY.md).

## What's here

| Folder | Contents | Parsers |
|---|---|---|
| [`unifi/`](unifi/) | UniFi gateway firewall, IDS/IPS, Wi-Fi clients, DHCP, UniFi Network CEF events | 10 |
| [`palo-alto-networks/`](palo-alto-networks/) | PAN-OS traffic, threat, URL filtering, auth, GlobalProtect, config | 8 |
| [`fortinet/`](fortinet/) | FortiGate traffic, UTM, admin logins, VPN, config changes | 7 |
| [`cisco/`](cisco/) | Cisco ASA and IOS: denies, sessions, ACLs, interfaces, logins, VPN, config, restarts | 10 |
| [`synology/`](synology/) | DSM sign-ins, Auto Block, file access, Hyper Backup, storage | 7 |
| [`proxmox/`](proxmox/) | Proxmox VE tasks, guests, vzdump backups, corosync quorum | 4 |
| [`unraid/`](unraid/) | Web UI sign-ins, array, disk errors, parity, Unraid notifications | 9 |
| [`linux/`](linux/) | SSH logins and failures, time sync and cron noise | 4 |
| [`pfsense/`](pfsense/) | pfSense firewall logs, web UI sign-ins, gateway alarms (joins the starter pack in the next HLMT release; until then, import the file) | 6 |
| [`other/`](other/) | Community parsers for anything else (MikroTik, OPNsense, TrueNAS...) | 0 so far |

The `*-starter.json` files are exports of HLMT's built-in **starter pack**
(59 parsers as of v0.4.7), with sample logs sanitised. If you're on HLMT, the
quickest way to add them is **Parsers → Starter pack** inside HLMT; the
files here are for reference, review and building on.

## How parsers work in HLMT

A parser is a regular expression matched against each incoming syslog
message or SNMP trap, plus what to do with a match:

1. HLMT splits a syslog line into its **app** (the tag, e.g. `sshd` from
   `sshd[4242]:`) and **message** (everything after `: `).
2. Parsers run **top to bottom**, before HLMT's built-in rules. The
   **first match wins**.
3. A parser matches when its optional `app` pattern matches the app *and*
   its `pattern` matches the message (and, if `source` is set, the event
   came from that source).
4. On a match HLMT sets the event's **category** (shown as its type),
   optionally its **severity**, and saves every **named group** such as
   `(?P<user>\S+)` as a searchable field on the event.
5. The **action** decides what happens next: `tag` keeps the event
   visible, `hide` keeps it but hides it from the dashboard and default
   Events view, and `drop` doesn't store it at all.

Parsers that capture `src` and `dst` (plus optionally `sport`, `dport`,
`proto`, `action`, `rule`, `rule_id`) also feed the **Realtime** firewall
view. Vendor names such as `srcip`, `dstip` and `dstport` work too.

Patterns use [RE2 syntax](https://github.com/google/re2/wiki/Syntax) (Go's
`regexp` package). RE2 has **no lookahead, lookbehind or backreferences**,
so `(?=...)`, `(?<=...)` and `\1` won't work. In exchange, matching always
runs in linear time, so a pattern can't hang HLMT.

## File format

This is the format HLMT writes when you click **Export** and reads on
**Import**. Every file in this library must use it.

```json
{
  "format": "hlmt-parsers",
  "version": 1,
  "exported": "2026-12-08T00:00:00Z",
  "parsers": [
    {
      "name": "SSH: failed login",
      "description": "Wrong passwords and unknown users over SSH.",
      "app": "^sshd",
      "pattern": "^Failed (?P<method>\\S+) for (?:invalid user )?(?P<user>\\S+) from (?P<src>\\S+) port (?P<port>\\d+)",
      "category": "auth",
      "sample": "<4>Nov 24 10:00:00 pve sshd[4243]: Failed password for invalid user admin from 203.0.113.9 port 40022 ssh2"
    }
  ]
}
```

### Top-level fields

| Field | Required | Notes |
|---|---|---|
| `format` | Yes | Always `"hlmt-parsers"`. |
| `version` | Yes | Always `1`. A newer HLMT may write a higher number; older HLMT versions refuse those. |
| `exported` | No | RFC 3339 time in UTC. Informational. |
| `parsers` | Yes | A list of one or more parsers. |

### Parser fields

| Field | Required | Default | Rules |
|---|---|---|---|
| `name` | Yes | | Up to 80 characters. Start with the vendor: `"OPNsense: firewall blocked"`. Must be unique within the file. |
| `description` | No | | What it matches, and anything the user must turn on first (e.g. "Turn on logging for the rule"). |
| `source` | No | both | `"syslog"` or `"trap"` to match only one source. |
| `app` | No | any app | RE2 pattern matched against the syslog app/tag, e.g. `"^sshd"`. Up to 2,000 characters. |
| `pattern` | Yes | | RE2 pattern matched against the message. Up to 2,000 characters. Named groups become fields. |
| `ignore_case` | No | `true` | Set `false` for case-sensitive matching. Applies to `app` and `pattern`. |
| `category` | Yes, unless `action` is `drop` | | Up to 40 characters. Built-in categories are `link_down`, `link_up`, `firewall`, `auth` (Failed login), `login`, `reboot` (Restart) and `file_access`; any other text, such as `Firewall block` or `VPN`, makes a custom category. |
| `severity` | No | keep the event's own | `0` (emergency) to `7` (debug). |
| `action` | No | `"tag"` | `"tag"`, `"hide"` or `"drop"`. |
| `enabled` | No | `true` | `false` imports the parser switched off. |
| `sample` | Strongly recommended | | Sanitised example lines, one per line (`\n` in JSON), up to 20,000 characters. They're loaded into the parser's tester. |
| `security` | No | | Also files matches under **Security** (HLMT Pro, v0.4.6 and later; older versions ignore it). Maps named groups to security event fields, e.g. `{"honeypot": "Palo Alto Networks", "category": "alert", "fields": {"src_ip": "src", "signature": "threat"}}`. |

HLMT also accepts a bare JSON list of parsers when you **paste** into the
import box, but files in this library must use the full format above.
HLMT ignores fields it doesn't know; the validator here rejects them so
typos (`"catagory"`) are caught.

A [JSON Schema](../schema/hlmt-parsers.schema.json) is provided for editor
autocomplete. Add `"$schema"` only in your editor settings, not in the file,
as the validator rejects unknown fields.

## Import parsers into HLMT

You need an **Admin** account.

1. Download a `.json` file from this repository (open it and click **Download
   raw file**), or copy its contents.
2. In HLMT, go to **Parsers → Import**.
3. Choose the file, or paste the JSON, and import.
4. HLMT reports how many were added, skipped and rejected. Parsers you
   already have (same name and pattern) are skipped, so importing twice is
   harmless. New parsers go to the **end** of the list.
5. Check the order on the Parsers page: the first match wins, so move more
   specific parsers above general ones with the arrows.
6. New parsers apply to events as they arrive. To re-sort events you
   already have, use **Re-sort stored events** (applies to the last 30 days).

Import files can be up to 2 MB.

## Export parsers from HLMT

- **Export all** on the Parsers page downloads every parser as
  `hlmt-parsers.json`.
- **Export** next to a single parser downloads just that one.

Exports never include install-specific details such as IDs, list order or
match counts.

## Create a parser

1. Make sure the device's logs are reaching HLMT (see
   [guides/sending-syslog.md](../guides/sending-syslog.md)).
2. On the **Events** page, hover over an example event and click **+**. The
   parser form opens with that line as the sample and a suggested pattern.
   (Or go to **Parsers → Add parser** and paste sample lines yourself.)
3. Fill in a **name**, **category** and **action**.
4. Write the **pattern**. Use named groups for anything worth searching or
   showing:
   `(?P<user>\S+)`, `(?P<src>[0-9a-fA-F.:]+)`, `(?P<dport>\d+)`.
5. Optionally restrict by **app** (e.g. `^kernel$`) or **source**. This
   makes parsers faster and less likely to catch the wrong lines.
6. Save, then use the arrows to put it in the right place in the list.

Tips:

- Anchor with `^` when the message always starts the same way.
- Prefer `[^,]*` or `\S+` over `.*` between fields; `.*?` is fine but
  be specific where you can.
- Make optional parts optional with `(?:...)?` so one parser handles
  small format differences across firmware versions.
- Keep one parser per kind of event (blocked vs allowed, login vs failed
  login) so categories stay meaningful.

## Test a parser

- **Try it** on the parser form shows, as you type, which sample lines
  match, which category and severity they'd get, and which fields come out.
  It also tells you if another parser above it would catch the line first,
  or if a built-in rule would tag it.
- **Test against recent events** runs the parser over the last 7 days of
  stored events.
- After importing, watch the **match count** on the Parsers page and check
  the Events page filtered to your category.

The CI check in this repository also validates every file (see below), but
it can only check the format and the samples you include. Testing in HLMT
with real logs is still needed.

## Contribute a parser

1. Create and test the parser in HLMT as above.
2. Export it (**Export** on that parser, or **Export all** and remove the
   others).
3. **Sanitise the `sample` lines** (see below) and re-test with the
   sanitised lines.
4. Save it in the right vendor folder, named after what it covers, e.g.
   `parsers/other/opnsense-filterlog.json` or
   `parsers/fortinet/fortigate-sd-wan.json`. Use lowercase and hyphens.
   For a vendor without a folder, use `parsers/other/`.
5. Open a pull request using the template. Include the model and firmware
   you tested with.
6. Optional: run the validator yourself (needs Go 1.24+):

   ```sh
   go run ./tools/validate-parsers parsers
   ```

Improvements to the starter files are welcome too. Edit the parser in place,
keep its `name` unless the change is significant, and say in the pull
request what was wrong.

See [CONTRIBUTING.md](../CONTRIBUTING.md) for the licence terms of
contributions.

### Sanitising sample logs

Replace, before you export or paste anything:

| Replace | With |
|---|---|
| Public IP addresses | `203.0.113.x`, `198.51.100.x` or `192.0.2.x` (reserved for documentation) |
| Your private IP addresses | Generic ones such as `192.168.1.x` |
| Host and device names | `example-host`, `UDM-SE`, `NAS`, `pve` |
| User names | `jsmith`, `admin` |
| Domains and email addresses | `example.com`, `user@example.com` |
| MAC addresses | Locally administered ones such as `02:00:5e:00:00:01` |
| Serial numbers, device IDs | Zeros or `XXXX` keeping the same length |
| SSIDs, rule names, VPN groups | Generic names |

Remove passwords, SNMP community strings, tokens, keys, licence keys and
anything else secret entirely. Keep the *shape* of each line identical so
the parser still matches.

### Automated checks

Every pull request touching `parsers/` runs
[`validate-parsers`](../tools/validate-parsers), which:

- checks each file is the `hlmt-parsers` version 1 format with no unknown
  fields;
- applies the same limits HLMT does (name, category, pattern and sample
  lengths; valid `source`, `action` and `severity`);
- compiles every `pattern` and `app` with Go's RE2 engine, as HLMT does;
- warns when no sample line matches the parser;
- warns when a sample looks unsanitised (email addresses, public IPs
  outside the documentation ranges, real-looking MAC addresses, things that
  look like passwords or keys);
- rejects anything under `parsers/` that isn't `.json` or `.md`.

Contributions are only ever **read** as data. The check never runs code
from a pull request.

Maintainers review every parser by hand before merging.
