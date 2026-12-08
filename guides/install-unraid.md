# Install on Unraid

HLMT runs on Unraid as a Docker container, using a template hosted on
hlmt.io. It isn't in Community Applications, so add the template once by
hand.

## Install

1. Open the Unraid terminal and add the template:

   ```sh
   curl -fsSL -o /boot/config/plugins/dockerMan/templates-user/my-HLMT.xml \
     https://hlmt.io/unraid/hlmt.xml
   ```

   (Or download `https://hlmt.io/unraid/hlmt.xml` and copy it over the
   `flash` share into `config/plugins/dockerMan/templates-user/my-HLMT.xml`.)

2. **Docker → Add Container**, pick **HLMT** under *Template*, check the
   paths and ports, and click **Apply**.
3. Open the **WebUI** from the container's menu. The setup code it asks
   for is in the container's log (the **Logs** icon).

The template maps:

| Container | Unraid |
|---|---|
| Web UI 8080/tcp | 8080 |
| Syslog 514/udp | 514 |
| SNMP traps 162/udp | 162 |
| `/data` | `/mnt/user/appdata/hlmt` |
| `PUID` / `PGID` | 99 / 100 (`nobody:users`) |

Bridge networking (the default) keeps each device's own IP. Host networking
works too; HLMT then uses 8080, 514 and 162 on the server directly. Only
`/data` is needed.

## Unraid's own logs

To monitor the Unraid server itself, see the
[Unraid parsers](../parsers/unraid/README.md): point *Settings → Syslog
Server* at HLMT and add the Unraid starter parsers.

## Backups

`/mnt/user/appdata/hlmt` holds both `hlmt.db` **and** `secret.key`. Back up
the whole folder (the Appdata Backup plugin does, with the container
stopped). A database without its own `secret.key` won't start. See
[Backups and the secret key](backups.md).

## Forgot the password?

```sh
docker exec hlmt hlmt -reset-password admin
```

## Updating

Use Unraid's **Check for Updates** on the Docker tab, then **Apply
Update**.
