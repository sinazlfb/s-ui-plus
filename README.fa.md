<div align="center">

🌍 **[English](README.md)** · **فارسی** · ✨ **[صفحه وب فارسی با فونت وزیر](https://sinazlfb.github.io/s-ui-plus/fa/)**

</div>

<div dir="rtl" align="right" lang="fa">

# S-UI Plus

**فورک شخصی‌سازی‌شده S-UI — مدیریت چند سرور، پشتیبان‌گیری و بازگردانی نودها، اشتراک تجمیعی، رابط کاربری فشرده Tailwind و ترتیب دلخواه اینبندها با درگ اند دراپ، ساخته‌شده روی SagerNet/Sing-Box.**

[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)
[![Based on S-UI](https://img.shields.io/badge/based%20on-S--UI%20v1.7.2-blue)](https://github.com/alireza0/s-ui)
[![Fork](https://img.shields.io/badge/github-sinazlfb%2Fs--ui--plus-lightgrey)](https://github.com/sinazlfb/s-ui-plus)

> ✨ **نسخه وب این صفحه با فونت وزیر و طراحی راست‌چین:** [sinazlfb.github.io/s-ui-plus/fa](https://sinazlfb.github.io/s-ui-plus/fa/)

> **سلب مسئولیت:** این پروژه فقط برای یادگیری و ارتباطات شخصی است؛ لطفاً از آن برای مقاصد غیرقانونی یا محیط production استفاده نکنید.

> **اعتبار و مجوز:** S-UI Plus یک فورک از [S-UI](https://github.com/alireza0/s-ui) ساخته [alireza0](https://github.com/alireza0) است که خودش روی [SagerNet/sing-box](https://github.com/SagerNet/sing-box) بنا شده. همه امکانات و اعتبار پروژه اصلی حفظ شده و این پروژه تحت مجوز [GPLv3](LICENSE) منتشر می‌شود. این فورک در **[sinazlfb/s-ui-plus](https://github.com/sinazlfb/s-ui-plus)** نگهداری می‌شود.

## S-UI Plus چیست؟

S-UI Plus همه امکانات S-UI را حفظ کرده و قابلیت‌های موردنیاز این استقرار را به آن اضافه می‌کند. پایه آن **S-UI نسخه v1.7.2** است و مقدار `config/name = s-ui` را نگه می‌دارد تا دیتابیس‌ها و کانفیگ‌های موجود S-UI سازگار بمانند و فورک بتواند با نسخه‌های upstream همگام شود. نسخه انتشار فورک در `config/version` نگهداری می‌شود (`1.7.2.2` برای این انتشار S-UI Plus روی پایه upstream نسخه `1.7.2`) تا بررسی بروزرسانی و آپدیت داخل پنل با Releaseهای همین مخزن مقایسه شوند. پوشه `frontend/` حالا بخشی از همین مخزن است و نیازی به submodule جداگانه ندارد؛ کلون مخزن برای ساخت پنل کافی است.

## تصاویر

تصاویر محیط رابط کاربری فشرده S-UI Plus (تم روشن، فارسی و انگلیسی):

| داشبورد (فارسی) | داشبورد (انگلیسی) |
| --- | --- |
| ![داشبورد فارسی](media/dashboard-persian-light.jpg) | ![Dashboard in English](media/dashboard-english-light.jpg) |

| نودها (فارسی) | نودها (انگلیسی) |
| --- | --- |
| ![صفحه نودها فارسی](media/nodes-persian-light.jpg) | ![Nodes page in English](media/nodes-english-light.jpg) |

## نصب سریع

روی لینوکس یا مک کافی است دستور زیر را اجرا کنید؛ اسکریپت آخرین Release همین فورک را نصب می‌کند:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/main/install.sh)
```

### زبان نصب‌کننده

نصب‌کننده به همان شش زبان پنل در دسترس است: `en` (پیش‌فرض)، `fa`، `ru`، `vi`، `zhcn` و `zhtw`. زبان را با متغیر `SUI_LANG` انتخاب کنید (اگر تنظیم نشود از `$LANG` سیستم استفاده می‌شود):

```bash
SUI_LANG=fa bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/main/install.sh)
```

### Alpine Linux

روی Alpine به‌جای `apt`/systemd از `apk` و OpenRC استفاده می‌شود. اسکریپت نصب Alpine را خودکار تشخیص می‌دهد؛ ابتدا `bash` را نصب کنید:

```bash
apk add bash
bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/main/install.sh)
```

مدیریت سرویس با OpenRC: `rc-service s-ui start|stop|restart` و `rc-update add s-ui default`.

### Windows

1. آخرین نسخه Windows را از [GitHub Releases](https://github.com/sinazlfb/s-ui-plus/releases/latest) دانلود کنید.
2. فایل ZIP را استخراج کنید.
3. فایل `install-windows.bat` را به‌عنوان Administrator اجرا کنید.
4. مراحل نصب را دنبال کنید.

### Docker

ساخت ایمیج اختصاصی از همین مخزن:

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus
docker build -t s-ui-plus .

docker run -itd \
    -p 2095:2095 -p 2096:2096 -p 443:443 -p 80:80 \
    -v $PWD/db/:/app/db/ \
    -v $PWD/cert/:/root/cert/ \
    --name s-ui --restart=unless-stopped \
    s-ui-plus
```

یا با Docker Compose (فایل `docker-compose.yml` همین مخزن را build می‌کند):

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus
docker compose up -d --build
```

### نصب نسخه قدیمی

برای نصب نسخه دلخواه، نسخه را به انتهای دستور اضافه کنید؛ مثلاً نسخه `v1.7.2.2`:

```bash
VERSION=v1.7.2.2 && bash <(curl -Ls https://raw.githubusercontent.com/sinazlfb/s-ui-plus/$VERSION/install.sh) $VERSION
```

### اطلاعات ورود پیش‌فرض

| مورد | مقدار |
| --- | --- |
| پورت پنل | `2095` |
| مسیر پنل | `/app/` |
| پورت اشتراک | `2096` |
| مسیر اشتراک | `/sub/` |
| نام کاربری / رمز عبور | `admin` (پس از اولین ورود تغییر دهید) |

## امکانات اضافه‌شده S-UI Plus

### مدیریت نودها

- افزودن سرورهای دیگر S-UI از صفحه **Nodes** با API توکن (`/apiv2`): نام، منطقه، scheme، آدرس، پورت، basePath، توکن، تأیید TLS (`verify`، پین اثرانگشت گواهی، `skip` یا mutual TLS) و دسترسی اختیاری به شبکه خصوصی.
- مشاهده وضعیت آنلاین، پینگ، CPU، RAM و تعداد کاربران هر نود، تست اتصال، همگام‌سازی اینبندها و کلاینت‌ها و نمایش/عدم نمایش آدرس‌ها.
- ساخت و ویرایش اینبند، کلاینت و قالب TLS روی نود از داخل پنل اصلی؛ داده نود از طریق API توکن پروکسی می‌شود.
- لینک‌های اشتراک کاربرانی که روی چند سرور وجود دارند از همه نودهای فعال جمع‌آوری می‌شود.

### پشتیبان‌گیری و بازگردانی نودها

- دریافت بکاپ دیتابیس هر نود یا ZIP همه نودها از بخش **Backup → Node backups**.
- بازگردانی بکاپ S-UI روی یک نود از داخل پنل؛ بکاپ به‌عنوان دیتابیس SQLite اعتبارسنجی می‌شود، توکن API نود داخل آن نوشته می‌شود و در صورت تمایل آدرس پنل/اشتراک قبلی با آدرس جدید جایگزین می‌شود.

### اشتراک تجمیعی

- یک لینک اشتراک برای هر کاربر شامل اینبندهای فعال این سرور و همه نودهایی که کاربر روی آن‌ها وجود دارد.
- ترافیک نمایش‌داده‌شده در صفحه اشتراک، هدرهای اشتراک و اطلاعات لینک‌ها مجموع ترافیک کاربر روی این سرور و همه نودهاست.
- لینک‌های خارجی فقط یک بار در سرورها ارائه می‌شوند.

### ترتیب اینبندها با درگ اند دراپ

- جابه‌جایی اینبندها با کشیدن و رها کردن (یا دکمه‌های بالا/پایین) در صفحه **Inbounds**.
- اینبندهای هر سرور جداگانه مرتب می‌شوند و ترتیب اینبندهای نود از طریق API روی خود نود ذخیره می‌شود.
- ترتیب ذخیره‌شده در لینک‌های محلی کلاینت‌ها، خروجی JSON سینگ‌باکس، کانفیگ‌های Clash و صفحه اشتراک کلاینت‌ها اعمال می‌شود.
- اینبندهای جدید در انتهای لیست قرار می‌گیرند و اینبندهای قبلی تا قبل از مرتب‌سازی، ترتیب id قبلی خود را نگه می‌دارند.

### صفحه اشتراک

- صفحه HTML داخلی اشتراک با تغییر زبان فارسی/انگلیسی و تم روشن/تاریک (ذخیره‌شده برای هر کاربر).
- تولید QR Code، کپی هر کانفیگ و تب وضعیت/پینگ سرورها.

### رابط کاربری فشرده

- بازطراحی کامل چیدمان پنل و مودال‌ها با کامپوننت‌های فشرده Tailwind CSS؛ Vuetify فقط جای لازم استفاده می‌شود.
- تم روشن/تاریک، چیدمان موبایل، اعداد فارسی، تاریخ شمسی و برندینگ **S-UI Plus** در سایدبار، عنوان صفحه، manifest و دیالوگ‌های بروزرسانی.

### مسیریابی، DNS و پروتکل‌ها

- فعال/غیرفعال کردن قوانین مسیریابی و DNS بدون حذف آن‌ها و حفظ ترتیب؛ قوانین غیرفعال از کانفیگ ساخته‌شده حذف می‌شوند.
- فرم‌های قوانین با گزینه‌های TLS (`tls_fragment`، `tls_fragment_fallback_delay`، `tls_record_fragment`، `tls_spoof`، `tls_spoof_method`) و گزینه‌های Resolve (`timeout`، `rewrite_ttl`، `client_subnet`، `disable_cache`، `disable_optimistic_cache`).
- DNS: کش خوش‌بینانه، timeout پاسخ قدیمی، timeout کوئری و هشدار تداخل؛ فیلدهای endpoint برای tailscale/OpenConnect/OpenVPN.
- قوانین DNS: نوع کوئری، شبکه و شرط‌های حالت clash.
- Hysteria/Hysteria2: پروفایل BBR، پاروتینگ اثرانگشت Chrome و حداکثر hop interval با بررسی تداخل.
- Tailscale: advertise tags، پورت listen، محدودیت SSH، پوشه Taildrop و هشدار تداخل exit-node.
- ویرایشگر JSON در فرم‌های اینبند، اوباند، endpoint، سرویس، DNS و قوانین مسیریابی.
- شامل تغییرات upstream نسخه `v1.7.2`: هسته sing-box نسخه `v1.14.12` و بروزرسانی وابستگی‌ها، رفع آسیب‌پذیری Hysteria2 file masquerade در بازگردانی دیتابیس، هشدار تداخل گزینه‌های UDP در TUIC، اصلاح ترجمه‌ها و امکانات `v1.7.1` و اصلاحات `main`.

## راهنمای سریع نودها

1. روی سرور نود، در پنل از بخش **Admins → API Tokens** یک توکن API بسازید.
2. در پنل اصلی به **Nodes → Add Node** بروید و scheme، آدرس، پورت، basePath و توکن را وارد کنید. برای HTTPS یکی از حالت‌های تأیید TLS (`verify`، `pin` یا `mtls`) را انتخاب کنید؛ گزینه «allow private» را فقط برای آدرس خصوصی/loopback فعال کنید.
3. ذخیره کنید و تست اتصال را اجرا کنید؛ کارت نود وضعیت، پینگ، CPU/RAM و کاربران را نمایش می‌دهد.
4. هنگام ساخت اینبند (یا ویرایش اینبند نود از صفحه Inbounds) نود را از انتخاب‌گر انتخاب کنید. کلاینت‌های هم‌نام روی چند سرور با یک لینک اشتراک ادغام می‌شوند و ترافیک آن‌ها تجمیع می‌شود.
5. در **Backup → Node backups** بکاپ یک نود یا همه نودها را به صورت ZIP دریافت کنید و با **Restore node backup** بکاپ را روی نود بازگردانی کنید.

## ساخت از سورس

پیش‌نیازها:

- **Go 1.27.5** (مطابق `go.mod`)
- **Node.js + npm** برای فرانت‌اند
- یک کامپایلر C (`gcc`/`clang`) برای بیلد CGO سینگ‌باکس

```bash
git clone https://github.com/sinazlfb/s-ui-plus.git
cd s-ui-plus

# ساخت فرانت‌اند، کپی به web/html/ و ساخت ./sui
./build.sh

# اجرا
./sui
```

ساخت دستی فرانت‌اند و بک‌اند:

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

بررسی‌های فرانت‌اند:

```bash
cd frontend
npm run test        # vitest
npm run lint        # eslint
npm run build       # vue-tsc + vite build
```

تست‌های بک‌اند:

```bash
. ./build-tags.sh
go test -tags "$(tags_for test)" -ldflags "$(ldflags_for test)" ./...
```

جزئیات بیشتر توسعه در [CONTRIBUTING.md](CONTRIBUTING.md) آمده است.

## بروزرسانی از این فورک

اعلان نسخه جدید و بروزرسانی داخل پنل به **همین فورک** (`https://github.com/sinazlfb/s-ui-plus`) وصل هستند، نه به S-UI اصلی:

- **اعلان بروزرسانی:** پنل در زمان بارگذاری `api/checkUpdate` را صدا می‌زند؛ بک‌اند (`service/update.go`) آخرین Release مخزن `sinazlfb/s-ui-plus` را از GitHub می‌گیرد و تگ آن را با `config/version` مقایسه می‌کند. با انتشار نسخه جدید، نشان «بروزرسانی موجود است» در صفحه خانه نمایش داده می‌شود و دیالوگ بروزرسانی به صفحه Release همین فورک لینک می‌دهد.
- **بروزرسانی داخل پنل:** در نصب‌های systemd دکمه Update (`service/upgrade.go`) فایل `s-ui-linux-<arch>.tar.gz` و `SHA256SUMS` را از `https://github.com/sinazlfb/s-ui-plus/releases/download/<tag>/` دانلود می‌کند، checksum و نسخه باینری را بررسی می‌کند و باینری را جایگزین و پنل را ری‌استارت می‌کند.
- **نصب‌کننده و CLI:** فایل‌های `install.sh` و `s-ui.sh` هم آخرین Release و اسکریپت‌ها را از همین فورک دریافت می‌کنند.

### انتشار نسخه جدید

1. مقدار `config/version` را به یک نسخه عددی نقطه‌دار بزرگ‌تر افزایش دهید، مثلاً `1.7.2.2` (تگ‌ها باید با `^v?[0-9]+(\.[0-9]+)*$` مطابقت داشته باشند).
2. تغییرات را روی `main` کامیت و پوش کنید.
3. تگ هم‌نام نسخه با پیشوند `v` بسازید (یا Release گیت‌هاب روی آن تگ منتشر کنید):

   ```bash
   git tag v1.7.2.2
   git push origin v1.7.2.2
   ```

4. ورک‌فلو **Release S-UI Plus** (`.github/workflows/release.yml`) آرشیوهای لینوکس و ویندوز را می‌سازد، `SHA256SUMS` را تولید می‌کند، تطابق تگ با `config/version` را بررسی می‌کند و Release را به‌عنوان آخرین نسخه منتشر می‌کند.

## مستندات

راهنماهای نصب، اینبندها، مسیریابی، اشتراک و امنیت (مستندات upstream S-UI، قابل استفاده برای پایه S-UI): **[docs.alireza0.dev](https://docs.alireza0.dev/fa/docs/s-ui/)** | [English](https://docs.alireza0.dev/docs/s-ui/)

مرجع جزئیات در [ویکی S-UI](https://github.com/alireza0/s-ui/wiki) در دسترس است:

| صفحه | محتوا |
| --- | --- |
| [Subscription Service](https://github.com/alireza0/s-ui/wiki/Subscription-Service) | آدرس‌های اشتراک، سه فرمت خروجی و هدرهای پاسخ |
| [Subscription JSON Template](https://github.com/alireza0/s-ui/wiki/Subscription-JSON-Template) | ساختار و کلیدهای پشتیبانی‌شده قالب JSON سینگ‌باکس |
| [Subscription Clash Template](https://github.com/alireza0/s-ui/wiki/Subscription-Clash-Template) | قالب Clash.Meta، گروه‌های پروکسی و فیلترها |
| [API Documentation](https://github.com/alireza0/s-ui/wiki/API-Documentation) | REST API با احراز هویت توکن (`/apiv2`) |
| [Configuration Objects](https://github.com/alireza0/s-ui/wiki/Configuration-Objects) | شکل آبجکت‌های خوانده/نوشته‌شده از طریق API |
| [Settings Reference](https://github.com/alireza0/s-ui/wiki/Settings-Reference) | همه تنظیمات پنل و مقادیر پیش‌فرض |

## زبان‌ها

- انگلیسی
- فارسی
- روسی
- ویتنامی
- چینی (ساده‌شده)
- چینی (سنتی)
- صفحه اشتراک: فارسی / انگلیسی (قابل انتخاب برای هر کاربر)

## پروتکل‌های پشتیبانی‌شده

- پروتکل‌های عمومی: Mixed، SOCKS، HTTP، HTTPS، Direct، Redirect، TProxy
- مبتنی بر V2Ray: VLESS، VMess، Trojan، Shadowsocks
- سایر پروتکل‌ها: ShadowTLS، Hysteria، Hysteria2، Naive، TUIC، AnyTLS، SSH، Tor، Snell، Cloudflared، Tailscale، OpenConnect، OpenVPN
- پشتیبانی از پروتکل‌های XTLS
- رابط پیشرفته مسیریابی ترافیک شامل PROXY Protocol، External، Transparent Proxy، گواهی SSL و پورت
- رابط پیشرفته تنظیم اینبند و اوباند
- سقف ترافیک و تاریخ انقضای کلاینت‌ها
- نمایش کلاینت‌های آنلاین، اینبندها و اوباندها با آمار ترافیک و وضعیت سیستم
- سرویس اشتراک با امکان افزودن لینک‌ها و اشتراک‌های خارجی
- HTTPS برای دسترسی امن به پنل وب و سرویس اشتراک
- تم روشن/تاریک

## متغیرهای محیطی

<details>
<summary>برای مشاهده جزئیات کلیک کنید</summary>

| متغیر | نوع | پیش‌فرض |
| --- | --- | --- |
| `SUI_LOG_LEVEL` | `"debug"` \| `"info"` \| `"warn"` \| `"error"` | `"info"` |
| `SUI_DEBUG` | `boolean` | `false` |
| `SUI_BIN_FOLDER` | `string` | `"bin"` |
| `SUI_DB_FOLDER` | `string` | `"db"` |
| `SINGBOX_API` | `string` | - |

</details>

## حذف نصب

### systemd

```sh
sudo -i

systemctl disable s-ui  --now

rm -f /etc/systemd/system/sing-box.service
systemctl daemon-reload

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
```

### Alpine (OpenRC)

```sh
rc-service s-ui stop
rc-update del s-ui default
rm -f /etc/init.d/s-ui

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
```

## پروژه‌های شخص ثالث

پروژه‌های جامعه S-UI (از upstream)؛ وابستگی رسمی به S-UI Plus یا S-UI ندارند:

- [itning/reset-s-ui-traffic](https://github.com/itning/reset-s-ui-traffic) — ریست دوره‌ای ترافیک همه کاربران
- [zqh2333/s-ui-traffic-reset](https://github.com/zqh2333/s-ui-traffic-reset) — ابزار ریست ترافیک
- [Sownix21/SUI-Bot](https://github.com/Sownix21/SUI-Bot) — ربات تلگرام
- [Android App](https://github.com/Sownix21/SUI-Node) — کنترلر چند پنل

## اعتبارها

- [alireza0/s-ui](https://github.com/alireza0/s-ui) — پنل اصلی S-UI و فرانت‌اند آن
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box) — هسته استفاده‌شده در پنل
- همه مشارکت‌کنندگان پروژه upstream

اگر پروژه اصلی برایتان مفید بود، می‌توانید از نویسنده آن از طریق لینک‌های مخزن upstream حمایت کنید.

</div>
