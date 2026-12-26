# HTTPS, reverse proxies and network restrictions

HLMT serves plain HTTP on port 8080 by default, which is fine on a trusted
home network. HTTPS (needed for passkeys) is one click in the app: you
don't need a reverse proxy for it.

## HTTPS in one click

Open **Settings → HTTPS** and turn it on. It applies straight away, with
no restart and no config file.

- **Port.** HTTPS answers on port 8443 by default, and the dashboard port
  (8080) redirects there. You can pick another port, such as 443, or the
  dashboard's own port. With Docker, publish it (`-p 8443:8443`; the
  compose file and Unraid template already do).
- **Plain HTTP.** Choose **Redirect to HTTPS** (the default), **Also serve
  HTTP**, or **Off**.
- **Host name** (optional), such as `hlmt.home.lan`. Add it to your DNS
  first, and use a name with a dot: passkeys only work over HTTPS with a
  host name like this, never on a bare IP address.
- **Certificate.** HLMT makes a self-signed certificate, which browsers ask
  you to accept once. To avoid that, upload your own (for example Let's
  Encrypt's `fullchain.pem` and `privkey.pem`, or one from your own CA)
  under **Upload a certificate**.

Locked yourself out? `hlmt -disable-https` turns it off again.

## Behind a reverse proxy

Only needed if you already run a proxy (Caddy, Nginx, Traefik, a tunnel)
and want HLMT behind it. Proxmox and Debian installs read these settings
from `/etc/hlmt/config.yaml`; Docker uses the environment variables shown.
Restart HLMT after changing them.

Tell HLMT the proxy's address so it trusts the proxy's
`X-Forwarded-For` and `X-Forwarded-Proto` headers. Without this, every
visitor looks like the proxy (so one person guessing passwords would lock
everyone out) and the sign-in cookie isn't marked Secure.

```yaml
http:
  trusted_proxies: ["192.168.1.20"]   # the proxy's IP, or a range like 10.0.0.0/8
  secure_cookies: auto                # auto (Secure over HTTPS), always or never
```

Docker: `HLMT_TRUSTED_PROXIES=192.168.1.20` (commas between several) and
optionally `HLMT_SECURE_COOKIES`.

**Caddy** (sends the forwarded headers itself):

```
hlmt.example.lan {
    reverse_proxy 192.168.1.50:8080
}
```

**Nginx:**

```nginx
server {
    listen 443 ssl;
    server_name hlmt.example.lan;
    # ssl_certificate / ssl_certificate_key ...
    location / {
        proxy_pass http://192.168.1.50:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;        # the Realtime view is a live stream
        proxy_read_timeout 1h;
    }
}
```

Keep the `Host` header as the browser sent it: HLMT refuses form posts
whose origin doesn't match the host.

## Only allow certain networks

To refuse the dashboard to anyone outside your own networks, add this to
`/etc/hlmt/config.yaml` (and restart HLMT):

```yaml
http:
  allow: ["192.168.1.0/24", "10.8.0.0/24"]
```

Docker: `HLMT_HTTP_ALLOW=192.168.1.0/24,10.8.0.0/24`. Behind a proxy, list
the visitors' networks, not just the proxy. Empty (the default) allows
everyone. This is a second layer: a firewall rule is still the better wall.

## Don't expose HLMT to the internet

HLMT is designed for your own network. If you need remote access, use a VPN
or an authenticating tunnel rather than forwarding port 8080, and never
forward the syslog (514) or trap (162) ports.
