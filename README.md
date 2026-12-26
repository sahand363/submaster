# SubMaster

Many subscription links in, one link per user out.

SubMaster runs on your Iran server. It **reads** the subscription links of
your other panels (XRay One, 3x-ui / Sanaei, SixRay, Marzban, Hiddify, or
any standard base64 / plain-text subscription), lets you pick which configs
to keep, rewrites their address / port / SNI / Host / name, and serves one
merged subscription link to each SubMaster user.

It **never changes anything on the upstream panels** (sources): it only
sends GET requests to the subscription URLs you add.

**Nodes** (v0.4.0) are the one exception, and only when the node's own
admin pairs it: see below.

## Install

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/sahand363/submaster/main/install.sh)
```

The installer asks nothing. It downloads the release binary
(`submaster-linux-amd64` / `arm64`) with its SHA256 check, installs
`submaster.service`, picks a free random panel port, a separate free random
subscription port, two secret paths and a random login, prints them, and
opens the SSH menu. Running it again updates the binary and keeps every
setting. A given version: `bash <(curl -fsSL …/install.sh) v0.3.1`.

## SSH menu

Run `submaster` on the server:

| # | Option |
|---|--------|
| 1 | Show panel URL / login |
| 2 | Change username / password |
| 3 | Change panel port |
| 4 | Change panel secret path |
| 5 | Change subscription port / path |
| 6 | SSL certificate (Let's Encrypt, existing certbot/acme.sh cert, or own paths) |
| 7 | Server address used in links |
| 8 | Update SubMaster |
| 9 | Restart SubMaster |
| 10 | Status / logs |
| 11 | Uninstall SubMaster |

For a new Let's Encrypt certificate SubMaster answers the check itself. If
something else holds port 80 (nginx, another Xray, a panel, a docker
container) it uses nginx's webroot when possible, otherwise stops that
service for a few seconds and **always** starts it again. SSH is never
stopped. Certificates it issued are renewed automatically.

## Features

- **Sources**: name, flag (emoji or country code), enabled, own User-Agent
  (default `v2rayNG`, so Marzban/Hiddify answer with share links), fetch
  interval (default 10 min), optional fetch proxy (`http://`, `socks5://`) for
  when the Iran server cannot reach a foreign panel directly, optional "accept
  any TLS certificate". Base64 (standard / URL alphabet, padded or not,
  wrapped) and plain-text lists are accepted: vless, vmess, trojan, ss,
  hysteria2/hy2, tuic, wireguard, socks, http, and anything else is passed
  through. `subscription-userinfo` is read. The last good copy is kept on
  disk; when a fetch fails the cache keeps being served and the panel shows
  the error and the last success time. "Refresh now" button.
- **Configs**: per source, every config with name, protocol, transport,
  address:port. Include per config or select all / none. Each source has a
  **"New configs"** choice (in the source form and next to the configs
  list): *add automatically* (every config except the ones you turn off) or
  *don't add* (only the configs you pick). "Select none" switches the source
  to *don't add*, "Select all" back to *add automatically*. Configs keep a
  stable ID across refreshes and their choices (on/off, own name, country,
  override) follow them when the upstream link changes: matched by the same
  server, then protocol + credential + address + port + transport, then the
  same credential with a moved port or a rotated address, then the place in
  the feed, then the name without numbers (see `identity.go`).
- **Address override**: per source and per config (the config wins):
  address, port, SNI, Host, plus a name override and a "flag + source name"
  prefix. vmess is rewritten inside its base64 JSON; URL links only get
  their host/port (and the parameters you set) replaced, every other
  parameter stays byte for byte. When you move a config from a domain to
  another address and it had no SNI/Host, the old domain is written into
  `sni` / `host` so TLS and the Host header stay exactly as before.
- **Users**: name, random 28-character token, enabled, note, own profile
  title; all selected configs (also future ones) or chosen sources /
  configs. One link each: `http(s)://host:subport/<subpath>/<token>`
  (base64; `?format=plain` for plain text), with `profile-title`,
  `profile-update-interval` and `subscription-userinfo` ("sum of all its
  sources": upload/download/total summed, an unlimited source makes the sum
  unlimited, expire = earliest; or "from source X"; or none). Copy button
  and QR code. "New link" makes a new token.
- **Separate subscription port/path** (like 3x-ui). The subscription port
  answers nothing but `<subpath>/<token>`; everything else is a bare 404,
  and the panel lives on its own secret path.
- **Web panel**: login, dashboard (source status green/red, last fetch,
  config counts, users), Sources, Configs, Users, Settings; mobile friendly;
  English (default) and Persian with full RTL; themes from XRay One/SixRay;
  all assets embedded.
- **Data**: JSON in `/etc/submaster` (`panel.json`, `data.json`,
  `cache/`), written atomically, mode 0600. Settings → backup / restore
  (one JSON file).
- **Security**: bcrypt password, HttpOnly SameSite=Strict session cookie,
  CSRF header + Origin check on every change, login rate limit (5 tries / 5
  min per IP), strict CSP.

## Config names (v0.2.0)

Settings → **Config names**: one template for every config's name, with a
live preview over your real configs. Presets: `{flag} {country} | {proto}`,
`{flag} {country_fa} {n_fa}`, `{flag} {cc}-{n} · {source}`,
`{flag} {country} • {sec} {net}`, `{name}`.

| Placeholder | Value |
|---|---|
| `{flag}` `{country}` `{country_fa}` `{cc}` | the config's country: 🇩🇪, Germany, آلمان, DE |
| `{source}` | source name |
| `{name}` / `{orig}` | upstream name without flags and traffic / days, or exactly as sent |
| `{proto}` `{net}` `{sec}` | VLESS, WS, TLS … |
| `{n}` / `{n_fa}` | number: per country (always) or only for names that repeat |
| `{sep}` | the chosen separator (`\|` `•` `─` `-` `·`) |

Placeholders without a value disappear with their separator (no
`🇩🇪  |  | VLESS`), and empty `()` / `[]` are removed. Plus a prefix and a
suffix.

The country comes from: the config's own choice → the source's country
(always, or only when the name has none) → a flag emoji in the name → a
country / city name in English or Persian → an upper-case code (`DE`, `UK`,
`USA`; ambiguous ones such as `SS`, `WS`, `ID` are ignored).

Per source: global template, own template, or keep the source's names; a
searchable country picker; "show info lines" (the panel's fake
`0.0.0.0` remaining-traffic lines keep their text, or are left out of users'
subscriptions). A name typed for one config always wins. **No template =
exactly the v0.1.0 names**; nothing in `data.json` is rewritten on update.

## v0.3.1: selections that stay

Free / public subscriptions (Cloudflare-worker feeds and the like) change
their links on every fetch: a new clean IP, a random path, a remark with a
counter, a new order. Up to v0.3.0 a config's ID came from its address,
port and path, so each such fetch made "new" configs, and new configs were
included by default: after you turned everything off and picked 3–4, the
next refresh brought all of them back. v0.3.1 matches every fetch to the
configs SubMaster already knows (by server, fingerprint, rotated address,
place in the feed) so they keep their IDs and choices, and adds the "New
configs: don't add" choice. Data from v0.3.0 is read as it is (IDs, picks,
names, overrides stay); `includeNew` becomes the new choice. If a source
already had everything switched on again by the old behaviour, press
"Select none" once and pick your configs: from then on they stay.

## Nodes (v0.4.0)

A node is an XRay One panel (v1.1.0 or newer; SixRay later) that lets
SubMaster make clients on it.

1. SubMaster → **Nodes** → **Add node** → copy the pairing code.
2. XRay One → **Settings** → **SubMaster node** → paste the code, tick the
   inbounds SubMaster may use → **Save**.

The node connects **out** to SubMaster's subscription port (long poll,
every message signed with the node's key), so it does not matter how the
node itself is reached: middle servers, NAT, no open port. SubMaster never
dials a node.

A node only lets SubMaster see the inbounds its admin ticked and add,
change, pause or delete clients whose names start with `sm-` on them;
expiry and GB limits are enforced by the node. Turning the link off in
XRay One cuts it at once. **Test** on a node card makes `sm-test` (1 hour,
1 GB) on the inbounds you pick and shows its links.

### Users on nodes (v0.5.0)

In a user's form, tick inbounds of any nodes and set a **traffic limit**
(GB, all nodes together) and an **expiry date**. SubMaster keeps one client
for the user on each of those nodes (`sm-<6 hex>-<name>`), adds up their
traffic, and pauses them on every node when the limit is used up, the date
passes or the user is turned off. Each node also gets the expiry and a
limit of "what it counted + what is left", so it stops the user by itself
while SubMaster is down. Node links are kept, so the subscription still has
them while a node is offline. Node configs come first in the
subscription; configs from sources follow (e.g. as spares). The
subscription-userinfo then shows the user's own limit, usage and expiry.
Untick a node's inbounds (or delete the user) and the client is removed
from that node. A node's name, flag and country (Nodes → Edit) are used
for config names like a source's.


### Telegram bot (v0.6.0)

Settings → Telegram bot: make a bot with @BotFather, paste its token, add
the admins' numeric Telegram ids (the bot tells anyone their id) and pick
how SubMaster reaches Telegram:

- **Direct**: the SubMaster server calls Telegram itself, optionally
  through a proxy (`socks5://…`, `http://…`) or another Bot API address
  (e.g. a Cloudflare Worker).
- **Relay**: for an Iran server that cannot reach Telegram. The panel shows
  one command; run it as root on any foreign server:

  ```bash
  bash <(curl -fsSL https://raw.githubusercontent.com/sahand363/submaster/main/relay.sh) smn1.…
  ```

  The relay connects out to SubMaster's subscription port (like a node)
  and opens no port on that server. Remove it with `relay.sh uninstall`.

The bot: user list and search, new user (`/new name GB days`, every inbound
the nodes share), user card with link + QR, +30 days, +10/+50 GB, pause,
reset usage, new link, delete; node list; alerts when a node goes offline
or comes back and when a user runs out of traffic or time.

Node and relay traffic is sealed (AES-GCM) and compressed, and a node sends
its client list only when it changes (usage at most once a minute).

### SixRay as a node (v0.7.1)

SixRay v0.3.0 and newer pair like XRay One: in SixRay, Dashboard →
SubMaster, paste the code from Nodes → Add, tick inbounds. Its links come
with SixRay's country links. SixRay may run on the same server as
SubMaster or on another one: the node only makes an outgoing request to
SubMaster's subscription port, so nothing clashes.

The bot keeps a keyboard under the chat (and a Menu button), so nobody has
to type /start again.

### Sales in the bot (v0.7.0)

Shop tab: turn sales on, write the payment details (card number, owner),
support contact, an optional free trial (once per Telegram account) and
the plans (GB, days, price, which nodes; none ticked = all nodes).

Everyone who is not an admin then gets the shop in the bot: buy a plan,
pay card to card, send the receipt photo. Every admin gets the receipt
with Approve / Reject; the first answer counts and the other admins'
copies are updated. Approving makes the user on the plan's nodes (or
renews it: days are added to what is left, traffic starts from zero) and
sends the customer the link and QR. Customers see their services, renew
them and get the link again. Orders can also be answered in the Shop tab.
Admins: `/orders`, `/shop` (try the shop), `/backup`.

Backup: the bot sends the admins the backup file (the same as Settings →
Backup) every 24 hours by default; change it or turn it off in the bot
settings.

## User dashboard (v0.3.0)

A user who opens their subscription link **in a browser** gets a page
instead of base64: status (Active / Expired / Traffic used up / Disabled),
used / total traffic with a progress bar, remaining traffic, expiry (Jalali
in Persian), upload / download tiles, a daily-usage chart (7 / 30 / 90
days), the link with Copy and QR, the single configs (each with Copy / QR),
and "Add to app" / Download buttons for v2rayNG, Hiddify, Streisand, V2Box
(Happ and NekoBox can be switched on). English and Persian (RTL, Vazirmatn,
Persian digits), light / dark, mobile friendly, every asset embedded (no
CDN).

- **Apps are unaffected**: a request whose User-Agent is a VPN app
  (v2rayNG, Hiddify, Streisand, V2Box, sing-box, Clash/Mihomo, NekoBox, Happ,
  FoXray, Shadowrocket, …) or that does not accept `text/html` gets the
  subscription exactly as before. `?format=html` always opens the page;
  `?format=plain` etc. keep working.
- **Settings → User dashboard**: on/off, brand name, footer text, default
  theme, default language, whether users may switch the theme, which apps
  are shown and an own download link per app (e.g. a mirror reachable from
  Iran). Each user can have their own theme (user form).
- **Themes**: `mint` (light/dark), `gold` and `emerald` (dark, compact hero
  with a QR code). Users can switch theme and language on the page; the
  choice is kept in their browser.
- **Daily usage**: SubMaster snapshots each user's total traffic at most
  once an hour (when the link is fetched and by an hourly timer) and keeps
  per-day sums for 100 days in `usage.json`. A total that goes down (an
  upstream reset) starts a new baseline. The chart starts empty and fills
  from the update day on.
- **New theme** = one file `dash/themes/<id>.css` whose first line is
  `/* theme: <id> | layout: stacked|compact | mode: both|dark|light | name: … | fa: … */`
  and whose rules start with `[data-theme=<id>]` (set the CSS variables listed
  at the top of `dash/base.css`, add effects; images go next to it). It is
  picked up at start-up; no Go change.

## Build

```bash
go vet ./... && go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=0.3.1" -o submaster .
```

Releases: push a tag `vX.Y.Z`; GitHub Actions builds
`submaster-linux-amd64`, `submaster-linux-arm64` and `SHA256SUMS`.

---

## فارسی

SubMaster روی سرور ایران اجرا می‌شود. لینک اشتراک پنل‌های دیگر شما (XRay One،
3x-ui / سنایی، SixRay، مرزبان، هیدیفای یا هر اشتراک استاندارد base64 / متنی)
را **فقط می‌خواند**، شما انتخاب می‌کنید کدام کانفیگ‌ها بمانند، آدرس / پورت /
SNI / Host / نامشان را عوض می‌کنید و هر کاربر SubMaster یک لینک اشتراک ادغام‌شده
می‌گیرد. **هیچ تغییری در پنل‌های اصلی داده نمی‌شود.**

### نصب

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/sahand363/submaster/main/install.sh)
```

نصب‌کننده هیچ سؤالی نمی‌پرسد: فایل ریلیز را با بررسی SHA256 دانلود می‌کند،
سرویس `submaster.service` را نصب می‌کند، یک پورت آزاد تصادفی برای پنل و یک پورت
جدا برای اشتراک، دو مسیر مخفی و نام کاربری/رمز تصادفی می‌سازد، آن‌ها را نشان
می‌دهد و منوی SSH را باز می‌کند. اجرای دوباره، برنامه را به‌روز می‌کند و
تنظیمات می‌ماند. منو هر وقت با دستور `submaster` باز می‌شود (نمایش اطلاعات پنل،
تغییر نام کاربری/رمز، پورت، مسیر، پورت/مسیر اشتراک، SSL، آدرس سرور، به‌روزرسانی،
ری‌استارت، وضعیت/لاگ، حذف).

### امکانات

- **نودها (v0.4.0)**: پنل XRay One (نسخه 1.1.0 به بالا) را با کد جفت‌سازی از
  تب «نودها» وصل کنید (در XRay One: تنظیمات ← نود ساب‌مستر). نود خودش به
  ساب‌مستر وصل می‌شود، پس سرور میانی یا پورت باز مهم نیست. ساب‌مستر فقط روی
  اینباندهای تیک‌خورده کلاینت‌های `sm-` می‌سازد. منبع‌ها همچنان فقط‌خواندنی‌اند.
- **کاربر روی نودها (v0.5.0)**: در فرم کاربر اینباندهای نودها را تیک بزنید و حجم
  (جمع همه نودها) و تاریخ انقضا بدهید. مصرف همه نودها جمع می‌شود و با تمام شدن
  حجم یا زمان، کاربر روی همه نودها متوقف می‌شود. کانفیگ‌های نود اول اشتراک
  می‌آیند و کانفیگ‌های منبع‌ها بعد از آن (مثلاً به‌عنوان زاپاس).
- **بات تلگرام (v0.6.0)**: مدیریت کاربران و هشدارها از تلگرام؛ اتصال مستقیم یا از
  طریق یک سرور خارج (واسط) که خودش به ساب‌مستر وصل می‌شود و پورتی باز نمی‌کند.
- **فروش در بات (v0.7.0)**: تب «فروش»: پلن‌ها (حجم، روز، قیمت، نودها)، اطلاعات
  کارت، پشتیبانی و تست رایگان. مشتری پلن را می‌خرد و عکس رسید را می‌فرستد؛ مدیر
  در بات یا پنل تأیید می‌کند و لینک و QR برای مشتری می‌رود. تمدید از خود بات.
  بکاپ خودکار برای مدیرها هر ۲۴ ساعت (قابل تغییر).

- **منبع‌ها**: نام، پرچم، فعال/غیرفعال، User-Agent دلخواه، فاصله دریافت (پیش‌فرض
  ۱۰ دقیقه)، پروکسی اختیاری برای دریافت (اگر سرور ایران مستقیم به پنل خارج
  نمی‌رسد)، پذیرش گواهی نامعتبر. اگر دریافت خطا بدهد آخرین نسخه سالم ارائه
  می‌شود و خطا و زمان آخرین موفقیت در پنل دیده می‌شود. دکمه «بروزرسانی الان».
- **کانفیگ‌ها**: انتخاب تکی یا همه؛ برای هر منبع تنظیم **«کانفیگ‌های جدید این
  منبع»** (در فرم منبع و بالای فهرست کانفیگ‌ها): *خودکار اضافه شوند* (همه به‌جز
  آن‌هایی که خاموش می‌کنید) یا *اضافه نشوند* (فقط کانفیگ‌هایی که خودتان انتخاب
  می‌کنید). «هیچ‌کدام» منبع را روی *اضافه نشوند* می‌گذارد و «انتخاب همه» روی
  *خودکار*. شناسه هر کانفیگ پایدار است و انتخاب، نام دستی، کشور و تغییر آدرسش با
  عوض شدن لینک در منبع (ریمارک، حجم، IP تمیز چرخشی، path، پورت یا ترتیب) همراهش
  می‌ماند.
- **نسخه 0.3.1**: در اشتراک‌های رایگان / عمومی (مثل ورکرهای کلادفلر) که لینک‌ها
  در هر دریافت عوض می‌شوند، بعد از هر بروزرسانی همه کانفیگ‌ها دوباره انتخاب
  می‌شدند؛ چون شناسه از آدرس و پورت و path ساخته می‌شد و کانفیگ «جدید» به‌طور
  پیش‌فرض انتخاب می‌شد. این درست شد. داده‌های نسخه 0.3.0 بدون تغییر خوانده
  می‌شوند؛ اگر منبعی همین حالا همه‌اش روشن شده، یک بار «هیچ‌کدام» را بزنید و
  کانفیگ‌هایتان را انتخاب کنید؛ از آن به بعد می‌مانند.
- **تغییر آدرس**: برای کل منبع و برای هر کانفیگ: آدرس، پورت، SNI، Host، نام و
  پیشوند «پرچم + نام منبع». در vmess داخل JSON تغییر می‌کند و در بقیه فقط
  host/port عوض می‌شود و همه پارامترها دست‌نخورده می‌مانند؛ SNI و Host قبلی حفظ
  می‌شوند مگر خودتان عوضشان کنید.
- **نام کانفیگ‌ها (نسخه 0.2.0)**: در تنظیمات یک الگو مثل `{flag} {country_fa} {n_fa}`
  با پیش‌نمایش زنده روی کانفیگ‌های واقعی. جایگزین‌ها: پرچم، کشور (انگلیسی /
  فارسی)، کد کشور، نام منبع، نام تمیز (بدون حجم و روز)، نام اصلی، پروتکل،
  ترنسپورت، امنیت، شماره (برای هر کشور یا فقط نام‌های تکراری)، جداکننده.
  جایگزین خالی همراه جداکننده‌اش حذف می‌شود. کشور از انتخاب خود کانفیگ، کشور
  منبع، ایموجی پرچم، نام کشور/شهر انگلیسی یا فارسی یا کد کشور پیدا می‌شود. هر
  منبع می‌تواند الگوی کلی، الگوی جدا یا نام‌های خودش را داشته باشد و خط‌های
  اطلاعات (حجم/روز باقی‌مانده) را نشان دهد یا حذف کند. نامی که برای یک کانفیگ
  بنویسید همیشه اولویت دارد. بدون الگو، نام‌ها دقیقاً مثل نسخه 0.1.0 است.
- **کاربران**: نام، توکن تصادفی ۲۸ کاراکتری، فعال/غیرفعال، یادداشت؛ همه
  کانفیگ‌های انتخاب‌شده یا منبع/کانفیگ دلخواه؛ نمایش حجم/انقضا (جمع منبع‌ها،
  از یک منبع، یا هیچ)؛ دکمه کپی و QR؛ `?format=plain` برای متن ساده.
- **داشبورد کاربر (نسخه 0.3.0)**: اگر کاربر لینک اشتراک را در مرورگر باز کند
  صفحه‌ای می‌بیند با وضعیت، حجم مصرفی و باقی‌مانده، تاریخ انقضا (شمسی)، نمودار
  مصرف روزانه (۷ / ۳۰ / ۹۰ روز)، لینک با دکمه کپی و QR، کانفیگ‌های تکی و دکمه
  «افزودن به اپ» / دانلود برای v2rayNG، Hiddify، Streisand و V2Box. اپ‌های VPN
  همان اشتراک قبلی را می‌گیرند؛ ‎?format=html‎ همیشه صفحه را باز می‌کند. در
  تنظیمات: روشن/خاموش، نام برند، متن پایین صفحه، پوسته پیش‌فرض (نعنایی، طلایی،
  زمردی)، زبان پیش‌فرض، اپ‌ها و لینک دانلود دلخواه؛ برای هر کاربر هم پوسته جدا.
  همه فایل‌ها داخل برنامه است (بدون CDN).
- **پنل وب**: انگلیسی (پیش‌فرض) و فارسی کامل راست‌به‌چپ، مناسب موبایل،
  پشتیبان‌گیری و بازگردانی در تنظیمات.
- **امنیت**: رمز bcrypt، کوکی امن، محافظت CSRF، محدودیت تلاش ورود.
