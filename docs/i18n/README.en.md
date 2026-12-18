# SitePilot · Manage multiple domains on Ubuntu

[简体中文](../../README.md) · **English** · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

**Host several websites on one Ubuntu server with a single public IPv4 address.** Enter a domain in your browser, then upload an HTML file or ZIP archive or select a local application. SitePilot generates, validates and loads the Caddy configuration. The panel listens on loopback. Use an SSH tunnel for remote access, or manage sites from a numbered terminal menu.

**1.4.1 · Preview** · [Try the offline panel](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [Download the sizing calculator](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [Packages and offline guide](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [Commit history](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

On the GitHub file page, select **Download raw file**. Open the downloaded HTML in your browser. The offline panel reads the size of files you select and simulates server resources, sites and checks. Files stay on your device. Reload to reset the demo. To download actual backups, sign in to the Ubuntu panel. No Windows launcher is required. The screenshots and bundled guide use Chinese. You can change the panel and CLI language.

**Daily tasks.** Preview site size, individual pages and remaining space before publishing. Choose **Update site** to replace the home page or one other page and keep the rest. Use **Maintenance** to see CPU, memory, disk, network rates, page views, traffic and access logs. Run checks, download either version, roll back, enable or disable a site, and validate and reload routes.

## How much server capacity do you need?

**Count independent sites, then estimate page size and traffic.** If `example.com` and `www.example.com` serve the same files, count their storage once and include traffic from both names. `/about` and `/posts/1` are paths within a site.

These **starting estimates** assume low-traffic static sites, 100 views per site per day and a 30-day month. Each row uses the upper end of the site range. Peak load is the combined number of page loads per second. Disk and bandwidth estimates include a 30% margin.

| Sites | CPU / RAM | One unpacked version per site | Transfer per page | Combined peak | Disk budget | 30-day outbound | Suggested uplink |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 page/s | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 pages/s | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 pages/s | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 pages/s | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **Small installations.** A minimal Ubuntu cloud image with a few light sites may fit in 1 GiB. For a fresh installation or room for updates and background jobs, start with at least 2 GiB and check the [Ubuntu requirements](https://ubuntu.com/server/docs/reference/installation/system-requirements/). CPU and RAM figures are planning estimates. Throughput and response times depend on the workload.
- **Reverse proxies.** Add peak CPU, memory and persistent storage for the backends, caches and databases to the front end in the table. Count a single app serving ten domains once. Count ten independent apps separately. If the apps need 2 GiB and the front end needs 2 GiB, start at 4 GiB.
- **Limits.** Up to 200 sites including disabled sites, 1–20 domains per site, 32 MiB per upload and 100 MiB or 3000 entries per extracted ZIP. Images and video often compress poorly. Consider a reverse proxy or external object storage for large sites.
- **Tests.** Separate Ubuntu VMs verified content for 200 static sites and 200 proxy routes to one app. Each rejected site 201. Another test bound 20 domains to one site. See [measurements and raw data](../benchmarks.md). We have not tested 4000 domains with active public certificates.

## Check upload size and remaining capacity

1. **Open the panel.** The summary shows the estimated number of additional static sites, sample size, limiting resource, free disk, available memory and CPU cores. It uses the average size of the current static releases, or a 10 MiB sample when none exist.
2. **Choose HTML or ZIP.** The blue preview uses current capacity from the authenticated panel to estimate how many more sites of that size will fit after publishing. The file is still local. Updates reuse the existing slot. Expand **Page sizes** to see the bytes per HTML file. ZIP previews use the directory entries. The server validates files and measures actual sizes when publishing.
3. **After publishing**, select the blue size in the site list to see both versions, HTML sizes and page totals including recognized local assets. Open **Capacity details** to compare limits. Capacity refreshes about once a minute while visible, when you return to the tab and after actions. Use **Refresh list** for an immediate update.

![Preview a two-page site locally and estimate remaining slots](../size-upload.png)

**Shared assets.** A 2 MiB test site has two HTML pages of just 2 KiB and 1 KiB. Both refer to one 1 MiB image. Allow for that transfer on either page. The server stores the image once, so adding both page totals would overstate disk usage.

![HTML size and total including recognized local assets](../size-pages.png)

SitePilot follows local references to common images, scripts, styles and fonts once per page. It runs no scripts and fetches no external URLs. It analyzes up to 2 MiB per HTML or CSS file and 8 MiB per detail request, with limits on references and traversal. It flags possible undercounts while reporting the actual HTML bytes. External resources, dynamic calls, caching, compression and video playback all affect network traffic.

### How the remaining site count works

The panel takes the smallest estimate across all constraints. On our Ubuntu VM, four sites of 1, 10, 50 and 99 MiB averaged 40 MiB. With about 5.86 GiB free, the estimate was **60 more similar static sites**. Selecting a 99 MiB site changed the preview to **23 more of that size after publishing**. See [test data and screenshots](../benchmarks.md).

| Constraint | Built-in rule for low traffic |
|---|---|
| Site slots | 200 minus all existing sites, including disabled and proxy sites. Aliases share a slot |
| CPU | Below 1 core, multiply cores by 50 and round down. Allow 50 sites from 1 to under 2 cores and 200 from 2 cores up. Subtract existing sites |
| RAM | The 1, 2 and 4 GiB tiers allow 10, 100 and 200 sites, with about 10% tolerance for system reservations. Below the first tier, wait before adding sites. Subtract existing sites, then check available memory. Reserve 15% of total RAM or 256 MiB, whichever is larger, and budget 4 MiB per new static site |
| Disk | Reserve 15% of total space or 512 MiB, whichever is larger, plus 64 MiB of temporary space. Free space already excludes existing files. Allow for second versions of existing sites and one update to the largest site. Budget two versions with directories for each new site. Round files and directories up to filesystem blocks |
| Inodes | Where reported, reserve 5%, then allow files and directories for second versions, one full update and two versions of each new site |

On Ubuntu, SitePilot reads [available blocks and inodes](https://man7.org/linux/man-pages/man2/statfs.2.html) on the site filesystem, [system memory](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html) and CPU capacity available to the process. It checks visible parent limits under [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html). It withholds estimates when key data is missing. Existing sites are measured automatically after upgrade.

![Compare available capacity by resource](../size-server.png)

**If the estimate is zero**, check the limiting resource before freeing space, adding capacity or reducing load. This advisory never shuts down sites. The software limit is 200 sites. Evaluate peaks, certificates, databases and application workloads separately. Use the calculator below to plan a purchase.

### Size a server for your own pages

Open **Server sizing** in the panel or download the standalone calculator. Enter one group per type of site. Load representative pages with the browser’s Network inspector open. Include HTML, images, fonts, scripts and API responses. Measure first and repeat visits separately, then weight by their expected shares. With a CDN, use origin traffic reports. Budget streaming, downloads and persistent connections separately.

| Estimate | Calculation |
|---|---|
| 30-day outbound (GiB) | Sum `sites × daily views per site × MiB per page` across groups, then multiply by 30 ÷ 1024 |
| Suggested uplink (Mbps) | Sum `group peak pages/s × MiB per page`, then multiply by 8.388608 × 1.3. Assumes simultaneous peaks |
| Two static versions (MiB) | Sum `sites × unpacked MiB per version`, then multiply by 2. The first publication uses one version |
| Disk budget (GiB) | Round up `(system and other files in GiB + (two versions in MiB + largest site in MiB + 64 MiB) ÷ 1024) × 1.3` |

Adjust the 20 GiB example allowance for the OS, logs, backups and retained files from removed sites. Publishing writes a new directory and cleans up the oldest version only after success. This requires room for the largest update plus 64 MiB of temporary storage. Watch blocks and inodes with many small files. 1 MiB = 1,048,576 bytes, 1 GiB = 1024 MiB. Mbps is decimal.

**For 10 sites** with 100 daily views each and 2 MiB per view, allow about 58.59 GiB over 30 days. At a combined peak of 3 pages/s, plan for 65.43 Mbps upstream. Reducing transfers to 0.25 MiB gives about 7.32 GiB/month and 8.18 Mbps at the same traffic level.

![Add groups of sites with different sizes to the calculator](../capacity.png)

## Features

![SitePilot on Ubuntu over an SSH tunnel](../dashboard.png)

| Use case | What SitePilot does | What you need |
|---|---|---|
| Static sites | Unpacks uploads, routes domains, keeps the previous version and supports SPA fallback | Public HTML or a ZIP of built files |
| Reverse proxy | Detects allowed local ports and writes proxy rules after confirmation | A running HTTP app |
| Public HTTPS | Caddy requests and renews certificates for eligible domains and redirects HTTP | Correct DNS and reachable ports |
| Operations | Checks, page or site updates, downloads of both versions, rollback, enable/disable, reload and capacity estimates | An administrator token. Use SSH and sudo for token resets and system maintenance |
| Monitoring and logs | Samples every 3 seconds. Groups aliases and counts requests, views, errors and HTTP body bytes in both directions | No tracking script. Enter provider limits for bandwidth percentages |
| Remote administration | Panel and CLI share a local API bound to `127.0.0.1:9180` | An SSH account and server allowing local forwarding |

Designed for a single administrator. Anyone with the token can manage all sites. All sites share a service account. Tenant isolation, domain registration, hosted DNS, databases, application supervision, clustered load balancing and high availability are outside its scope. It leaves cloud firewall rules, DNS records and migration of existing web services to you.

Choose a macOS-style light or dark appearance or follow system settings. The globe at the top right of the login screen or in the sidebar changes language. Your browser remembers the choice. Tools collapse to icons on phones.

![Dark appearance](../dark.png)

## How a single IPv4 address serves different sites

Suppose you have two static sites and one application. All four A records use the same public IPv4. Replace the documentation address `203.0.113.10` with your server’s reachable public IP.

| DNS zone | Host | A record value | Domain in SitePilot | Destination |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | Static site A |
| example.com | www | 203.0.113.10 | www.example.com | Alias for site A |
| example.org | @ | 203.0.113.10 | example.org | Separate site B |
| example.com | api | 203.0.113.10 | api.example.com | Forward to `127.0.0.1:3001` |

~~~text
Visitor’s browser
    │  ① DNS resolves each name to the same IPv4
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② TLS selects the certificate by SNI
                                   │  ③ Route by the requested hostname
                                   ├── example.com / www.example.com  →  Site A
                                   ├── example.org                    →  Site B
                                   └── api.example.com                →  Local app on 3001

Admin browser → local 127.0.0.1:19180
    │  encrypted SSH tunnel
    ▼
server 127.0.0.1:9180 → SitePilot ── validate and reload ──▶ Caddy
~~~

1. **DNS finds the address.** Several [DNS A records](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) can point to one IPv4. Enter just the IP address in the A record. The URL and protocol determine path and port.
2. **HTTPS selects a certificate.** During the TLS handshake the browser usually supplies the name through [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3). Caddy selects a certificate covering that name and the client verifies it.
3. **HTTP identifies the site.** For `https://example.org/posts/1`, HTTP/1.1 usually sends `Host: example.org`. HTTP/2 and HTTP/3 can use [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2). [Caddy matches the hostname](https://caddyserver.com/docs/caddyfile/concepts) and looks for the resource under site B. Visiting the IP directly may match no site.
4. **The proxy reaches the app.** For `api.example.com/orders?id=7`, Caddy calls `http://127.0.0.1:3001/orders?id=7` internally and returns the response. The public domain stays in the address bar. The backend can listen only on loopback. See [Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).
5. **Administration is separate.** Closing the SSH tunnel leaves published sites running. The management tunnel alone does not make a server publicly reachable.

### What happens when you publish

Both clients submit changes to the local API. It checks the token, configuration revision, domain uniqueness and file limits. It stages files in a new directory, generates a candidate Caddyfile, runs `caddy validate` and then `caddy reload` over a local Unix socket. On success it replaces the configuration and keeps the previous files. On failure it attempts to restore the previous configuration and displays an error. Stale edits are rejected. Refresh, review and submit again.

This example illustrates routing. SitePilot manages the actual directories using site and version identifiers.

~~~caddyfile
example.com, www.example.com {
    root * /var/lib/sitepilot/www/SITE_A/VERSION_A
    file_server
}
example.org {
    root * /var/lib/sitepilot/www/SITE_B/VERSION_B
    file_server
}
api.example.com {
    reverse_proxy 127.0.0.1:3001
}
~~~

## Installation when you are ready to deploy

To explore without installing, download and open [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html). The following steps enable systemd services. Back up any existing sites and plan port usage first.

### 1. Check architecture and ports on Ubuntu

Use Ubuntu Server 24.04 LTS with systemd and sudo access. Packages cover amd64 and arm64. The capacity measurements come from amd64. Run the commands in order.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

Expect `amd64` or `arm64`, then `systemd`. If all three ports are free, the last command prints just the header. Identify any Nginx, Apache or other process on 80, 443 or 9180 before making changes. SitePilot runs a separate Caddy service and does not take over an existing configuration.

### Install from the APT repository (recommended)

Run these commands on Ubuntu. If curl is missing, run `sudo apt update && sudo apt install ca-certificates curl` first. The commands verify the source file, bind the key to this repository and let APT select and verify the package for your architecture. Stop on any checksum or signature error.

To download the deb into the current directory without installing it, replace `sudo apt install sitepilot` and all following lines in this block with `apt download sitepilot`.

~~~bash
src=$(mktemp) &&
curl -fsSL https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/sitepilot.sources -o "$src" &&
echo "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918  $src" | sha256sum -c - &&
sudo install -m 0644 "$src" /etc/apt/sources.list.d/sitepilot.sources &&
rm -f "$src" &&
sudo apt update &&
sudo apt install sitepilot &&
sitepilot doctor &&
sudo sitepilot menu
~~~

After the checks pass, skip to step 4 and save the first token. Add the repository only once. If your server cannot reach GitHub, use steps 2 and 3 instead.

### 2. Download and copy the package

Open [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1), select the file and choose **Download raw file**.

| File | Purpose |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Intel or AMD x86-64 servers |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | 64-bit ARM servers |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | SHA-256 checksums for the downloads |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | Offline documentation and examples in ten languages |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | Offline guide in Chinese with contents, commands and screenshots |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | Local browser simulation without a server token |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | Standalone resource and bandwidth calculator |

Open PowerShell or a terminal **in the downloads folder on your computer**. Replace `USER`, `SERVER` and `22` with your SSH username, server address and port. On ARM, replace `amd64` with `arm64`. Skip the copy if the files are already on the server. Verify the SSH host fingerprint with the provider on first connection.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` uses uppercase `-P` for the port. `ssh` uses lowercase `-p`. A completed upload should show 100%. After signing in, continue in the Ubuntu terminal.

### 3. Verify and install with APT

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

Expect the filename and `OK`. If the file or checksum entry is missing or verification fails, check the version and download source before proceeding. After checking integrity, run the following commands.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

The terminal hides your sudo password as you type. Review APT’s proposed changes before confirming. Keep `./` so APT installs the local deb and resolves dependencies. If all dependencies are available you may skip updating the index. Runtime requires no Docker, Python, Node.js or desktop, and installation adds no third-party APT source. The optional `setup.sh` in the source tree checks packages in its directory.

Expect **four checks to pass** for systemd, Caddy, the management service and panel authentication. With no sites, Caddy may leave 80/443 unused. Check public DNS, certificates and applications separately.

### 4. First sign-in and token reset

- During installation, `sitepilot keygen` generates **48 hexadecimal characters** from the system’s secure random source. The first interactive `sudo sitepilot menu` shows the token and reminds you to save it. Store it in a password manager immediately. Installation logs omit it.
- Choose **11** or run `sudo sitepilot token` to see the current token. Keep it out of messages, Git, links and screenshots. Interactive terminals remind you to save it. Redirecting the explicit `token` command writes the raw value.
- Choose **12** or run `sudo sitepilot reset-token`. Enter uppercase `RESET` to confirm. Other input cancels. SitePilot generates a new token and restarts the management service. On success all old tokens expire and browsers must sign in on their next API request. Caddy keeps running.
- Use **13** for SSH instructions, **14** to save the CLI language, **15** for capacity and sizes, **16–18** for page updates, backup export and reload, **19–20** for metrics and access logs and **0** to exit. `sudo sitepilot` also opens the menu.

## Open the panel from your computer over SSH

**Open a separate terminal on your own computer** and substitute your SSH user, host and port. Run the forward locally, outside the remote SSH session.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. Authenticate and keep the window open. Silence after authentication is normal.
2. Open [http://127.0.0.1:19180/](http://127.0.0.1:19180/) on your computer, paste the saved token and choose **Sign in**. When the panel shows **Caddy connected**, you can create sites.
3. Choose **Sign out** when done, then press `Ctrl+C` in the tunnel window. If local port 19180 is busy, change it in the command and browser to a free port such as 19181. Keep the server port at 9180.

[OpenSSH local forwarding](https://man.openbsd.org/ssh.1#L) binds 19180 to your computer’s loopback address. The local browser uses HTTP. SSH encrypts the connection between machines and the server connects to its own 127.0.0.1:9180. Keep the panel and Caddy admin interface off the public internet. A browser on the same Ubuntu host can use [local port 9180](http://127.0.0.1:9180/) directly.

![Login screen and language selector](../login.png)

## From your first page to automatic proxy configuration

### 1. Try a site without buying a domain

From the empty site list, choose **Try sample site**. Keep `hello.test`, static files and HTTP only, then select **Save settings**. Run this in Ubuntu and look for `SitePilot OK`.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

Install curl with `sudo apt install curl` if needed. `.test` is reserved for testing. Browsers generally need a local mapping for it. Anyone who can reach port 80 and supply the matching Host may see the site even without public DNS. Use only public content.

![Editor with multiple domains](../editor.png)

![Ubuntu returns the expected sample home page](../check.png)

### 2. Publish your own files

1. For one page, select `.html` or `.htm`. It becomes `index.html`. For a larger site, ZIP the built files with the home page at the root or one shared outer folder. Exclude secrets, backend source, `.env`, `.git` and `__MACOSX`.
2. Choose **Upload files** and enter a domain or root URL such as `blog.test` or `https://example.org/`. Omit subpaths, queries and ports. New bare domains default to HTTPS except `.test`, which uses HTTP. An explicit `http://` requests unencrypted access.
3. Drop the file, check page size and capacity, then select **Publish**. A matching existing site offers **Update site** instead. Review the scope. Aliases share content. Leaving the file field empty when editing keeps the current files.
4. Use **Advanced setup** or **Edit** to serve one site from several bare domains separated by spaces or commas, such as `example.com, www.example.com`. Leave SPA fallback off for plain HTML. For client-side routing in Vue or React, enable it to handle refreshes on nested paths.
5. Choose **Check**. For a static site, the server requests the domain locally and compares the home page length and SHA-256. Check images, scripts and certificates separately using the real domain from outside the server.

![Upload panel](../quick.png)

![Local verification for a static site](../verified.png)

### 3. Configure a reverse proxy automatically

Start the HTTP app on this server, whether it uses Node.js, Python, Go or another runtime. For a container, publish the port on the host’s loopback address. Check it with both commands.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

Choose **Connect app** and enter `api.example.com`. The panel sends HTTP HEAD requests to allowed local ports. It selects a single match automatically or asks you to choose among several. If none respond, start the app and select **Rescan**. Choose **Set proxy** and confirm the destination. Quick publishing checks it again before saving.

**An HTTP response only proves a service answered.** A root path returning 404 or 405 may coexist with working endpoints elsewhere. Confirm the application can be made public. Keep private consoles and unauthenticated internal APIs private. Proxy verification checks `HEAD /` at the front end. Also test real application paths. The advanced form lets you select an allowed port manually without detection.

Defaults are `3000 3001 8000 8080`. Separate ports in `/etc/sitepilot/ports` by spaces or newlines. Allowed range 1024–65535, excluding 2019 and 9180. Run `sudo systemctl restart sitepilot` and refresh the panel. Disable the relevant site before removing a port. Removing a port alone leaves existing proxies active.

![Choose a detected local service](../proxy.png)

![Verify the proxy front end](../proxy-check.png)

### 4. Use a real domain and HTTPS

Add the A records at your DNS provider. The apex usually uses `@` and subdomains use `www` or `api`. Add AAAA only for working IPv6. Check the public address, NAT, cloud security group, firewall and TCP 80/443. Keep your SSH port available. Public site domains need no connection to 19180, 9180 or internal app ports.

Select HTTPS and allow time for DNS and issuance. [Caddy automatic HTTPS](https://caddyserver.com/docs/automatic-https) obtains and renews certificates when requirements are met. Check from another machine. Use `curl.exe` in Windows PowerShell if necessary.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

Verify DNS, the HTTP redirect and the actual HTTPS response. A CDN may return an edge IP. Test the origin separately when diagnosing issues. Respect certificate warnings. **Enabled** only confirms that the route is active.

### 5. Use a phone

Create the same tunnel in a mobile SSH client supporting local forwarding, then open the local URL on that device. Your computer’s 127.0.0.1 is private to that computer. On small screens the terminal icon shows SSH help, the chart opens the calculator and the globe changes language.

![Site management on a narrow screen](../mobile.png)

## Updates, backups and rollback

Find the domain in **Site list** and select **Update site**. You can also start in **Maintenance** or type the primary name or an alias in the publish box. DNS stays unchanged. Back up first, especially when replacing multiple files.

### Practice with the example

In the offline guide’s update section, save `garden-v1.zip` and `news-v2.html`. Both are embedded. The [example source](../../examples/update) is also available. Keep the server installation ZIP separate from your site uploads.

1. Open the offline panel from the guide. Enter `garden.test`, choose **garden-v1.zip** and expand the size preview. Confirm two pages and three files, then choose **Publish**.
2. Find `garden.test`, choose **Update site** and select **news-v2.html**. Under **Update scope**, choose `news/index.html` and confirm. The home page and shared stylesheet stay intact.
3. Review the action in **Maintenance** and choose **Roll back**. The offline panel simulates site state without running uploaded pages. On Ubuntu, a visitor at `/news/` sees the notice change from Saturday to Sunday and back after rollback. Configure local name resolution for `.test` on the visitor’s device.

![Refreshing the article on Ubuntu displays the Sunday notice](../garden-preview.png)

### Choose what to update

| Goal | Select | Confirm in the panel |
|---|---|---|
| Replace the home page | New HTML | Multi-file sites default to **Replace only index.html and keep other files**. A single-file site replaces the home page directly |
| Update one article | New HTML with any filename | In **Update scope** choose `docs/index.html` or another existing page. Verify the URL, such as `/docs/` |
| Change images, styles or scripts, or add pages | A ZIP of the complete site | A ZIP replaces the whole site. Missing files disappear from the new version |
| Convert a multi-file site to one file | One HTML file | Explicitly select **Replace the whole site and remove other files** |
| Change domains or protocol only | No file | Choose **Edit** and save the settings. Files remain unchanged |

![Replace docs/index.html and keep the other files](../page-update.png)

1. Check the address, target page, new total size and aliases. Choose **Update site**, review the confirmation and submit. Canceling leaves the old site intact.
2. The panel requests the site locally through Caddy by domain and compares the home page or selected page with the upload. After verification, refresh the public URL, check images and styles, inspect any CDN cache and verify the HTTPS certificate externally.
3. For a faulty release, choose **Roll back** in **Maintenance** and confirm. Recheck the main name and aliases. This swaps the current and previous static versions while preserving domains and protocol. Only two versions are kept. Further releases may discard older files.
4. To restore a downloaded site ZIP, use **Update site** on the original site, upload the complete archive, confirm and verify. The same upload limits apply. **Never upload a server backup as a site ZIP.**

### Maintenance

![Live checks for two domains, backups and recent actions](../operations.png)

- **Health checks** show the panel API, Caddy admin connection and saved configuration consistency. Investigate any mismatch over SSH. Test public access separately.
- **Check all sites** checks every enabled domain and alias, up to four at a time. It shows progress and failures and can be stopped. Static checks compare the home page. Proxy checks use `HEAD /` and report responses such as 502 when the backend is offline.
- **Back up current** and **Back up previous** download the chosen static files as a ZIP. These exclude tokens, configuration, certificates, databases and backends. The previous version button appears only when available. Keep long-term copies off the server alongside full system backups.
- **Validate and reload** asks for confirmation and reloads saved routes while preserving files and keeping the server running. **Disable** suspends all names for a site while retaining its files and slot. **Enable** restores service.
- **Recent activity** shows the last 50 changes and reloads across both clients, including time, action, primary domain, result and revision. Rejected logins, previews, downloads and cancellations are excluded. Use SSH for detailed service logs, upgrades, token resets and restarts.

## Live monitoring, site traffic and access logs

Sign in and open **Maintenance**. All three tabs show the last minute of server activity. The offline panel simulates resources, traffic and logs locally. The **Simulated server** label remains visible when paused.

![Resource graphs, bandwidth utilization and four sites ranked during a 20 MiB transfer on Ubuntu](../monitor-transfer.png)

In this isolated test, fetching the HTML and asset for `size4.test` added one view, two requests and 20 MiB of outbound body data. The other three sites stayed unchanged. We used a 100 Mbps uplink and 200 Mbps downlink reference.

### Read server load

| Metric | Source | Interpretation |
|---|---|---|
| CPU | Two reads of `/proc/stat`, using the change in total time across cores less idle and I/O wait | 0–100% across the host. One fully busy core out of two is about 50% |
| **Memory** | `MemTotal − MemAvailable`, with used and total bytes | Available memory reflects reclaimable Linux cache. Capacity estimates also account for service quotas |
| **Site disk** | `statfs` on the filesystem containing `/var/lib/sitepilot/www`. Used blocks equal total minus free | Includes everything on that partition. Capacity estimates use space available to the service account after reserves |
| **Bandwidth** | Solid green ↑ sent, dashed blue ↓ received. Byte counter changes divided by elapsed time | Automatically uses B/s, KiB/s or MiB/s. Includes SSH and other host traffic. Prefers device-backed interfaces, otherwise sums non-loopback interfaces |

1. The server samples every 3 seconds and keeps up to 21 points. CPU and network rates need two valid readings. `—` indicates missing data. Times use the browser’s local clock. Charts use local SVG without external analytics.
2. Expand **Link speed and utilization**. For a 100 Mbps uplink and 200 Mbps downlink enter `100` and `200`. Values stay in this page session and clear on refresh or sign-out. Leave them blank for rates alone.
3. Utilization is `bytes/s × 8 ÷ (limit in Mbps × 1,000,000) × 100%`. Sending 10 MiB/s is about 83.89 Mbps, or 83.9% of 100 Mbps. Virtual link speeds can differ from the plan. Multiple adapters, internal traffic or bursts can push the figure above 100%.
4. Choose **Pause** to read a snapshot. Changing filters still fetches data. Hiding the tab or closing the window stops polling while the server continues collecting. Sampling and polling run separately, so completed requests may appear a few seconds later. Check warnings and the last update time if disconnected.

See the [Linux proc filesystem](https://docs.kernel.org/filesystems/proc.html) and [network interface statistics](https://docs.kernel.org/networking/statistics.html) for the underlying counters.

### Find busy sites and large transfers

In **Traffic** select this hour, today or the last 7 days. Sort by views, requests, errors, inbound or outbound bytes in descending order. Hour and day boundaries use **UTC**. Seven days includes today and the previous six days. The panel shows when collection actually began. Earlier unrecorded traffic cannot be recovered. Aliases share one site ID. Updates and rollback preserve counters. Removed sites leave the totals and a recreated site gets a new ID.

- The **Views** counter includes successful 2xx GETs returning HTML or XHTML, including bots. It does not measure unique visitors. SPA navigation, 304 responses and browser or CDN cache hits may add no views.
- **Requests** include completed pages, images, CSS, API calls, HEAD requests and failures. A page and five images fetched successfully from the origin count as one view and six requests. **Errors** include 4xx and 5xx. Unmatched hosts, automatic HTTPS redirects before routing and built-in probes are excluded.
- **Transfer** counts HTTP request body bytes Caddy read and response body bytes it sent. Site totals exclude headers, TLS, retransmissions, the admin tunnel, internal backend calls and other applications. Use the host rate for overall load and the outbound ranking to find heavy sites. Your provider defines billable traffic.

![Static and proxied sites on Ubuntu over SSH](../monitor-traffic.png)

### Investigate unusual requests

![Live records filtered by site, HTTP status and path](../monitor-logs.png)

1. In **Sites** or **Traffic** select **Access logs** next to a site to preselect it. The top tab also lets you inspect all sites.
2. Select `4xx` and search for `/missing` to find missing files. Check the archive and filename case. For `5xx` identify the domain, time and path. A proxy `502` calls for checking the backend process, port and intended public paths.
3. Rows show browser-local time, status, method, original path, matched domain, source network, duration and body bytes in both directions. **Clear filters** restores all sites for the period. Search a specific alias by name.
4. Filters search the most recent **100 available records per site** and return up to 100 combined. Period counters are independent and may be much larger. Long paths are shortened for display. Keep secrets and personal information out of paths.

### Log sources and retention

[Caddy access logs](https://caddyserver.com/docs/caddyfile/directives/log) and [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) capture site IDs and request fields. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) excludes local checks with the built-in probe marker. No client script is required, including for proxied sites. Access logs omit request and response headers and query strings. The direct peer is reduced to /24 for IPv4 and /48 for IPv6. A CDN may appear as the source network.

The service reads private files incrementally. It saves totals and offsets about every 30 seconds and on clean shutdown. Raw logs rotate at 8 MiB or 24 hours. Up to three archives are kept with a 168-hour age limit. Heavy traffic can shorten retention. On restart the service rebuilds recent entries from available files and counts unread hits. Long downtime, full disks, corruption or early rotation can cause gaps. Check disk and both services for delayed or incomplete statistics. These short-term counts are unsuitable for full audits or billing.

## Numbered menu and command reference

Run `sudo sitepilot` or `sudo sitepilot menu` on Ubuntu. Enter a number and press Enter. Upload paths refer to **files on the server**. Use the browser for files on your computer.

| No. | Action | Command on Ubuntu |
|---|---|---|
| 1 | List sites, domains and configuration revision | `sudo sitepilot list` |
| 2 | Create or replace an entire site. For one page see 16 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | Configure a reverse proxy | `sudo sitepilot proxy api.test 3001` |
| 4 | Find apps on allowed ports | `sudo sitepilot apps` |
| 5 | Check home page and DNS. The CLI accepts an optional page path | `sudo sitepilot verify blog.test` |
| 6 | Enable a disabled site | `sudo sitepilot enable blog.test` |
| 7 | Disable every domain of a site | `sudo sitepilot disable blog.test` |
| 8 | Swap current and previous files | `sudo sitepilot rollback blog.test` |
| 9 | Unbind all names and keep files on disk | `sudo sitepilot remove blog.test` |
| 10 | Check services | `sitepilot doctor` |
| 11 | Show the current token | `sudo sitepilot token` |
| 12 | Generate a new token after confirmation | `sudo sitepilot reset-token` |
| 13 | Show local SSH forwarding steps | `sitepilot tunnel` |
| 14 | Save the CLI language | `sudo sitepilot --lang en menu` for English this session |
| 15 | Resources, site sizes, pages and remaining slots | `sudo sitepilot capacity` |
| 16 | Replace an existing HTML page only | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | Export one version. Change `previous` to `current` for the live files | `sudo sitepilot backup blog.test previous` |
| 18 | Confirm, validate and reload all saved routes | `sudo sitepilot reload` |
| 19 | Server metrics and today’s traffic | `sudo sitepilot monitor` with optional `hour`, `day` or `week` |
| 20 | Recent hits by main domain or alias. Press Enter for all | `sudo sitepilot logs blog.test` omit the domain for all sites |
| 0 | Exit without stopping websites | `sitepilot --help` for command help |

Option 19 prints a snapshot. Run `sudo watch -n 3 sitepilot monitor day` on Ubuntu for continuous updates. Press Ctrl+C to stop. Option 20 shows up to 100 recent entries from the last 7 days. CLI times use UTC.

**Single-page update.** In option 16 select an existing HTML file by number, enter the new HTML path on Ubuntu, check the changes and type `y`. All aliases update together. Enabled sites are checked after publishing. Repeat the check with `sudo sitepilot verify blog.test docs/index.html`. The `publish` command still replaces the whole site.

Option 17 creates a randomly suffixed ZIP with mode 0600 in the current server directory. Choose a private directory outside the web root. The CLI checks file length, ZIP integrity and a nonempty home page before printing the filename.

**Terminal exercise.** Create two pages in a temporary directory on a test server. `mktemp` avoids overwriting existing files. Both test domains must be unused.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

Both requests reach 127.0.0.1 and should return A and B respectively. Review domains and type `y` to confirm updates, proxies, enabling, disabling or rollback. Removal requires the full primary name. Omitting a proxy port triggers detection and a choice if several respond. The CLI preserves existing aliases and routing. Use the panel to add multiple aliases, change protocols or set SPA fallback.

![SSH and CLI hints](../commands.png)

### Ten languages

The browser remembers your local choice. Menu 14 saves the server’s CLI preference in `/etc/sitepilot/language`. Priority is `--lang`, `SITEPILOT_LANG`, saved preference, then Chinese. Command names, `y` and `RESET` stay fixed. Arabic reads right to left with commands, domains and ports left to right. Language packs cover the panel, verification messages and CLI. APT, the OS and external tools use their own settings.

| Code | Language | Code | Language |
|---|---|---|---|
| zh | 简体中文 | en | English |
| es | Español | fr | Français |
| de | Deutsch | pt | Português |
| ru | Русский | ja | 日本語 |
| ko | 한국어 | ar | العربية |

~~~bash
sitepilot --lang en --help
sudo sitepilot --lang ja menu
sitepilot --lang es tunnel
~~~

## Maintenance, upgrades and troubleshooting

### Data and permissions

| Location | Purpose |
|---|---|
| `sitepilot.service` | Management process under the restricted `sitepilot` account, bound only to `127.0.0.1:9180` |
| `sitepilot-edge.service` | Separate Caddy service with website listeners and admin socket `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | Root-only token, mode 0600. The service reads a copy via systemd LoadCredential |
| `/etc/sitepilot/ports` | Local HTTP ports allowed for publishing |
| `/var/lib/sitepilot/Caddyfile` | Site state, revisions and generated routes. Avoid manual changes or partial restores |
| `/var/lib/sitepilot/operations.json` | Last 50 actions, mode 0600. May be absent before the first action |
| `/var/lib/sitepilot/access/access.log` | Private Caddy access log outside all web roots. File 0600, directory 0700 |
| `/var/lib/sitepilot/traffic.json` | Seven UTC calendar days of counters and log offsets, mode 0600. No individual request paths |
| `/var/lib/sitepilot/www/` | Static files organized by site ID and version |
| `/var/lib/sitepilot/data/` | Certificates, keys and Caddy runtime data. Protect backups as sensitive |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | Management executable and bundled Caddy 2.11.9 |

The browser token lives in the tab’s sessionStorage. Sign out on shared devices. Publish only public content. Keep tokens, private keys and backups out of site ZIPs and Git. Removing a site leaves DNS, certificates and files intact. Check retained disk use after repeated removals. A server outage affects every site. Keep off-host backups and practice recovery.

### Routine checks

~~~bash
sitepilot doctor
sudo sitepilot list
sudo sitepilot capacity
sudo sitepilot monitor week
sudo sitepilot logs
sudo systemctl status sitepilot sitepilot-edge --no-pager
sudo journalctl -u sitepilot -n 40 --no-pager
sudo journalctl -u sitepilot-edge -n 60 --no-pager
sudo du -sh /var/lib/sitepilot/www /var/lib/sitepilot/data
df -h /var/lib/sitepilot
df -i /var/lib/sitepilot
~~~

| Symptom | What to check |
|---|---|
| Silent SSH window | `-N` runs no remote command. Keep it open and visit local port 19180. For a bind error use a different local port |
| Connection failure or 403 | Check the tunnel, `http://127.0.0.1:19180/` and SSH forwarding permissions. Run `sitepilot doctor` on the server |
| Login returns 401 | Option 11 shows the token. Check for spaces. If exposed, reset via 12 and sign in again on all browsers |
| Site gateway disconnected | Check 80/443 and `sitepilot-edge` logs. Resolve conflicts before restoring the service |
| Zero visits | Confirm requests reach this server. Check requests over the last 7 days under **Traffic**. Probes are excluded. Images and API calls are not page views |
| Logs empty or delayed | Clear filters and wait two refreshes. Check Caddy’s write access to `/var/lib/sitepilot/access`, disk, clock and both service logs |
| Network rate missing | Allow two samples. Check active non-loopback interfaces with `ip -s link`. Set both directional limits for percentages |
| Wrong DNS result | Compare A/AAAA records, TTL, caches and CDN settings with external lookups |
| Home page 404 or missing assets | Check domain, archive layout, case and build paths. Use `curl -H` for local HTTP tests only |
| Certificate pending | Check public IP, forwarding, time and ACME logs. Avoid repeated issuance attempts |
| Proxy 502 or app undetected | Check `127.0.0.1:PORT` locally, then the listening address, allowlist and real app path |
| Upload failed | Check compressed and unpacked sizes, file count, home page, hidden paths, symlinks and free disk. Upload the built site |
| Old content after update | Verify scope, path, domain and local checks, then browser, service worker and CDN caches |
| Capacity missing or zero | If missing, refresh and verify directory access, system counters and configuration. For zero, open **Capacity details** and check `df -h` and `df -i` |
| Backup download failed | Check version availability, read permissions, temporary space and destination storage. Export one version at a time |
| Data changed | Another tab or CLI committed changes. Refresh and review before resubmitting |

If the services are disabled and ports are available, run `sudo systemctl enable --now sitepilot-edge sitepilot` followed by `sitepilot doctor`.

### Backup, recovery and upgrades

Pause publishing. Create a root-only archive on Ubuntu, verify its checksum, encrypt it and store a copy elsewhere. It includes the token, keys and access paths. Requests can still be logged during an online backup. For a consistent snapshot stop both services during a maintenance window, then restart and verify.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **Upgrade · APT** With the repository enabled, back up your sites and run `sudo apt update && sudo apt install --only-upgrade sitepilot`. For a local deb installation, first add the repository or continue downloading updates manually.
- **Upgrade · .deb** Back up and verify the new deb as above. Run `sudo apt install ./sitepilot_1.4.1_amd64.deb` for the appropriate architecture. Schedule the service restarts, then run `sitepilot doctor`, `sudo sitepilot list` and `sudo sitepilot verify example.com` and check externally.
- **From 1.3.0 to 1.4.0.** The installer adds logging only to routes matching the old generated configuration exactly. It preserves sites, aliases, versions, token and content. Manual changes are left intact. Refresh the browser, check consistency under **Maintenance**, visit the public URL and check logs a few seconds later.
- **Recovery.** Prefer a clean isolated Ubuntu instance with a compatible version. Stop both services, inspect the archive and restore `etc/sitepilot` and `var/lib/sitepilot` together from a trusted backup. Save any current data before overwriting. Verify root ownership and mode 0600 for the token and sitepilot ownership of site directories. Start Caddy, then the panel. Verify each site and rotate the old token.
- **Uninstall.** `sudo apt remove sitepilot` stops hosted sites while keeping data and the token. `sudo apt purge sitepilot` also removes the token, CLI language and port settings. Websites and certificates remain in `/var/lib/sitepilot`. Reinstallation reads retained routes. Review which sites should return.

## Development and testing

The main branch contains source and screenshots. `packages/v1.4.1` holds distributable files. The Go service uses the standard library and [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 for local HTML references. Web assets and languages are embedded. Building requires Go 1.26+, Python 3 and network access. The script checks Caddy archive SHA-256 for each architecture. This build used Go 1.27.5. Packages include third-party licenses.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

Install Python dependencies in a virtual environment on a development machine. `build.py` builds both debs. `guide.py` generates the guide, preview, calculator and checksums. Browser tests expect `python` on PATH. Set `CHROME_PATH` to use an existing Chrome installation.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**Optional offline reader.** From the repository root, run `python3 -m pip install markdown-it-py beautifulsoup4` and then `python3 docs/reader/build.py`. Open `dist/SitePilot-README.html` in a browser to switch between ten languages and read both guides with embedded screenshots offline. Package downloads and external links need a connection. After browser setup, run `python tests/readme_browser.py` to test the reader.

| Source | Responsibility |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | Local API, concurrency, site state and configuration |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | File checks, application detection and site verification |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | Release sizes, asset analysis, capacity, Linux resources and quotas |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | Page replacements, history, configuration checks and backups |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | Sampling, authenticated queries, graphs and log filters |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Caddy logs, counters, restarts, rotation and terminal reporting |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | Commands, operations, menus, token rotation and languages |
| [web](../../web), [locales](../../locales) | Panel, calculator and ten languages |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | systemd units, installation and dual-architecture builds |
| [Tests](../../tests), [measurements](../benchmarks.md) | Ubuntu installation, upgrades, browsers, CLI, routing and capacity |

**Use disposable VMs only.** `tests/ubuntu.py` changes sites and restarts services. `tests/cli_ubuntu.py` and `tests/rotate_live.py` rotate tokens. `tests/upgrade.py` installs upgrades. `tests/capacity.py` creates many sites. `tests/monitor_guest.py` and `tests/rotation_guest.py` generate controlled traffic and restart the panel. `tests/tunnel.py` can publish sites and run checks. Set `SITEPILOT_DISPOSABLE=yes` only in an empty throwaway environment. Never run these tests in production.

The [manual configuration example](../../examples/i18n/README.en.md) illustrates Caddy routing. Avoid running a second Caddy on the same ports on a SitePilot server.
