# Host several domains on one server

[简体中文](../README.md) · **English** · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

← [Back to the SitePilot README](../../docs/i18n/README.en.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> This example configures Caddy manually on a new server. If SitePilot is installed, add sites in its panel or CLI so two Caddy services do not compete for ports 80/443.

This example is for sites you manage yourself. It assumes Ubuntu or Debian, systemd, a fixed public IPv4 and Caddy receiving public requests directly. If aaPanel, 1Panel, Nginx or Apache already uses 80/443, add domains to that entry point. The installation steps below are for a new server.

## 1. Plan the domains and DNS

| Domain | DNS zone and host | Action |
|---|---|---|
| example.com | example.com · `@` | Serve the main site from its static directory |
| www.example.com | example.com · `www` | Redirect permanently with 308 to the main site, keeping the path and query |
| example.org | example.org · `@` | Serve a second independent site |
| api.example.com | example.com · `api` | Forward to local port 3001 |

Add an A record for each name at your DNS provider, all with the same real public IPv4. Some providers use a blank host for the zone apex. Add AAAA only for reachable IPv6. Before migrating, record the old answers and TTL. Switch after the new site is ready. Start testing with direct DNS resolution.

Allow public TCP 80 and 443 in the cloud security group and host firewall. Preserve SSH access and restrict its sources. Bind the backend to `127.0.0.1:3001`. Keep databases and admin interfaces private. For Docker, use `127.0.0.1:3001:8080` on the host if the app listens on `0.0.0.0:8080` inside the container.

## 2. Prepare files

Follow the [official Caddy installation guide](https://caddyserver.com/docs/install#debian-ubuntu-raspbian) to install Caddy 2 with its systemd service. Extract the example on the server or enter the repository’s `examples` directory. Run these commands where `Caddyfile` and `sites` are located. Check occupied ports first.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

Replace the sample domains, redirect targets and directories in `sites`. You can rename the files too. Remove the API configuration if there is no backend, and the www block if unused. To serve identical content while keeping each name in the address bar, list names separated by a comma and a space at the start of one block and remove duplicate definitions. Test redirects with 302 before using 308 to avoid caching a wrong destination.

Also change the example domains in the commands. Upload only public build output such as the contents of `dist` to each `public` directory. Put `index.html` directly inside. Exclude `.env`, source repositories, backups and symlinks pointing outside. The Caddy user only needs directory traversal and file read permissions.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# Check after uploading
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

For client-side routing in Vue or React, add `try_files {path} /index.html` above `file_server` in the relevant block. Keep normal 404 responses for plain static sites. The API subdomain and main site are different origins. If the browser calls the API, allow the specific main site origin in the backend as needed.

## 3. Load for the first time

The main configuration imports `sites/*.caddy` by relative path. Use these commands on a fresh installation only. They back up the default configuration and reload only after validation. On a server with existing Caddy sites, merge the `import` line, preserve existing blocks and check for duplicate names.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy requests and renews certificates for eligible domains and redirects HTTP to HTTPS. Issuance requires correct DNS, network reachability and writable persistent storage. Passing validation only confirms that the configuration can load. On failure, restore the backup or fix the files before reloading. Avoid restarting with invalid configuration.

## 4. Test from outside

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

Check the HTTP to HTTPS redirect, the www target `https://example.com/a?q=9`, the distinct home pages and the API result. Replace `/health` with a real endpoint. For 502 run `curl -i http://127.0.0.1:3001/health` on the server first. For 403 check directory permissions. For certificate failures check A, AAAA, ports and service logs.

## 5. Daily operations

- For a new site add DNS, a directory or a separate app port, and a `.caddy` file. Before changes back up originals outside `sites`, validate and reload as in section 3, then retest old and new sites. Updating web files alone needs no reload.
- To roll back, restore the original configuration or move the added file out, then validate and reload. Keep the previous website release separately. When retiring a site remove DNS first, wait for cached answers to expire, then remove the site.
- Read logs with `sudo journalctl -u caddy -f` and distinguish sites by the request host. Keep secrets out of URLs. Monitor HTTPS, status and page keywords per domain, plus disk and memory.
- Give each dynamic site its own system account or container, database credentials and resource limits. Separate static directories help organization, but the shared process can still read multiple sites. Use separate VMs for mutually untrusted clients.
- Keep encrypted daily off-host backups of `/etc/caddy`, website files, uploads, consistent database exports and the Caddy service data directory. The official systemd default `/var/lib/caddy/.local/share/caddy` contains private keys. Practice recovery regularly. One server failure affects all sites.

See [Automatic HTTPS](https://caddyserver.com/docs/automatic-https) · [Service management](https://caddyserver.com/docs/running) · [Imports](https://caddyserver.com/docs/caddyfile/directives/import) · [Static files](https://caddyserver.com/docs/caddyfile/directives/file_server) · [Reverse proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
