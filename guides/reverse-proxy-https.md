# Reverse proxy, HTTPS and network restrictions

HLMT serves plain HTTP on port 8080 by default, which is fine on a trusted
home network. For HTTPS (needed for passkeys), put it behind a reverse proxy
or let HLMT serve HTTPS itself.

Proxmox and Debian installs read these settings from
`/etc/hlmt/config.yaml`; Docker uses the environment variables shown.
Restart HLMT after changing them.

## Behind a reverse proxy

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

## HTTPS from HLMT itself

Point it at a PEM certificate and key, or let it make a self-signed one
(browsers ask you to accept it once):

```yaml
listen:
  http: ":8443"
  tls_cert: /etc/hlmt/cert.pem
  tls_key: /etc/hlmt/key.pem
  # or instead of the two lines above:
  # tls: self-signed
```

Docker: `HLMT_TLS=self-signed`, or `HLMT_TLS_CERT` and `HLMT_TLS_KEY`.

## Only allow certain networks

To refuse the dashboard to anyone outside your own networks:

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
