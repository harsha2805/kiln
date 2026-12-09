**In short:** use `.test` for local sites, because it's reserved and will never be a real domain. The hosts file
can map one name at a time to `127.0.0.1`, but it has no wildcards; a local DNS server plus a Windows Name
Resolution Policy rule makes every `*.test` name work. For HTTPS, make a local certificate authority (with
**mkcert**, for example), have Windows trust it, and give nginx or Apache a certificate per site. kiln does all of
this with two switches.

> **Disclosure:** I make kiln, which the last section uses. Everything before it works without kiln.

## Why `.test`, and not `.dev` or `.local`?

- **`.test`** is reserved for testing by [RFC 2606](https://www.rfc-editor.org/rfc/rfc2606) and
  [RFC 6761](https://www.rfc-editor.org/rfc/rfc6761). No one can register it, so `shop.test` will never collide
  with a real site.
- **`.dev`** is a real top-level domain owned by Google, and it's on the HSTS preload list: browsers force HTTPS
  for every `.dev` name. That's why old `.dev` setups broke in 2017.
- **`.local`** is used by multicast DNS (Bonjour, Avahi), and lookups can be slow or go to the wrong place.
- **`.localhost`** is reserved too, and modern browsers send `*.localhost` to your own computer without any setup.
  But Windows itself doesn't resolve it, so PHP, Composer, Postman and most command-line tools can't reach
  `shop.localhost`.

## Step 1: make `shop.test` point at your computer

### The hosts file (one name at a time)

Open Notepad **as administrator**, open `C:\Windows\System32\drivers\etc\hosts`, and add a line per site:

```text
127.0.0.1  shop.test
127.0.0.1  api.shop.test
```

This works everywhere, browsers and tools alike. Its limits: no wildcards (`*.shop.test` isn't allowed), an
admin prompt for every new site, and some antivirus tools watch the file and undo changes.

### Wildcards: a local DNS server and an NRPT rule

To make every `*.test` name work without touching the hosts file, run a small DNS server on `127.0.0.1` that
answers `*.test` with `127.0.0.1` (Acrylic DNS Proxy and dnsmasq-style tools can), then tell Windows to send only
`.test` lookups to it. Windows has a built-in way to do that, the Name Resolution Policy Table. In an
administrator PowerShell:

```powershell
Add-DnsClientNrptRule -Namespace ".test" -NameServers "127.0.0.1"
```

Every other lookup keeps using your normal DNS. To undo it, find the rule with `Get-DnsClientNrptRule` and remove
it with `Remove-DnsClientNrptRule`.

## Step 2: give each site a certificate Windows trusts

Browsers only trust a certificate if it's signed by an authority in the trust store. So you create your own local
certificate authority (CA), add it to Windows once, and sign a certificate per site with it.

### With mkcert

[mkcert](https://github.com/FiloSottile/mkcert) automates this. Install it with Chocolatey
(`choco install mkcert`) or Scoop (`scoop bucket add extras`, then `scoop install mkcert`), then:

```powershell
mkcert -install                        # creates the CA and adds it to Windows
mkcert shop.test "*.shop.test"         # writes shop.test+1.pem and shop.test+1-key.pem
```

Point your web server at the two files. In nginx:

```nginx
server {
    listen              443 ssl;
    server_name         shop.test *.shop.test;
    ssl_certificate     C:/certs/shop.test+1.pem;
    ssl_certificate_key C:/certs/shop.test+1-key.pem;
    root                C:/sites/shop/public;
    # ...the same PHP location blocks as your http server block
}
```

Two things to know:

- **Keep the CA key private.** mkcert's CA can sign a certificate for *any* name, including real websites. Anyone
  who copies `rootCA-key.pem` from your computer could intercept your traffic.
- **Not every program uses the Windows trust store.** Firefox keeps its own, but can also trust certificate
  authorities added to Windows: if it still warns, check that "Allow Firefox to automatically trust third-party
  root certificates you install" is on in its certificate settings (`security.enterprise_roots.enabled` in
  `about:config`). Node.js needs `NODE_EXTRA_CA_CERTS`, and PHP's curl and OpenSSL read `curl.cainfo` and
  `openssl.cafile` in `php.ini`.

## The quick way: two switches in kiln

kiln does both steps and keeps them up to date as you add sites.

1. **`.test` addresses:** Settings → `.test` addresses (or `kiln dns on`). Windows asks for administrator
   approval once, to add the NRPT rule for `.test`; kiln answers the lookups itself while it runs. Every folder in
   `www` and every subdomain (`api.shop.test`) works the moment the folder appears, with no hosts file edits.
2. **HTTPS:** Settings → HTTPS (or `kiln https on`). Windows asks once to trust kiln's CA, with no administrator
   rights needed. Every site then also answers at `https://`, and new folders get a certificate automatically.

kiln's CA is limited to local names: it can only sign `*.localhost`, your `.test` names and loopback addresses, so
even a stolen key couldn't fake a real website. Turning HTTPS off, or uninstalling kiln, removes the CA from
Windows and deletes it. If port 443 is taken, kiln picks 8443 or another free port.

## Troubleshooting

**"This site can't be reached" for `shop.test`.** Check the name resolves: `Resolve-DnsName shop.test` should
return `127.0.0.1`. If it doesn't, the hosts entry or NRPT rule is missing, or a VPN client is overriding DNS.

**"Your connection is not private".** The certificate isn't signed by a trusted CA, or doesn't include the name
you typed. Check the certificate's names in the browser's padlock menu.

**Works in the browser, fails in PHP or Node.** Those keep their own trust lists (see above). For calls between
your own local sites, using `http://` is simplest.

**`.localhost` works in Chrome but not in Postman.** Expected: browsers handle `.localhost` themselves, Windows
doesn't. Use `.test`.

## Frequently asked questions

### What is the best local domain for development?

.test. It's reserved by RFC 2606 and RFC 6761, so it can never become a real domain, and unlike .dev it isn't
forced to HTTPS by browsers.

### Can the Windows hosts file use wildcards?

No. Each name needs its own line. For wildcard names like *.shop.test you need a local DNS server and a rule that
sends .test lookups to it, which tools like kiln set up for you.

### How do I make Chrome trust a local HTTPS certificate on Windows?

Create a local certificate authority, add it to the Windows certificate store (mkcert -install does this), and
sign each site's certificate with it. Chrome and Edge use the Windows store, so they trust it straight away.

### Is mkcert safe?

Yes, if you keep its CA key private. The CA can sign any name, so anyone with the key could impersonate real
sites to your computer. kiln's CA is restricted to local names to avoid that risk.

### Why does my .dev site redirect to HTTPS?

.dev is a real Google-owned top-level domain on the browsers' HSTS preload list, so browsers always use HTTPS
for it. Use .test for local sites instead.
