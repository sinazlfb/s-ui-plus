# S-UI Plus

**A personalized fork of S-UI — multi-node management, node backup & restore, aggregated subscriptions, and a compact Tailwind UI, built on SagerNet/Sing-Box.**

[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)
[![Based on S-UI](https://img.shields.io/badge/based%20on-S--UI%20v1.7.1-blue)](https://github.com/alireza0/s-ui)
[![Fork](https://img.shields.io/badge/github-sinazlfb%2Fs--ui--plus-lightgrey)](https://github.com/sinazlfb/s-ui-plus)

> **Disclaimer:** This project is only for personal learning and communication, please do not use it for illegal purposes, please do not use it in a production environment.

> **Credit & license:** S-UI Plus is a fork of [S-UI](https://github.com/alireza0/s-ui) by [alireza0](https://github.com/alireza0), itself built on [SagerNet/sing-box](https://github.com/SagerNet/sing-box). All upstream features and credit remain; the project is released under the [GPLv3](LICENSE). This fork is maintained at **[sinazlfb/s-ui-plus](https://github.com/sinazlfb/s-ui-plus)**.

## معرفی کوتاه (فارسی)

**S-UI Plus** یک فورک شخصی‌سازی‌شده از پنل **S-UI** است که روی نسخه پایه `v1.7.1` ساخته شده و امکانات زیر را به آن اضافه می‌کند:

- **مدیریت چند سرور (Nodes):** اتصال سرورهای دیگر S-UI از طریق API توکن، مشاهده وضعیت آنلاین/آفلاین و منابع (CPU، RAM، پینگ)، ساخت و ویرایش inbound و client روی نودها، و مدیریت TLS آن‌ها.
- **پشتیبان‌گیری و بازگردانی نودها:** دریافت بکاپ دیتابیس هر نود یا همه نودها به صورت ZIP و بازگردانی بکاپ روی یک سرور جدید با به‌روزرسانی خودکار آدرس/پورت/basePath و تزریق توکن API.
- **اشتراک تجمیعی (Aggregated Subscription):** یک لینک اشتراک برای هر کاربر که کانفیگ‌های سرور اصلی و همه نودهایی که کاربر روی آن‌ها وجود دارد را یکجا ارائه می‌دهد؛ ترافیک نمایش‌داده‌شده مجموع ترافیک سرور اصلی و نودهاست.
- **صفحه اشتراک شخصی‌سازی‌شده:** صفحه وب اشتراک با دو زبان فارسی/انگلیسی و تم روشن/تاریک (ذخیره‌شده برای هر کاربر)، QR Code و نمایش وضعیت سرورها.
- **رابط کاربری فشرده بازطراحی‌شده:** پنل با Tailwind CSS بازطراحی شده (مودال‌های فشرده، فرم‌های جمع‌وجور، تم روشن/تاریک، اعداد فارسی و تاریخ شمسی) و برندینگ آن به S-UI Plus تغییر کرده است.
- **بهبود قوانین مسیریابی و DNS:** فعال/غیرفعال کردن قوانین بدون حذف آن‌ها، حفظ ترتیب، و پشتیبانی از گزینه‌های جدید sing-box (TLS Fragment/Spoof، Resolve، Optimistic DNS Cache، BBR و Hop Interval در Hysteria2، SSH/Taildrop در Tailscale و ویرایشگر JSON در فرم‌ها).
- **فرانت‌اند داخل مخزن:** پوشه `frontend/` حالا بخشی از همین مخزن است و نیازی به submodule جداگانه ندارد.
- **بروزرسانی از همین فورک:** اعلان نسخه جدید و نصب آپدیت از Releaseهای همین مخزن (`sinazlfb/s-ui-plus`) انجام می‌شود، نه مخزن اصلی S-UI.

ساخت از سورس:

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus
./build.sh
./sui
```

## What is S-UI Plus?

S-UI Plus keeps the full S-UI feature set and adds the features this deployment needs. It is based on **S-UI v1.7.1** and keeps `config/name = s-ui` so that existing S-UI databases and configs stay compatible and the fork can be synced with upstream releases. The fork's release version is tracked in `config/version` (`1.7.1.1` for this first S-UI Plus release on top of upstream `1.7.1`) so update checks and in-panel upgrades compare against this fork's GitHub releases. The frontend is stored directly in `frontend/` (no git submodule), so cloning this repository gives you everything needed to build the panel.

## S-UI Plus additions

### Nodes management
- Add other servers running S-UI from the **Nodes** page using their token API (`/apiv2`): name, region, scheme, address, port, base path, token, TLS verification (`verify`, certificate fingerprint pin, `skip`, or mutual TLS) and optional private-network access.
- See each node's online state, latency, CPU, memory and user count, test the connection, sync inbounds and clients, and show/hide addresses.
- Create and edit inbounds, clients and TLS templates on a node from the main panel; node data is proxied through the token API.
- Subscription links of users that exist on multiple servers are collected from every enabled node.

### Node backup and restore
- Download a database backup from each node, or a ZIP of all node backups, from **Backup → Node backups**.
- Restore an S-UI backup onto a node from the panel. The backup is validated as a SQLite database, the node's token API credentials are written into it so the panel keeps access after the restore, and the old panel/subscription address can optionally be replaced with the new address before the node is restarted.

### Aggregated subscriptions
- One subscription link per user serves this server's enabled inbounds plus the enabled inbounds of every node the user lives on.
- Traffic reported on the subscription page, subscription headers, and link info is the sum of the user's traffic on this server and all nodes.
- External links are served once across servers.

### Subscription page
- Built-in HTML subscription page with Persian/English language switch and light/dark theme toggle, remembered per subscription user.
- QR code generation, per-config copy actions, and a server status/ping tab.

### Compact UI redesign
- The whole panel layout and modals were redesigned with compact Tailwind CSS components while keeping Vuetify only where it is still used.
- Light/dark theme, responsive mobile layout, Persian digits and Persian calendar picker.
- Branding updated to **S-UI Plus** in the sidebar, page title, PWA manifest and update dialogs.

### Routing, DNS and protocol updates
- Route rules and DNS rules can be enabled/disabled individually while keeping their position; disabled rules are left out of the generated sing-box config.
- Updated rule forms for TLS options (`tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`) and DNS resolve options (`timeout`, `rewrite_ttl`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`).
- DNS page: optimistic cache, stale answer timeout, query timeout and conflict warnings; tailscale/OpenConnect/OpenVPN endpoint fields.
- DNS rules: query type, network and clash mode conditions.
- Hysteria/Hysteria2: BBR profile, Chrome fingerprint parroting toggle and max hop interval with conflict checks.
- Tailscale: advertise tags, listen port, SSH server restrictions, Taildrop directory and exit-node conflict warning, plus separate advertise exit-node option.
- JSON editor available in object forms (inbounds, outbounds, endpoints, services, DNS servers, DNS rules and route rules).
- Includes the upstream `v1.7.1` features and the upstream `main` fixes ported into the custom UI (Hysteria2 `hop_interval_max` output fix, JSON numeric fixes, upstream rule tests).

## Quick Overview

| Features                                    |      Enabled       |
| ------------------------------------------- | :----------------: |
| Multi-Protocol                              | :heavy_check_mark: |
| Multi-Language                              | :heavy_check_mark: |
| Multi-Client/Inbound                        | :heavy_check_mark: |
| Advanced Traffic Routing Interface          | :heavy_check_mark: |
| Client & Traffic & System Status            | :heavy_check_mark: |
| Subscription Link (link/json/clash + info)  | :heavy_check_mark: |
| Dark/Light Theme                            | :heavy_check_mark: |
| API Interface                               | :heavy_check_mark: |
| Multi-node management & node status         | :heavy_check_mark: |
| Node backup & restore to a new server       | :heavy_check_mark: |
| Aggregated subscription links & traffic     | :heavy_check_mark: |
| Localized subscription page (fa/en + theme) | :heavy_check_mark: |

## Supported Platforms

| Platform | Architecture | Status |
|----------|--------------|---------|
| Linux    | amd64, arm64, armv7, armv6, armv5, 386, s390x | ✅ Supported |
| Windows  | amd64, 386, arm64 | ✅ Supported |
| macOS    | amd64, arm64 | 🚧 Experimental |

## Build from source

Requirements:

- **Go 1.27.5** (matches `go.mod`)
- **Node.js + npm** for the frontend (the Docker build uses Node 26)
- A C compiler (`gcc`/`clang`) for CGO builds of sing-box

Clone and build:

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus

# Builds frontend, copies it to web/html/, then builds ./sui
./build.sh

# Run
./sui
```

Or build the frontend and backend manually:

```bash
cd frontend
npm ci
npm run build
cd ..

mkdir -p web/html
rm -fr web/html/*
cp -R frontend/dist/* web/html/

. ./build-tags.sh
go build -tags "$(tags_for dev)" -ldflags "$(ldflags_for dev)" -o sui main.go
./sui
```

`./runSUI.sh` builds and runs with debug logging and the local `db/` folder. Build tags and linker flags live in `build-tags.sh` and are required for a full protocol build.

Frontend checks used during development:

```bash
cd frontend
npm run test        # vitest
npm run lint        # eslint
npm run build       # vue-tsc + vite build
```

Backend tests (with the release/test build tags):

```bash
. ./build-tags.sh
go test -tags "$(tags_for test)" -ldflags "$(ldflags_for test)" ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for more development details.

## Docker

Build your own image from this repository (the Dockerfile builds the vendored frontend):

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus
docker build -t s-ui-plus .
```

Or with Docker Compose (the included `docker-compose.yml` builds this repository):

```bash
docker compose up -d --build
```

## Using Nodes (quick guide)

1. On the node server, create an API token in the panel under **Admins → API Tokens**.
2. On the main panel, open **Nodes → Add Node** and fill in the node's scheme, address, port, base path and that token. For HTTPS nodes choose TLS verification (`verify`, `pin` or `mtls`); enable "allow private" only if the node is on a private/loopback address.
3. Save and run the connection test. The node card shows status, latency, CPU/RAM and users.
4. Use the node selector when creating an inbound (or edit a node's inbound from the Inbounds page) to manage that node through the main panel. Clients that exist on both servers with the same subscription name are merged into one subscription link, and traffic is summed across servers.
5. In **Backup → Node backups**, download a node's database backup or all node backups as ZIP. Use **Restore node backup** to restore an uploaded backup onto a node; the restore form can update the node's address fields and write the panel's token into the backup before restarting the node.

## Default Installation Information

- Panel Port: `2095`
- Panel Path: `/app/`
- Subscription Port: `2096`
- Subscription Path: `/sub/`
- User/Password: `admin` (change it after the first login)

## Install & Upgrade

Releases for S-UI Plus are published under this fork, and the installer downloads them from here:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/main/install.sh)
```

Installer language can be chosen with `SUI_LANG` (`en`, `fa`, `ru`, `vi`, `zhcn`, `zhtw`):

```bash
SUI_LANG=fa bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/main/install.sh)
```

> The panel's update check and `s-ui update` in this fork point to `sinazlfb/s-ui-plus` releases (see `service/update.go` and `service/upgrade.go`). Upstream's [installation documentation](https://docs.alireza0.dev/docs/s-ui/) remains useful for S-UI concepts that this fork keeps.

## Updates from this fork

Version notifications and updates are wired to **this fork** (`https://github.com/sinazlfb/s-ui-plus`), not to upstream S-UI:

- **Update notification:** the panel calls `api/checkUpdate` on load (`frontend/src/store/modules/data.ts`); the backend (`service/update.go`) asks `https://api.github.com/repos/sinazlfb/s-ui-plus/releases/latest` and compares that tag with `config/version`. When a newer release is published here, the home page shows the "update available" badge and the Update dialog links to the fork's release page.
- **In-panel update:** on systemd installations the Update button (`service/upgrade.go`) downloads `s-ui-linux-<arch>.tar.gz` and `SHA256SUMS` from `https://github.com/sinazlfb/s-ui-plus/releases/download/<tag>/`, verifies the checksum and binary version, replaces the binary and restarts the panel. Docker and manual installations show the corresponding commands (`docker compose pull && docker compose up -d` or `s-ui update`).
- **Installer and CLI:** `install.sh` and `s-ui.sh` resolve the latest release and download archives/scripts from this fork as well.

### Publishing a new version

1. Bump `config/version` to a dotted numeric version greater than the previous one, e.g. `1.7.1.2` (tags must match `^v?[0-9]+(\.[0-9]+)*$`; no `-beta` or `+` suffix).
2. Commit and push `main`.
3. Create and push a tag matching the version with a `v` prefix (or publish a GitHub Release on that tag):

   ```bash
   git tag v1.7.1.2
   git push origin v1.7.1.2
   ```

4. The **Release S-UI Plus** workflow (`.github/workflows/release.yml`) builds the Linux and Windows archives, generates `SHA256SUMS`, verifies that the tag matches `config/version`, and publishes the release as the latest release under this fork. The update badge and in-panel upgrade then pick it up automatically. If a tag push does not start the workflow, run **Actions → Release S-UI Plus → Run workflow** and choose the release tag `vX.Y.Z` as the ref (a manual run from `main` builds but does not publish).

## Documentation

Guides for installation, inbounds, routing, subscription and security (upstream S-UI docs, applicable to the S-UI base): **[docs.alireza0.dev](https://docs.alireza0.dev/docs/s-ui/)** | [فارسی](https://docs.alireza0.dev/fa/docs/s-ui/)

Detailed reference lives in the upstream [Wiki](https://github.com/alireza0/s-ui/wiki):

| Page | Contents |
|------|----------|
| [Subscription Service](https://github.com/alireza0/s-ui/wiki/Subscription-Service) | Subscription URLs, the three formats, response headers |
| [Subscription JSON Template](https://github.com/alireza0/s-ui/wiki/Subscription-JSON-Template) | Structure and supported keys of the sing-box subscription template |
| [Subscription Clash Template](https://github.com/alireza0/s-ui/wiki/Subscription-Clash-Template) | The Clash.Meta template, proxy groups and filters |
| [API Documentation](https://github.com/alireza0/s-ui/wiki/API-Documentation) | The token-authenticated REST API (`/apiv2`) |
| [Configuration Objects](https://github.com/alireza0/s-ui/wiki/Configuration-Objects) | Shape of the objects read and written through the API |
| [Settings Reference](https://github.com/alireza0/s-ui/wiki/Settings-Reference) | Every panel setting and its default |

## Languages

- English
- Farsi (فارسی)
- Vietnamese
- Chinese (Simplified)
- Chinese (Traditional)
- Russian
- Subscription page: English / Farsi (selectable per user)

## Features (inherited and extended from S-UI)

- Supported protocols:
  - General: Mixed, SOCKS, HTTP, HTTPS, Direct, Redirect, TProxy
  - V2Ray based: VLESS, VMess, Trojan, Shadowsocks
  - Other protocols: ShadowTLS, Hysteria, Hysteria2, Naive, TUIC, AnyTLS, SSH, Tor, Snell, Cloudflared, Tailscale, OpenConnect, OpenVPN
- Supports XTLS protocols
- An advanced interface for routing traffic, incorporating PROXY Protocol, External, and Transparent Proxy, SSL Certificate, and Port
- An advanced interface for inbound and outbound configuration
- Clients' traffic cap and expiration date
- Displays online clients, inbounds and outbounds with traffic statistics, and system status monitoring
- Subscription service with ability to add external links and subscription
- HTTPS for secure access to the web panel and subscription service (self-provided domain + SSL certificate)
- Dark/Light theme

## Environment Variables

<details>
  <summary>Click for details</summary>

### Usage

| Variable       |                      Type                      | Default       |
| -------------- | :--------------------------------------------: | :------------ |
| SUI_LOG_LEVEL  | `"debug"` \| `"info"` \| `"warn"` \| `"error"` | `"info"`      |
| SUI_DEBUG      |                   `boolean`                    | `false`       |
| SUI_BIN_FOLDER |                    `string`                    | `"bin"`       |
| SUI_DB_FOLDER  |                    `string`                    | `"db"`        |
| SINGBOX_API    |                    `string`                    | -             |

</details>

## SSL Certificate

<details>
  <summary>Click for details</summary>

### Certbot

```bash
snap install core; snap refresh core
snap install --classic certbot
ln -s /snap/bin/certbot /usr/bin/certbot

certbot certonly --standalone --register-unsafely-without-email --non-interactive --agree-tos -d <Your Domain Name>
```

</details>

## Third-party Projects

Community-made projects built around S-UI (from upstream). They are not affiliated with S-UI Plus or S-UI — use them at your own discretion:

- [itning/reset-s-ui-traffic](https://github.com/itning/reset-s-ui-traffic) — periodic traffic reset for all users
- [zqh2333/s-ui-traffic-reset](https://github.com/zqh2333/s-ui-traffic-reset) — traffic reset tool
- [Sownix21/SUI-Bot](https://github.com/Sownix21/SUI-Bot) - telegram bot
- [Android App](https://github.com/Sownix21/SUI-Node) - multi panel controller

## Credits

- [alireza0/s-ui](https://github.com/alireza0/s-ui) — the original S-UI panel and its frontend
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box) — the core used by the panel
- All contributors of the upstream project

If you find the upstream project useful, consider supporting its author via the links in the upstream repository.
