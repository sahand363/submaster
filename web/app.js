'use strict';
// SubMaster panel (English default, Persian fully supported, RTL).

const T = {
  en: {
    loginHint: 'Sign in to manage your sources and merged subscriptions.', user: 'Username', pass: 'Password', signIn: 'Sign in', logout: 'Log out',
    dash: 'Dashboard', sources: 'Sources', configs: 'Configs', users: 'Users', settings: 'Settings',
    sourceStatus: 'Source status', refreshAll: 'Refresh all', open: 'Open', copy: 'Copy', copied: 'Copied', close: 'Close', cancel: 'Cancel', save: 'Save',
    edit: 'Edit', del: 'Delete', confirmDel: 'Delete this?', refreshNow: 'Refresh now', refreshing: 'Refreshing…', search: 'Search', source: 'Source',
    sourcesHint: 'Subscription links of your other panels. SubMaster only reads them; it never changes anything on those panels.',
    addSource: 'Add source', configsHint: 'Pick which configs go into the merged subscriptions, and rewrite their address, port, SNI, Host or name.',
    usersHint: 'Each user gets one subscription link with the configs you chose.', addUser: 'Add user',
    selectAll: 'Select all', selectNone: 'Select none', included: 'included', total: 'total', of: 'of',
    ok: 'OK', error: 'Error', never: 'never', neverFetched: 'not fetched yet', lastFetch: 'Last try', lastOK: 'Last success', ago: 'ago', disabled: 'Disabled', enabled: 'Enabled',
    usingCache: 'Serving the last good copy from', noSources: 'No sources yet. Add the subscription link of one of your panels.', noUsers: 'No users yet.',
    noConfigs: 'No configs (yet). Refresh the source or check its error.', pickSource: 'Add a source first.',
    name: 'Name', flag: 'Flag (emoji or country code, e.g. DE)', url: 'Subscription URL', userAgent: 'User-Agent (empty = v2rayNG)', interval: 'Fetch every (minutes)',
    proxy: 'Fetch through proxy (optional)', proxyPh: 'socks5://127.0.0.1:1080 or http://…', insecure: 'Accept any TLS certificate from this source',
    includeNew: 'Include new configs from this source automatically', prefix: 'Put flag + source name before every config name', prefixText: 'Own prefix (empty = flag + name)',
    ovTitle: 'Address override for the whole source', ovHint: 'Empty = keep. A config\'s own override wins over this one. SNI and Host stay as they were unless you set them.',
    ovAddr: 'Address (IP or domain)', ovPort: 'Port', ovSNI: 'SNI', ovHost: 'Host header', remark: 'Name (remark)', remarkPh: 'empty = name from the source',
    cfgEdit: 'Edit config', original: 'Original', result: 'Result', cantEdit: 'SubMaster cannot rewrite this kind of link; it is passed through as it is.',
    note: 'Note', title: 'Profile title (empty = default)', infoMode: 'Traffic / expiry shown in the app', infoSum: 'Sum of all its sources', infoNone: 'None',
    infoFrom: 'From source: ', access: 'Configs', accessAll: 'All selected configs (also future ones)', accessPick: 'Choose sources / configs',
    srcNone: 'none', srcAll: 'all selected', srcPick: 'pick', subLink: 'Subscription link', newLink: 'New link', newLinkQ: 'Make a new link? The old link stops working.',
    preview: 'Preview', lastSeen: 'Last update by app', cfgCount: 'configs', plainHint: 'Add ?format=plain for plain text.',
    subSettings: 'Subscription', profileTitle: 'Default profile title', updateHours: 'Apps update every (hours)', subHost: 'Address in subscription links (empty = server)',
    separator: 'Separator between prefix and name', subBase: 'Subscription links start with', saved: 'Saved',
    backup: 'Backup / restore', backupHint: 'Sources, config choices, overrides, users and settings as one JSON file. The panel login is not included.', download: 'Download backup', restore: 'Restore from file',
    restoreQ: 'Replace everything with this backup?', restored: 'Restored',
    sshTitle: 'Login, ports, paths, SSL, update', sshHint: 'These are changed in the SSH menu on the server: run',
    traffic: 'Traffic', expires: 'Expires', unlimited: 'unlimited', tokenHidden: 'hidden', show: 'Show', users0: 'users', configs0: 'configs', sources0: 'sources',
    online: 'enabled', changed: 'changed',
    themeT: 'Theme', thPal: 'Colour', thP_classic: 'Classic', thP_x1: 'X1', thP_x1v: 'X1 Violet', thP_x1m: 'X1 Mint', thMode: 'Mode',
    thM_auto: 'Auto', thM_light: 'Light', thM_dark: 'Dark', thM_black: 'Black', thHc: 'High contrast', langT: 'Language', langQ: 'Search'
  },
  fa: {
    loginHint: 'برای مدیریت منبع‌ها و اشتراک‌های ادغام‌شده وارد شوید.', user: 'نام کاربری', pass: 'رمز عبور', signIn: 'ورود', logout: 'خروج',
    dash: 'داشبورد', sources: 'منبع‌ها', configs: 'کانفیگ‌ها', users: 'کاربران', settings: 'تنظیمات',
    sourceStatus: 'وضعیت منبع‌ها', refreshAll: 'بروزرسانی همه', open: 'باز کردن', copy: 'کپی', copied: 'کپی شد', close: 'بستن', cancel: 'انصراف', save: 'ذخیره',
    edit: 'ویرایش', del: 'حذف', confirmDel: 'حذف شود؟', refreshNow: 'بروزرسانی الان', refreshing: 'در حال بروزرسانی…', search: 'جستجو', source: 'منبع',
    sourcesHint: 'لینک اشتراک پنل‌های دیگر شما. SubMaster فقط آن‌ها را می‌خواند و هیچ تغییری در آن پنل‌ها نمی‌دهد.',
    addSource: 'افزودن منبع', configsHint: 'انتخاب کنید کدام کانفیگ‌ها در اشتراک‌های ادغام‌شده باشند و آدرس، پورت، SNI، Host یا نامشان را عوض کنید.',
    usersHint: 'هر کاربر یک لینک اشتراک با کانفیگ‌های انتخاب‌شده می‌گیرد.', addUser: 'افزودن کاربر',
    selectAll: 'انتخاب همه', selectNone: 'هیچ‌کدام', included: 'انتخاب‌شده', total: 'کل', of: 'از',
    ok: 'سالم', error: 'خطا', never: 'هرگز', neverFetched: 'هنوز دریافت نشده', lastFetch: 'آخرین تلاش', lastOK: 'آخرین موفق', ago: 'پیش', disabled: 'غیرفعال', enabled: 'فعال',
    usingCache: 'آخرین نسخه سالم ارائه می‌شود، از', noSources: 'هنوز منبعی نیست. لینک اشتراک یکی از پنل‌هایتان را اضافه کنید.', noUsers: 'هنوز کاربری نیست.',
    noConfigs: 'کانفیگی نیست (هنوز). منبع را بروزرسانی کنید یا خطایش را ببینید.', pickSource: 'اول یک منبع اضافه کنید.',
    name: 'نام', flag: 'پرچم (ایموجی یا کد کشور، مثلاً DE)', url: 'لینک اشتراک', userAgent: 'User-Agent (خالی = v2rayNG)', interval: 'دریافت هر چند دقیقه',
    proxy: 'دریافت از طریق پروکسی (اختیاری)', proxyPh: 'socks5://127.0.0.1:1080 یا http://…', insecure: 'هر گواهی TLS این منبع پذیرفته شود',
    includeNew: 'کانفیگ‌های جدید این منبع خودکار انتخاب شوند', prefix: 'پرچم + نام منبع قبل از نام هر کانفیگ', prefixText: 'پیشوند دلخواه (خالی = پرچم + نام)',
    ovTitle: 'تغییر آدرس برای کل منبع', ovHint: 'خالی = بدون تغییر. تغییرِ خودِ هر کانفیگ بر این اولویت دارد. SNI و Host همان قبلی می‌مانند مگر اینکه خودتان تعیین کنید.',
    ovAddr: 'آدرس (IP یا دامنه)', ovPort: 'پورت', ovSNI: 'SNI', ovHost: 'هدر Host', remark: 'نام (ریمارک)', remarkPh: 'خالی = نامِ منبع',
    cfgEdit: 'ویرایش کانفیگ', original: 'اصلی', result: 'نتیجه', cantEdit: 'SubMaster نمی‌تواند این نوع لینک را تغییر دهد؛ همان‌طور که هست ارسال می‌شود.',
    note: 'یادداشت', title: 'عنوان پروفایل (خالی = پیش‌فرض)', infoMode: 'حجم / انقضا در اپ', infoSum: 'جمع همه منبع‌هایش', infoNone: 'هیچ',
    infoFrom: 'از منبع: ', access: 'کانفیگ‌ها', accessAll: 'همه کانفیگ‌های انتخاب‌شده (و بعدی‌ها)', accessPick: 'انتخاب منبع / کانفیگ',
    srcNone: 'هیچ', srcAll: 'همه انتخاب‌شده‌ها', srcPick: 'انتخابی', subLink: 'لینک اشتراک', newLink: 'لینک جدید', newLinkQ: 'لینک جدید ساخته شود؟ لینک قبلی دیگر کار نمی‌کند.',
    preview: 'پیش‌نمایش', lastSeen: 'آخرین بروزرسانی اپ', cfgCount: 'کانفیگ', plainHint: 'برای متن ساده ‎?format=plain‎ را اضافه کنید.',
    subSettings: 'اشتراک', profileTitle: 'عنوان پیش‌فرض پروفایل', updateHours: 'بروزرسانی اپ‌ها هر چند ساعت', subHost: 'آدرس در لینک‌های اشتراک (خالی = سرور)',
    separator: 'جداکننده پیشوند و نام', subBase: 'لینک‌های اشتراک با این شروع می‌شوند', saved: 'ذخیره شد',
    backup: 'پشتیبان / بازگردانی', backupHint: 'منبع‌ها، انتخاب کانفیگ‌ها، تغییرات آدرس، کاربران و تنظیمات در یک فایل JSON. اطلاعات ورود پنل در آن نیست.', download: 'دانلود پشتیبان', restore: 'بازگردانی از فایل',
    restoreQ: 'همه‌چیز با این پشتیبان جایگزین شود؟', restored: 'بازگردانی شد',
    sshTitle: 'ورود، پورت‌ها، مسیرها، SSL، به‌روزرسانی', sshHint: 'این‌ها در منوی SSH روی سرور تغییر می‌کنند: اجرا کنید',
    traffic: 'ترافیک', expires: 'انقضا', unlimited: 'نامحدود', tokenHidden: 'مخفی', show: 'نمایش', users0: 'کاربر', configs0: 'کانفیگ', sources0: 'منبع',
    online: 'فعال', changed: 'تغییر کرده',
    themeT: 'تم', thPal: 'رنگ', thP_classic: 'کلاسیک', thP_x1: 'X1', thP_x1v: 'X1 بنفش', thP_x1m: 'X1 نعنایی', thMode: 'حالت',
    thM_auto: 'خودکار', thM_light: 'روشن', thM_dark: 'تاریک', thM_black: 'مشکی', thHc: 'کنتراست بالا', langT: 'زبان', langQ: 'جستجو'
  }
};

Object.assign(T.en, {
  namingT: 'Config names', namingHint: 'A template for the names of all configs. Placeholders that have no value vanish together with their separator. Empty template = names as in v0.1.0 (optional flag + source prefix below each source). A name you type for one config always wins.',
  nmTemplate: 'Template', nmSep: 'Separator ({sep})', nmCounter: 'Numbering {n}', nmCntCountry: 'Per country (1, 2, 3 … for every country)', nmCntName: 'Only names that repeat',
  nmPrefix: 'Prefix (before every name)', nmSuffix: 'Suffix (after every name)', nmClear: 'No template (v0.1.0 names)', nmNoPreview: 'No configs to preview yet.', nmMore: 'more',
  ph_flag: 'flag', ph_country: 'country', ph_country_fa: 'country (Persian)', ph_cc: 'code', ph_source: 'source', ph_name: 'clean name', ph_orig: 'original name',
  ph_proto: 'protocol', ph_net: 'transport', ph_sec: 'security', ph_n: 'number', ph_n_fa: 'Persian number', ph_sep: 'separator',
  srcNaming: 'Names', nameMode: 'Naming', nmGlobal: 'Global template (Settings)', nmOwn: 'Own template for this source', nmOriginal: 'Keep the names from the source',
  srcCountry: 'Country of this source', cpAuto: 'Detect from the name', cpSearch: 'Search country…', countryFallback: 'Use this country only when a config name has none',
  showInfo: 'Show info lines (remaining traffic / days) in users\' subscriptions', legacyHint: 'Used only when no template applies:',
  cfgCountry: 'Country', detected: 'Found in the name', noneDetected: 'none found', infoLine: 'info',
  seps: 'Separator'
});
Object.assign(T.fa, {
  namingT: 'نام کانفیگ‌ها', namingHint: 'یک الگو برای نام همه کانفیگ‌ها. جایگزین‌هایی که مقدار ندارند همراه جداکننده‌شان حذف می‌شوند. الگوی خالی = نام‌ها مثل نسخه 0.1.0 (پیشوند اختیاری پرچم + منبع در تنظیمات هر منبع). نامی که برای یک کانفیگ خودتان بنویسید همیشه اولویت دارد.',
  nmTemplate: 'الگو', nmSep: 'جداکننده ({sep})', nmCounter: 'شماره‌گذاری {n}', nmCntCountry: 'برای هر کشور (۱، ۲، ۳ … برای هر کشور)', nmCntName: 'فقط نام‌های تکراری',
  nmPrefix: 'پیشوند (قبل از هر نام)', nmSuffix: 'پسوند (بعد از هر نام)', nmClear: 'بدون الگو (نام‌های نسخه 0.1.0)', nmNoPreview: 'هنوز کانفیگی برای پیش‌نمایش نیست.', nmMore: 'بیشتر',
  ph_flag: 'پرچم', ph_country: 'کشور', ph_country_fa: 'کشور (فارسی)', ph_cc: 'کد', ph_source: 'منبع', ph_name: 'نام تمیز', ph_orig: 'نام اصلی',
  ph_proto: 'پروتکل', ph_net: 'ترنسپورت', ph_sec: 'امنیت', ph_n: 'شماره', ph_n_fa: 'شماره فارسی', ph_sep: 'جداکننده',
  srcNaming: 'نام‌ها', nameMode: 'نام‌گذاری', nmGlobal: 'الگوی کلی (تنظیمات)', nmOwn: 'الگوی جدا برای این منبع', nmOriginal: 'نام‌های خود منبع بماند',
  srcCountry: 'کشور این منبع', cpAuto: 'تشخیص از روی نام', cpSearch: 'جستجوی کشور…', countryFallback: 'این کشور فقط وقتی استفاده شود که نام کانفیگ کشوری ندارد',
  showInfo: 'خط‌های اطلاعات (حجم / روز باقی‌مانده) در اشتراک کاربران نمایش داده شود', legacyHint: 'فقط وقتی هیچ الگویی اعمال نمی‌شود:',
  cfgCountry: 'کشور', detected: 'پیدا شده در نام', noneDetected: 'پیدا نشد', infoLine: 'اطلاعات',
  seps: 'جداکننده'
});
Object.assign(T.en, {
  dashT: 'User dashboard', dashHint: 'Opening a subscription link in a browser shows the user a page with traffic, expiry, daily usage, the link with QR and app buttons. VPN apps keep getting the subscription. ?format=html always opens the page.',
  dashOn: 'Show the dashboard to browsers', dashBrand: 'Brand name', dashFooter: 'Footer text (empty = built-in)', dashTheme: 'Default theme', dashLang: 'Default page language',
  dashPick: 'Users may switch the theme on the page', dashApps: 'Apps on the page', dashAppUrl: 'Own download link (empty = official)', themeUser: 'Dashboard theme',
  themeDefault: 'Default (Settings)', openDash: 'Dashboard'
});
Object.assign(T.fa, {
  dashT: 'داشبورد کاربر', dashHint: 'باز کردن لینک اشتراک در مرورگر، صفحه‌ای با حجم، انقضا، مصرف روزانه، لینک و QR و دکمه اپ‌ها نشان می‌دهد. اپ‌های VPN همان اشتراک قبلی را می‌گیرند. ‎?format=html‎ همیشه صفحه را باز می‌کند.',
  dashOn: 'نمایش داشبورد در مرورگر', dashBrand: 'نام برند', dashFooter: 'متن پایین صفحه (خالی = پیش‌فرض)', dashTheme: 'پوسته پیش‌فرض', dashLang: 'زبان پیش‌فرض صفحه',
  dashPick: 'کاربر بتواند پوسته را در صفحه عوض کند', dashApps: 'اپ‌های صفحه', dashAppUrl: 'لینک دانلود دلخواه (خالی = رسمی)', themeUser: 'پوسته داشبورد',
  themeDefault: 'پیش‌فرض (تنظیمات)', openDash: 'داشبورد'
});
// v0.3.1: which configs of a source go into the merged subscriptions
Object.assign(T.en, {
  newCfg: 'New configs from this source', newAll: 'Add automatically (all except the ones I turn off)', newOnly: 'Don\'t add (only the configs I pick)',
  newCfgHint: 'Free / public feeds change their links often. With "only the configs I pick", changed or new links never come back on by themselves.',
  noneToast: 'All off. New configs from this source will not be added until you pick them.', allToast: 'All on. New configs from this source will be added automatically.',
  staleToast: 'The source changed while the list was open; the list was reloaded.', modeHint: 'Most configs are off, but new ones are still added automatically.', modeSwitch: 'Only the ones I pick'
});
Object.assign(T.fa, {
  newCfg: 'کانفیگ‌های جدید این منبع', newAll: 'خودکار اضافه شوند (همه به‌جز آن‌هایی که خاموش می‌کنم)', newOnly: 'اضافه نشوند (فقط کانفیگ‌هایی که خودم انتخاب می‌کنم)',
  newCfgHint: 'لینک‌های اشتراک رایگان / عمومی زیاد عوض می‌شوند. با «فقط کانفیگ‌هایی که خودم انتخاب می‌کنم» کانفیگ‌های تغییرکرده یا جدید خودبه‌خود انتخاب نمی‌شوند.',
  noneToast: 'همه خاموش شد. کانفیگ‌های جدید این منبع تا وقتی خودتان انتخاب نکنید اضافه نمی‌شوند.', allToast: 'همه روشن شد. کانفیگ‌های جدید این منبع خودکار اضافه می‌شوند.',
  staleToast: 'منبع در این فاصله تغییر کرد؛ فهرست دوباره بارگذاری شد.', modeHint: 'بیشتر کانفیگ‌ها خاموش‌اند، ولی کانفیگ‌های جدید هنوز خودکار اضافه می‌شوند.', modeSwitch: 'فقط انتخاب‌شده‌ها'
});
// v0.4.0: nodes (XRay One panels that let SubMaster make clients)
Object.assign(T.en, {
  nodes: 'Nodes', nodesHint: 'XRay One or SixRay panels paired with SubMaster. A node connects to SubMaster by itself and shares only the inbounds its admin ticks; SubMaster can make clients named sm-… on them.',
  addNode: 'Add node', nodeName: 'Node name', nodeCode: 'Pairing code', nodeCodeHint: 'In XRay One: Settings → SubMaster node; in SixRay: Dashboard → SubMaster. Paste this code → Save. The node connects within seconds. The code holds the node\'s key: keep it private.',
  nodeOnline: 'Online', nodeOffline: 'Offline', nodeNever: 'Waiting for the node', nodeShared: 'Shared inbounds', nodeClients: 'sm- clients', nodeTest: 'Test', nodeCodeBtn: 'Code',
  nodeRenew: 'New code', nodeRenewQ: 'Make a new code? The node stops working until you paste the new code there.', nodeDelQ: 'Remove this node from SubMaster? Its sm- clients stay on the node.',
  nodeNoIb: 'The node shares no inbounds yet. Tick some in XRay One (Settings → SubMaster node) or SixRay (Dashboard → SubMaster).', noNodes: 'No nodes yet. Add one and paste its code into XRay One or SixRay.',
  testT: 'Test client', testHint: 'Makes the client sm-test on the inbounds you pick (1 hour, 1 GB), then shows its links so you can try them in your app.', testMake: 'Make test client', testLinks: 'Links of sm-test',
  removeC: 'Remove', removeQ: 'Remove this client from the node?', nodeErr: 'Refused poll', tunneled: 'via middle server', paused: 'paused', rename: 'Edit', nodeSeen: 'Last contact'
});
Object.assign(T.fa, {
  nodes: 'نودها', nodesHint: 'پنل‌های XRay One یا SixRay که با ساب‌مستر جفت شده‌اند. نود خودش به ساب‌مستر وصل می‌شود و فقط اینباندهایی را که مدیرش تیک زده نشان می‌دهد؛ ساب‌مستر روی آن‌ها کلاینت‌هایی با نام sm-… می‌سازد.',
  addNode: 'افزودن نود', nodeName: 'نام نود', nodeCode: 'کد جفت‌سازی', nodeCodeHint: 'در XRay One: تنظیمات ← نود ساب‌مستر؛ در SixRay: داشبورد ← ساب‌مستر. این کد را بگذارید ← ذخیره. نود چند ثانیه بعد وصل می‌شود. کد کلید نود را دارد؛ آن را به کسی ندهید.',
  nodeOnline: 'آنلاین', nodeOffline: 'آفلاین', nodeNever: 'منتظر اتصال نود', nodeShared: 'اینباندهای اشتراکی', nodeClients: 'کلاینت‌های sm-', nodeTest: 'تست', nodeCodeBtn: 'کد',
  nodeRenew: 'کد جدید', nodeRenewQ: 'کد جدید ساخته شود؟ نود تا وقتی کد جدید را آنجا نگذارید کار نمی‌کند.', nodeDelQ: 'این نود از ساب‌مستر حذف شود؟ کلاینت‌های sm- روی نود می‌مانند.',
  nodeNoIb: 'نود هنوز اینباندی به اشتراک نگذاشته. در XRay One (تنظیمات ← نود ساب‌مستر) یا SixRay (داشبورد ← ساب‌مستر) چند اینباند را تیک بزنید.', noNodes: 'هنوز نودی نیست. یک نود اضافه کنید و کدش را در XRay One یا SixRay بگذارید.',
  testT: 'کلاینت تست', testHint: 'کلاینت sm-test را روی اینباندهای انتخابی می‌سازد (۱ ساعت، ۱ گیگ) و لینک‌هایش را نشان می‌دهد تا در اپ امتحان کنید.', testMake: 'ساخت کلاینت تست', testLinks: 'لینک‌های sm-test',
  removeC: 'حذف', removeQ: 'این کلاینت از نود حذف شود؟', nodeErr: 'اتصال ردشده', tunneled: 'از طریق سرور میانی', paused: 'متوقف', rename: 'ویرایش', nodeSeen: 'آخرین تماس'
});
// v0.5.0: users on nodes
Object.assign(T.en, {
  nodeAccess: 'Node inbounds', nodeAccessHint: 'SubMaster makes this user a client on each picked inbound. Their node configs come first in the subscription; configs from sources come after them.',
  limitGB: 'Traffic limit, GB (all nodes together; empty = unlimited)', expiryDate: 'Expires on (empty = never)', resetUsage: 'Reset used traffic to zero',
  usedOf: 'Used', stOff: 'off', stExpired: 'expired', stTraffic: 'traffic used up', notShared: 'not shared any more', nodeEditT: 'Edit node', countryCode: 'Country code (e.g. DE), for config names',
  usedHint: 'Counted on the nodes; configs from sources are not counted.'
});
Object.assign(T.fa, {
  nodeAccess: 'اینباندهای نودها', nodeAccessHint: 'ساب‌مستر برای این کاربر روی هر اینباند انتخاب‌شده کلاینت می‌سازد. کانفیگ‌های نود اول اشتراک می‌آیند و کانفیگ‌های منبع‌ها بعد از آن‌ها.',
  limitGB: 'حجم مجاز، گیگابایت (جمع همه نودها؛ خالی = نامحدود)', expiryDate: 'تاریخ انقضا (خالی = بدون انقضا)', resetUsage: 'صفر کردن حجم مصرف‌شده',
  usedOf: 'مصرف', stOff: 'خاموش', stExpired: 'منقضی', stTraffic: 'حجم تمام شد', notShared: 'دیگر اشتراکی نیست', nodeEditT: 'ویرایش نود', countryCode: 'کد کشور (مثلاً DE) برای نام کانفیگ‌ها',
  usedHint: 'روی نودها شمرده می‌شود؛ کانفیگ‌های منبع‌ها شمرده نمی‌شوند.'
});
// v0.6.0: Telegram bot
Object.assign(T.en, {
  tgT: 'Telegram bot', tgHint: 'Manage users from Telegram and get alerts. Make a bot with @BotFather and put its token here.',
  tgMode: 'Connection', tgOff: 'Off', tgDirect: 'Direct (this server reaches Telegram)', tgRelay: 'Through a foreign server (relay)',
  tgToken: 'Bot token', tgTokenKeep: 'saved; empty = keep', tgAdmins: 'Admin Telegram ids (numbers, comma separated)', tgAdminsHint: 'Send the bot any message: it answers with your id.',
  tgLang: 'Bot language', tgAlerts: 'Alerts: node offline/online, users out of traffic or time', tgProxy: 'Proxy (optional): socks5://127.0.0.1:1080 or http://…', tgApi: 'Bot API address (optional, e.g. a Cloudflare Worker)',
  tgRelayHint: 'Run this once on a foreign server as root. It connects out to SubMaster; it opens no port on that server.', tgRelayNew: 'New relay code', tgRelayNewQ: 'The current relay stops working until it gets the new code. Continue?',
  tgRelayOn: 'Relay connected', tgRelayOff: 'Relay not connected', tgOk: 'Bot works', tgErr: 'Bot error', tgTest: 'Save and send a test message',
});
Object.assign(T.fa, {
  tgT: 'بات تلگرام', tgHint: 'مدیریت کاربران از تلگرام و دریافت هشدارها. با ‎@BotFather بات بسازید و توکنش را اینجا بگذارید.',
  tgMode: 'اتصال', tgOff: 'خاموش', tgDirect: 'مستقیم (این سرور به تلگرام وصل می‌شود)', tgRelay: 'از طریق سرور خارج (واسط)',
  tgToken: 'توکن بات', tgTokenKeep: 'ذخیره شده؛ خالی = همان', tgAdmins: 'آیدی عددی تلگرام مدیرها (با کاما جدا)', tgAdminsHint: 'به بات پیام بدهید تا آیدی شما را بگوید.',
  tgLang: 'زبان بات', tgAlerts: 'هشدارها: آفلاین/آنلاین شدن نود، تمام شدن حجم یا زمان کاربر', tgProxy: 'پروکسی (اختیاری): socks5://127.0.0.1:1080 یا http://…', tgApi: 'آدرس Bot API (اختیاری، مثلاً ورکر کلادفلر)',
  tgRelayHint: 'این دستور را یک بار روی سرور خارج با root اجرا کنید. خودش به ساب‌مستر وصل می‌شود و پورتی روی آن سرور باز نمی‌کند.', tgRelayNew: 'کد واسط جدید', tgRelayNewQ: 'واسط فعلی تا کد جدید را نگیرد کار نمی‌کند. ادامه؟',
  tgRelayOn: 'واسط وصل است', tgRelayOff: 'واسط وصل نیست', tgOk: 'بات کار می‌کند', tgErr: 'خطای بات', tgTest: 'ذخیره و ارسال پیام آزمایشی',
});
let TG = null, tgFilled = false;
async function loadTg(force) {
  try { TG = await api('telegram'); } catch { return; }
  renderTg(force);
}
function renderTg(force) {
  const fm = $('#tgForm'); if (!fm || !TG) return;
  const status = `<p class="small">${TG.mode ? (TG.status.ok ? `<span class="pill">${t('tgOk')} ${esc(TG.status.bot || '')}</span>` : TG.status.lastErr ? `<span class="pill warn">${t('tgErr')}</span> <span class="mono small">${esc(TG.status.lastErr)}</span>` : '') : ''}
    ${TG.mode === 'relay' ? (TG.relayOnline ? ` <span class="pill">${t('tgRelayOn')}${TG.relayIP ? ' · ' + esc(TG.relayIP) : ''}</span>` : ` <span class="pill gray">${t('tgRelayOff')}</span>`) : ''}</p>`;
  if (tgFilled && !force && (fm.contains(document.activeElement) || fm._lang === lang)) { const st = fm.querySelector('#tgStatus'); if (st) st.innerHTML = status; return; }
  fm._lang = lang;
  fm.querySelector('#tgFields').innerHTML = `
    <div class="form">
      <label><span>${t('tgMode')}</span><select name="mode"><option value="">${t('tgOff')}</option><option value="direct"${TG.mode === 'direct' ? ' selected' : ''}>${t('tgDirect')}</option><option value="relay"${TG.mode === 'relay' ? ' selected' : ''}>${t('tgRelay')}</option></select></label>
      <label><span>${t('tgToken')}</span><input name="token" dir="ltr" autocomplete="off" placeholder="${esc(TG.token ? TG.token + ' (' + t('tgTokenKeep') + ')' : '123456:ABC…')}"></label>
      <label><span>${t('tgAdmins')}</span><input name="admins" dir="ltr" value="${esc((TG.admins || []).join(', '))}"><small class="muted">${t('tgAdminsHint')}</small></label>
      <label><span>${t('tgLang')}</span><select name="lang"><option value="fa">فارسی</option><option value="en"${TG.lang === 'en' ? ' selected' : ''}>English</option></select></label>
    </div>
    ${chk('alerts', TG.alerts, t('tgAlerts'))}
    <div class="form"><label><span>${t('tgBackup')}</span><input name="backupHours" type="number" min="0" max="720" value="${TG.backupHours ?? 24}"><small class="muted">${t('tgBackupHint')}${TG.lastBackup ? ' · ' + t('tgBackupLast') + ': ' + ago(TG.lastBackup) : ''}</small></label></div>
    <div class="form tg-direct${TG.mode === 'direct' ? '' : ' hidden'}">
      <label><span>${t('tgProxy')}</span><input name="proxy" dir="ltr" value="${esc(TG.proxy || '')}"></label>
      <label><span>${t('tgApi')}</span><input name="apiBase" dir="ltr" placeholder="https://api.telegram.org" value="${esc(TG.apiBase || '')}"></label>
    </div>
    <div class="tg-relay${TG.mode === 'relay' ? '' : ' hidden'}">
      ${TG.relayCmd ? `<p class="muted small">${t('tgRelayHint')}</p><div class="sm-sub"><div class="mono sub-url">${esc(TG.relayCmd)}</div><div class="actions"><button class="btn small primary" type="button" data-copy="${esc(TG.relayCmd)}">${t('copy')}</button><button class="btn small ghost" type="button" id="tgNewRelay">${t('tgRelayNew')}</button></div></div>` : ''}
    </div>
    <div id="tgStatus">${status}</div>
    <div class="actions"><button class="btn primary">${t('save')}</button><button class="btn ghost" type="button" id="tgTestBtn">${t('tgTest')}</button><button class="btn ghost" type="button" id="tgBkBtn">${t('tgBackupNow')}</button></div>`;
  tgFilled = true;
  const sel = fm.elements.mode;
  sel.onchange = () => { fm.querySelector('.tg-direct').classList.toggle('hidden', sel.value !== 'direct'); fm.querySelector('.tg-relay').classList.toggle('hidden', sel.value !== 'relay'); };
  const nr = fm.querySelector('#tgNewRelay'); if (nr) nr.onclick = () => { if (confirm(t('tgRelayNewQ'))) saveTg({ relay: 'new' }); };
  fm.querySelector('#tgTestBtn').onclick = () => { const a = (fm.elements.admins.value.match(/\d+/) || [])[0]; saveTg({ test: a ? +a : 0 }); };
  fm.querySelector('#tgBkBtn').onclick = () => saveTg({ backupNow: true });
}
async function saveTg(extra = {}) {
  const f = $('#tgForm').elements;
  const body = Object.assign({ mode: f.mode.value, token: f.token.value, admins: f.admins.value, lang: f.lang.value, alerts: f.alerts.checked, proxy: f.proxy.value, apiBase: f.apiBase.value, backupHours: Math.max(0, +f.backupHours.value || 0) }, extra);
  try { TG = await api('telegram', { body }); toast(t('saved')); renderTg(true); setTimeout(() => loadTg(false), 4000); } catch (er) { fail(er); }
}
const modeOf = s => s && (s.selectMode === 'only' || (!s.selectMode && s.includeNew === false)) ? 'only' : 'all';
const modeSelect = (name, mode, id = '') => `<select name="${name}"${id ? ` id="${id}"` : ''}><option value="all"${mode !== 'only' ? ' selected' : ''}>${t('newAll')}</option><option value="only"${mode === 'only' ? ' selected' : ''}>${t('newOnly')}</option></select>`;
const LANGS = [['en', 'English', 'English', false], ['fa', 'فارسی', 'Persian', true]];
let lang = localStorage.getItem('submaster-lang') || 'en';
if (!T[lang]) lang = 'en';
const t = k => (T[lang] && T[lang][k]) || T.en[k] || k;
const $ = s => document.querySelector(s);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const fmtB = n => { n = +n || 0; const u = ['B', 'KB', 'MB', 'GB', 'TB']; let i = 0; while (n >= 1024 && i < 4) { n /= 1024; i++; } return (i ? n.toFixed(2) : n) + ' ' + u[i]; };
const ago = s => { if (!s) return '—'; const d = Math.max(0, Math.floor(Date.now() / 1000 - s)); let v; if (d < 60) v = d + 's'; else if (d < 3600) v = Math.floor(d / 60) + 'm'; else if (d < 86400) v = Math.floor(d / 3600) + 'h'; else v = Math.floor(d / 86400) + 'd'; return lang === 'fa' ? `${v} ${t('ago')}` : `${v} ${t('ago')}`; };
const date = s => s ? new Date(s * 1000).toISOString().slice(0, 10) : t('never');
const flagEmoji = f => { f = String(f || '').trim(); return /^[a-z]{2}$/i.test(f) ? String.fromCodePoint(...[...f.toUpperCase()].map(c => 0x1F1E6 + c.charCodeAt(0) - 65)) : f; };
const ltr = s => `<bdi dir="ltr">${esc(s)}</bdi>`;
const isoDay = s => { const d = new Date(s * 1000); return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`; };

function applyLang() {
  document.documentElement.lang = lang;
  document.documentElement.dir = lang === 'fa' ? 'rtl' : 'ltr';
  document.querySelectorAll('[data-t]').forEach(e => e.textContent = t(e.dataset.t));
  $('#themeBtn').title = t('themeT');
  langPickers.forEach(p => p.set(lang, t('langT'), t('langQ')));
}
const langPickers = [...document.querySelectorAll('.lang-slot')].map(slot => XOLang.mount(slot, LANGS, lang, l => {
  lang = l; localStorage.setItem('submaster-lang', l); applyLang(); render();
}, t('langT')));

// ---------- theme picker ----------
function renderThemePop() {
  const c = xoTheme.get(), pop = $('#thPop');
  pop.innerHTML = `<div class="lbl">${t('thPal')}</div>
    <div class="thsw">${XO_PALS.map(([k, col]) => `<button type="button" data-pal="${k}" title="${esc(t('thP_' + k))}" class="${c.pal === k && !c.acc ? 'on' : ''}" style="background:${col}"></button>`).join('')}</div>
    <div class="lbl">${t('thMode')}</div>
    <div class="thmode">${['auto', 'light', 'dark', 'black'].map(m => `<button type="button" data-mode="${m}" class="${c.mode === m ? 'on' : ''}">${t('thM_' + m)}</button>`).join('')}</div>
    <div class="throw"><label><input type="checkbox" id="thHc"${c.hc ? ' checked' : ''}> ${t('thHc')}</label></div>`;
}
$('#themeBtn').onclick = e => { e.stopPropagation(); const pop = $('#thPop'); if (pop.classList.toggle('hidden')) return; renderThemePop(); };
$('#thPop').addEventListener('click', e => {
  e.stopPropagation(); const b = e.target.closest('button'); if (!b) return;
  if (b.dataset.pal) xoTheme.set({ pal: b.dataset.pal, acc: '' });
  else if (b.dataset.mode) xoTheme.set({ mode: b.dataset.mode });
  renderThemePop();
});
$('#thPop').addEventListener('change', e => { if (e.target.id === 'thHc') xoTheme.set({ hc: e.target.checked }); });
document.addEventListener('click', () => $('#thPop').classList.add('hidden'));
document.addEventListener('keydown', e => { if (e.key === 'Escape') { $('#thPop').classList.add('hidden'); closeModal(); } });

// ---------- helpers ----------
async function api(path, opts = {}) {
  const o = { method: opts.method || (opts.body !== undefined ? 'POST' : 'GET'), headers: { 'X-Requested-With': 'submaster' }, credentials: 'same-origin' };
  if (opts.body !== undefined) { o.body = JSON.stringify(opts.body); o.headers['Content-Type'] = 'application/json'; }
  const r = await fetch('api/' + path, o);
  if (r.status === 401 && path !== 'login') { showLogin(); throw new Error('login'); }
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || r.statusText);
  return j;
}
function toast(msg, ms = 2200) { const e = $('#toast'); e.textContent = msg; e.classList.remove('hidden'); clearTimeout(e._t); e._t = setTimeout(() => e.classList.add('hidden'), ms); }
async function copy(text) { try { await navigator.clipboard.writeText(text); } catch { const a = document.createElement('textarea'); a.value = text; document.body.appendChild(a); a.select(); document.execCommand('copy'); a.remove(); } toast(t('copied')); }
function modal(html, wide) { const c = $('#modalCard'); c.className = 'card modal-card' + (wide ? ' wide' : ''); c.innerHTML = html; $('#modal').classList.remove('hidden'); return c; }
function closeModal() { $('#modal').classList.add('hidden'); $('#modalCard').innerHTML = ''; }
$('#modal').addEventListener('click', e => { if (e.target.id === 'modal') closeModal(); });
function qr(text, title) {
  const m = modal(`<h3>${esc(title || 'QR')}</h3><img class="qr" src="api/qr?text=${encodeURIComponent(text)}" alt="QR"><div class="copy"><input readonly value="${esc(text)}"><button class="btn small" id="qc">${t('copy')}</button></div><div class="actions"><button class="btn wide" id="qx">${t('close')}</button></div>`);
  m.querySelector('#qc').onclick = () => copy(text); m.querySelector('#qx').onclick = closeModal;
}
const fail = e => { if (e.message !== 'login') toast(t('error') + ': ' + e.message, 4500); };

// ---------- login ----------
function showLogin() { $('#app').classList.add('hidden'); $('#login').classList.remove('hidden'); }
$('#loginForm').onsubmit = async e => {
  e.preventDefault(); const f = new FormData(e.target); $('#loginErr').textContent = '';
  try { await api('login', { body: { user: f.get('user'), pass: f.get('pass') } }); start(); }
  catch (er) { $('#loginErr').textContent = er.message; }
};
$('#logoutBtn').onclick = async () => { await api('logout', { body: {} }).catch(() => {}); showLogin(); };

// ---------- views ----------
const views = ['dash', 'sources', 'configs', 'users', 'nodes', 'shop', 'settings'];
let S = null, view = views.includes(location.hash.slice(1)) ? location.hash.slice(1) : 'dash', cfgSrc = localStorage.getItem('submaster-cfgsrc') || '';
function goView(v) {
  view = v; location.hash = v;
  document.querySelectorAll('#tabs button').forEach(b => b.classList.toggle('active', b.dataset.view === v));
  views.forEach(x => $('#view-' + x).classList.toggle('hidden', x !== v));
  render();
  if (v === 'configs') loadConfigs();
}
document.querySelectorAll('#tabs button').forEach(b => b.onclick = () => goView(b.dataset.view));
document.addEventListener('click', e => { const g = e.target.closest('[data-go]'); if (g) goView(g.dataset.go); });

async function load() { try { S = await api('state'); render(); } catch (e) { fail(e); } }
function start() {
  $('#login').classList.add('hidden'); $('#app').classList.remove('hidden'); applyLang(); goView(view); load();
  clearInterval(window._lt); window._lt = setInterval(() => { if (document.visibilityState === 'visible' && $('#modal').classList.contains('hidden')) load(); }, 10000);
}
function render() {
  if (!S) return;
  $('#panelVer').textContent = 'v' + S.version;
  const bad = S.sources.some(s => s.enabled && s.status.lastErr);
  $('#hdrDot').classList.toggle('bad', bad);
  if (view === 'dash') renderDash();
  if (view === 'sources') renderSources();
  if (view === 'configs') renderCfgSelect();
  if (view === 'users') renderUsers();
  if (view === 'nodes') loadNodes();
  if (view === 'shop') loadShop();
  if (view === 'settings') renderSettings();
}

function srcState(s) {
  if (!s.enabled) return ['gray', t('disabled')];
  if (s.status.busy) return ['gray', t('refreshing')];
  if (s.status.lastErr) return ['bad', t('error')];
  if (s.status.lastOK) return ['ok', t('ok')];
  return ['gray', t('neverFetched')];
}
function infoText(i) {
  if (!i) return '';
  const used = (i.upload || 0) + (i.download || 0);
  return `${t('traffic')}: ${ltr(fmtB(used) + ' / ' + (i.total ? fmtB(i.total) : '∞'))}` + (i.expire ? ` · ${t('expires')}: ${ltr(date(i.expire))}` : '');
}
function srcName(s) { return `${esc(flagEmoji(s.flag))} ${esc(s.name)}`.trim(); }
function urlHost(u) { try { return new URL(u).host; } catch { return u; } }

// ---------- dashboard ----------
function renderDash() {
  const en = S.sources.filter(s => s.enabled), okN = en.filter(s => !s.status.lastErr && s.status.lastOK).length;
  $('#dSources').textContent = S.sources.length;
  $('#dSourcesSub').innerHTML = `<span class="sm-ok">${okN} ${t('ok')}</span> · <span class="sm-bad">${en.length - okN} ${t('error')}</span>`;
  const tot = S.sources.reduce((a, s) => a + s.status.count, 0), inc = S.sources.reduce((a, s) => a + s.status.included, 0);
  $('#dConfigs').textContent = inc;
  $('#dConfigsSub').textContent = `${t('included')} ${t('of')} ${tot}`;
  $('#dUsers').textContent = S.users.length;
  $('#dUsersSub').textContent = `${S.users.filter(u => u.enabled).length} ${t('enabled')}`;
  $('#dSrcList').innerHTML = S.sources.length ? S.sources.map(s => {
    const [cls, lbl] = srcState(s);
    return `<div class="sm-row"><span class="sm-dot ${cls}"></span><div class="sm-main"><b>${srcName(s)}</b><div class="muted small">${lbl} · ${t('lastFetch')} ${ago(s.status.lastTry)} · ${s.status.included}/${s.status.count} ${t('configs0')}${s.status.lastErr ? `<div class="sm-err">${esc(s.status.lastErr)}</div>` : ''}</div></div></div>`;
  }).join('') : `<div class="empty">${t('noSources')}</div>`;
  $('#dUserList').innerHTML = S.users.length ? S.users.map(u => `<div class="sm-row"><span class="sm-dot ${u.enabled ? 'ok' : 'gray'}"></span><div class="sm-main"><b>${esc(u.name)}</b><div class="muted small">${u.count} ${t('configs0')} · ${t('lastSeen')}: ${u.lastSeen ? ago(u.lastSeen) : t('never')}</div></div><div class="actions"><button class="btn small" data-copy="${esc(u.url)}">${t('copy')}</button><button class="btn small ghost" data-qr="${esc(u.url)}" data-name="${esc(u.name)}">QR</button></div></div>`).join('') : `<div class="empty">${t('noUsers')}</div>`;
}
document.addEventListener('click', e => {
  const c = e.target.closest('[data-copy]'); if (c) return copy(c.dataset.copy);
  const q = e.target.closest('[data-qr]'); if (q) return qr(q.dataset.qr, q.dataset.name);
});
$('#dRefreshAll').onclick = async () => { await api('source/refresh', { body: { id: '' } }).catch(fail); toast(t('refreshing')); setTimeout(load, 3000); };

// ---------- sources ----------
function renderSources() {
  const box = $('#srcList');
  if (!S.sources.length) { box.innerHTML = `<div class="card empty">${t('noSources')}</div>`; return; }
  box.innerHTML = S.sources.map(s => {
    const [cls, lbl] = srcState(s), st = s.status, ov = s.override || {};
    const ovTxt = [ov.address, ov.port, ov.sni && 'SNI ' + ov.sni, ov.host && 'Host ' + ov.host].filter(Boolean).join(' · ');
    return `<div class="card">
      <div class="ib-head"><div class="ib-title"><span class="sm-dot ${cls}"></span><b class="sm-name">${srcName(s)}</b><span class="pill ${cls === 'ok' ? '' : cls === 'bad' ? 'warn' : 'gray'}">${lbl}</span>${s.enabled ? '' : `<span class="pill gray">${t('disabled')}</span>`}</div>
      <div class="actions"><button class="btn small" data-act="refresh" data-id="${s.id}">${t('refreshNow')}</button><button class="btn small" data-act="cfg" data-id="${s.id}">${t('configs')}</button><button class="btn small ghost" data-act="edit" data-id="${s.id}">${t('edit')}</button><button class="btn small ghost danger" data-act="del" data-id="${s.id}">${t('del')}</button></div></div>
      <div class="sm-meta muted small">
        <span>${ltr(urlHost(s.url))}</span>
        <span>${t('lastFetch')}: ${ago(st.lastTry)}</span>
        <span>${t('lastOK')}: ${st.lastOK ? ago(st.lastOK) : t('never')}</span>
        <span>${st.included}/${st.count} ${t('included')}</span>
        ${st.info ? `<span>${infoText(st.info)}</span>` : ''}
        ${ovTxt ? `<span>→ ${ltr(ovTxt)}</span>` : ''}
        ${s.proxy ? `<span>proxy ${ltr(urlHost(s.proxy))}</span>` : ''}
      </div>
      ${st.lastErr ? `<div class="sm-err">${esc(st.lastErr)}${st.lastOK ? `<br>${t('usingCache')} ${ltr(new Date(st.lastOK * 1000).toLocaleString())}` : ''}</div>` : ''}
    </div>`;
  }).join('');
}
$('#srcList').addEventListener('click', async e => {
  const b = e.target.closest('[data-act]'); if (!b) return;
  const s = S.sources.find(x => x.id === b.dataset.id); if (!s) return;
  if (b.dataset.act === 'edit') return sourceForm(s);
  if (b.dataset.act === 'cfg') { cfgSrc = s.id; localStorage.setItem('submaster-cfgsrc', s.id); return goView('configs'); }
  if (b.dataset.act === 'del') { if (!confirm(t('confirmDel') + ' ' + s.name)) return; await api('source/delete', { body: { id: s.id } }).catch(fail); return load(); }
  if (b.dataset.act === 'refresh') {
    b.disabled = true; b.textContent = t('refreshing');
    try { const r = await api('source/refresh', { body: { id: s.id } }); toast(r.ok ? t('ok') : t('error') + ': ' + r.error, r.ok ? 2000 : 5000); } catch (er) { fail(er); }
    load();
  }
});
$('#addSource').onclick = () => sourceForm(null);

function ovFields(ov, prefix) {
  ov = ov || {};
  return `<label><span>${t('ovAddr')}</span><input name="${prefix}address" dir="ltr" value="${esc(ov.address || '')}"></label>
    <label><span>${t('ovPort')}</span><input name="${prefix}port" type="number" min="1" max="65535" dir="ltr" value="${ov.port || ''}"></label>
    <label><span>${t('ovSNI')}</span><input name="${prefix}sni" dir="ltr" value="${esc(ov.sni || '')}"></label>
    <label><span>${t('ovHost')}</span><input name="${prefix}host" dir="ltr" value="${esc(ov.host || '')}"></label>`;
}
const readOv = (f, p = '') => ({ address: (f.get(p + 'address') || '').trim(), port: +f.get(p + 'port') || 0, sni: (f.get(p + 'sni') || '').trim(), host: (f.get(p + 'host') || '').trim() });
const chk = (name, on, label) => `<label class="pitem sm-chk"><input type="checkbox" name="${name}"${on ? ' checked' : ''}> <span>${label}</span></label>`;

async function sourceForm(s) {
  await ensureCountries();
  const n = !s; s = s || { enabled: true, interval: 10, includeNew: true, selectMode: 'all', prefix: false };
  const own = s.naming || {};
  const m = modal(`<h3>${n ? t('addSource') : t('edit') + ' · ' + srcName(s)}</h3>
    <form id="sf">
      <div class="form">
        <label><span>${t('name')}</span><input name="name" required value="${esc(s.name || '')}"></label>
        <label><span>${t('flag')}</span><input name="flag" value="${esc(s.flag || '')}"></label>
      </div>
      <label><span>${t('url')}</span><input name="url" required dir="ltr" placeholder="https://panel.example.com:2096/sub/…" value="${esc(s.url || '')}"></label>
      <div class="form">
        <label><span>${t('interval')}</span><input name="interval" type="number" min="1" max="1440" value="${s.interval || 10}"></label>
        <label><span>${t('userAgent')}</span><input name="userAgent" dir="ltr" value="${esc(s.userAgent || '')}"></label>
        <label><span>${t('proxy')}</span><input name="proxy" dir="ltr" placeholder="${esc(t('proxyPh'))}" value="${esc(s.proxy || '')}"></label>
      </div>
      <label><span>${t('newCfg')}</span>${modeSelect('selectMode', modeOf(s))}</label>
      <p class="muted small">${t('newCfgHint')}</p>
      <div class="stack sm-checks">
        ${chk('enabled', s.enabled, t('enabled'))}
        ${chk('insecure', s.insecure, t('insecure'))}
      </div>
      <h4 class="sm-h4">${t('srcNaming')}</h4>
      <div class="form">
        <label><span>${t('nameMode')}</span><select name="nameMode">
          <option value=""${!s.nameMode ? ' selected' : ''}>${t('nmGlobal')}</option>
          <option value="own"${s.nameMode === 'own' ? ' selected' : ''}>${t('nmOwn')}</option>
          <option value="original"${s.nameMode === 'original' ? ' selected' : ''}>${t('nmOriginal')}</option></select></label>
        <label><span>${t('srcCountry')}</span>${countryPicker('country', s.country)}</label>
      </div>
      <div id="sfOwn" class="${s.nameMode === 'own' ? '' : 'hidden'}">
        <div class="sm-presets" data-presets="sfTpl"></div>
        <label><span>${t('nmTemplate')}</span><input name="ownTemplate" id="sfTpl" dir="auto" autocomplete="off" spellcheck="false" value="${esc(own.template || '')}"></label>
        <div class="sm-chips" data-chips="sfTpl"></div>
      </div>
      <div class="stack sm-checks">
        ${chk('countryFallback', s.countryFallback, t('countryFallback'))}
        ${chk('showInfo', !s.hideInfo, t('showInfo'))}
      </div>
      <p class="muted small">${t('legacyHint')}</p>
      <div class="form">
        <label><span>${t('prefixText')}</span><input name="prefixText" value="${esc(s.prefixText || '')}"></label>
      </div>
      <div class="stack sm-checks">${chk('prefix', s.prefix, t('prefix'))}</div>
      ${n ? '' : `<h4 class="sm-h4">${t('preview')}</h4><div id="sfPreview" class="sm-preview"></div>`}
      <h4 class="sm-h4">${t('ovTitle')}</h4><p class="muted small">${t('ovHint')}</p>
      <div class="form">${ovFields(s.override, 'ov_')}</div>
      <p class="err" id="sfErr"></p>
      <div class="actions"><button class="btn primary" type="submit">${t('save')}</button><button class="btn ghost" type="button" id="sfX">${t('cancel')}</button></div>
    </form>`, true);
  const form = m.querySelector('#sf');
  const read = () => {
    const f = new FormData(form);
    return { id: s.id || '', name: f.get('name'), flag: f.get('flag'), url: f.get('url').trim(), interval: +f.get('interval') || 10, userAgent: f.get('userAgent'), proxy: f.get('proxy'),
      prefixText: f.get('prefixText'), enabled: !!f.get('enabled'), selectMode: f.get('selectMode') === 'only' ? 'only' : 'all', includeNew: f.get('selectMode') !== 'only', prefix: !!f.get('prefix'), insecure: !!f.get('insecure'), override: readOv(f, 'ov_'),
      nameMode: f.get('nameMode') || '', naming: f.get('ownTemplate') ? { ...own, template: f.get('ownTemplate') } : null, country: f.get('country') || '',
      countryFallback: !!f.get('countryFallback'), hideInfo: !f.get('showInfo') };
  };
  const prev = debounce(async () => {
    const box = m.querySelector('#sfPreview'); if (!box) return;
    try { const r = await api('naming/preview', { body: { source: read(), limit: 30 } }); renderPreview(box, r); } catch (er) { box.textContent = er.message; }
  }, 300);
  mountNamingUI(m, prev);
  wireCountryPickers(m, () => { autoFlag(m); if (typeof prev === 'function') prev(); });
  form.addEventListener('input', prev); form.addEventListener('change', e => {
    if (e.target.name === 'nameMode') m.querySelector('#sfOwn').classList.toggle('hidden', e.target.value !== 'own');
    prev();
  });
  prev();
  m.querySelector('#sfX').onclick = closeModal;
  form.onsubmit = async e => {
    e.preventDefault();
    try { await api('source/save', { body: read() }); closeModal(); toast(t('saved')); load(); setTimeout(load, 4000); }
    catch (er) { m.querySelector('#sfErr').textContent = er.message; }
  };
}

// ---------- naming helpers ----------
const PRESETS = ['{flag} {country} | {proto}', '{flag} {country_fa} {n_fa}', '{flag} {cc}-{n} · {source}', '{flag} {country} • {sec} {net}', '{name}'];
const PHS = ['flag', 'country', 'country_fa', 'cc', 'n', 'n_fa', 'source', 'name', 'orig', 'proto', 'net', 'sec', 'sep'];
const SEPS = [' | ', ' • ', ' ─ ', ' - ', ' · '];
let CTRY = null;
async function ensureCountries() { if (!CTRY) { try { CTRY = (await api('countries')).countries; } catch { CTRY = []; } } return CTRY; }
const ctryLabel = code => { const c = (CTRY || []).find(x => x.code === code); return c ? `${c.flag} ${lang === 'fa' ? c.fa : c.en} (${c.code})` : ''; };
const normQ = q => String(q || '').toLowerCase().replace(/ي/g, 'ی').replace(/ك/g, 'ک').replace(/\u200c/g, '').trim();
function debounce(f, ms) { let h; return (...a) => { clearTimeout(h); h = setTimeout(() => f(...a), ms); }; }
function insertAt(inp, text) {
  const a = inp.selectionStart ?? inp.value.length, b = inp.selectionEnd ?? inp.value.length;
  const before = inp.value.slice(0, a), pad = before && !/\s$/.test(before) && text !== '{sep}' ? ' ' : '';
  inp.value = before + pad + text + inp.value.slice(b);
  const pos = (before + pad + text).length; inp.focus(); inp.setSelectionRange(pos, pos);
  inp.dispatchEvent(new Event('input', { bubbles: true }));
}
// mountNamingUI fills the preset buttons and placeholder chips inside root.
function mountNamingUI(root, onChange) {
  root.querySelectorAll('[data-chips]').forEach(box => {
    const inp = root.querySelector('#' + box.dataset.chips);
    box.innerHTML = PHS.map(p => `<button type="button" data-ph="${p}">{${p}}<small>${esc(t('ph_' + p))}</small></button>`).join('');
    box.onclick = e => { const b = e.target.closest('[data-ph]'); if (b) insertAt(inp, '{' + b.dataset.ph + '}'); };
  });
  root.querySelectorAll('[data-presets]').forEach(box => {
    const inp = root.querySelector('#' + box.dataset.presets);
    box.innerHTML = PRESETS.map(p => `<button type="button" data-pre="${esc(p)}">${esc(p)}</button>`).join('');
    box.onclick = e => { const b = e.target.closest('[data-pre]'); if (b) { inp.value = b.dataset.pre; inp.dispatchEvent(new Event('input', { bubbles: true })); if (onChange) onChange(); } };
  });
}
function renderPreview(box, r) {
  if (!r.items || !r.items.length) { box.innerHTML = `<p class="muted small">${t('nmNoPreview')}</p>`; return; }
  box.innerHTML = r.items.map(i => `<div class="sm-prow"><b>${esc(i.name || '—')}</b><span class="muted">${i.info ? `<span class="pill gray">${t('infoLine')}</span> ` : ''}${esc(i.orig)}</span></div>`).join('') +
    (r.total > r.items.length ? `<p class="muted small">+${r.total - r.items.length} ${t('nmMore')}</p>` : '');
}
function countryPicker(name, value) {
  return `<div class="cp"><input type="hidden" name="${name}" value="${esc(value || '')}"><input class="cp-q" type="search" autocomplete="off" placeholder="${esc(value ? t('cpSearch') : t('cpAuto'))}" value="${esc(ctryLabel(value))}"><div class="cp-list hidden"></div></div>`;
}
function wireCountryPickers(root, onChange) {
  root.querySelectorAll('.cp').forEach(cp => {
    const hid = cp.querySelector('input[type=hidden]'), q = cp.querySelector('.cp-q'), list = cp.querySelector('.cp-list');
    const show = () => {
      const s = normQ(q.value === ctryLabel(hid.value) ? '' : q.value);
      const hits = (CTRY || []).filter(c => !s || c.code.toLowerCase() === s || normQ(c.en).includes(s) || normQ(c.fa).includes(s)).slice(0, 60);
      list.innerHTML = `<button type="button" data-cc=""><small>${esc(t('cpAuto'))}</small></button>` +
        hits.map(c => `<button type="button" data-cc="${c.code}">${c.flag} ${esc(lang === 'fa' ? c.fa : c.en)} <small>${esc(lang === 'fa' ? c.en : c.fa)} · ${c.code}</small></button>`).join('');
      list.classList.remove('hidden');
    };
    q.addEventListener('focus', show); q.addEventListener('input', e => { e.stopPropagation(); show(); });
    q.addEventListener('blur', () => setTimeout(() => { list.classList.add('hidden'); if (!q.value.trim()) { hid.value = ''; } q.value = ctryLabel(hid.value); q.placeholder = t('cpAuto'); if (onChange) onChange(); }, 180));
    list.addEventListener('mousedown', e => e.preventDefault());
    list.addEventListener('click', e => {
      const b = e.target.closest('[data-cc]'); if (!b) return;
      hid.value = b.dataset.cc; q.value = ctryLabel(hid.value); list.classList.add('hidden'); q.blur(); if (onChange) onChange();
    });
  });
}

// ---------- configs ----------
let CF = null;
function renderCfgSelect() {
  const sel = $('#cfgSource');
  if (!S.sources.find(s => s.id === cfgSrc)) cfgSrc = S.sources[0] ? S.sources[0].id : '';
  const html = S.sources.map(s => `<option value="${s.id}"${s.id === cfgSrc ? ' selected' : ''}>${srcName(s)} (${s.status.included}/${s.status.count})</option>`).join('');
  if (sel.innerHTML !== html) sel.innerHTML = html;
  if (!S.sources.length) { $('#cfgList').innerHTML = `<div class="card empty">${t('pickSource')}</div>`; $('#cfgInfo').textContent = ''; }
}
$('#cfgSource').onchange = e => { cfgSrc = e.target.value; localStorage.setItem('submaster-cfgsrc', cfgSrc); loadConfigs(); };
$('#cfgSearch').oninput = () => renderConfigs();
async function loadConfigs() {
  if (!S) { setTimeout(loadConfigs, 300); return; }
  renderCfgSelect();
  if (!cfgSrc) return;
  try { CF = await api('configs?source=' + encodeURIComponent(cfgSrc)); renderConfigs(); } catch (e) { fail(e); }
}
function renderConfigs() {
  if (!CF) return;
  const st = CF.status, q = $('#cfgSearch').value.trim().toLowerCase();
  $('#cfgInfo').innerHTML = `${st.included}/${st.count} ${t('included')} · ${t('lastOK')}: ${st.lastOK ? ago(st.lastOK) : t('never')}${st.lastErr ? ` · <span class="sm-bad">${esc(st.lastErr)}</span>` : ''}`;
  const mode = modeOf(CF.source);
  $('#cfgMode').innerHTML = `<label class="sm-modepick"><span>${t('newCfg')}</span>${modeSelect('cfgMode', mode, 'cfgModeSel')}</label>`
    + (mode === 'all' && st.count > 4 && st.included * 2 < st.count ? `<div class="sm-modehint">${t('modeHint')} <button class="btn small" id="cfgModeOnly">${t('modeSwitch')}</button></div>` : '');
  const list = CF.configs.filter(c => !q || [c.remark, c.host, c.proto, c.outRemark, c.outHost].join(' ').toLowerCase().includes(q));
  if (!list.length) { $('#cfgList').innerHTML = `<div class="card empty">${t('noConfigs')}</div>`; return; }
  $('#cfgList').innerHTML = list.map(c => {
    const moved = c.outHost !== c.host || c.outPort !== c.port, renamed = c.outRemark !== c.remark;
    return `<div class="card sm-cfg${c.include ? ' on' : ''}">
      <label class="sm-inc"><input type="checkbox" data-inc="${c.id}"${c.include ? ' checked' : ''}></label>
      <div class="sm-main">
        <div class="sm-cfgtitle"><span class="pill">${esc(c.proto)}</span>${c.net && c.editable ? `<span class="pill gray">${esc(c.net)}</span>` : ''}${c.sec && c.sec !== 'none' ? `<span class="pill gray">${esc(c.sec)}</span>` : ''}${c.info ? `<span class="pill warn">${t('infoLine')}</span>` : ''}<b class="sm-name">${esc(c.outRemark || c.remark || '—')}</b></div>
        <div class="muted small sm-addr">${ltr((c.host.includes(':') ? '[' + c.host + ']' : c.host) + ':' + c.port)}${moved ? ` <span class="sm-arrow">→</span> <b>${ltr((c.outHost.includes(':') ? '[' + c.outHost + ']' : c.outHost) + ':' + c.outPort)}</b>` : ''}${renamed ? ` · ${t('original')}: ${esc(c.remark)}` : ''}</div>
      </div>
      <div class="actions"><button class="btn small ghost" data-cedit="${c.id}">${t('edit')}</button><button class="btn small ghost" data-copy="${esc(c.out)}">${t('copy')}</button></div>
    </div>`;
  }).join('');
}
$('#cfgList').addEventListener('change', async e => {
  const id = e.target.dataset.inc; if (!id) return;
  try { const r = await api('configs/include', { body: { source: cfgSrc, ids: [id], include: e.target.checked } }); if (r.stale) toast(t('staleToast'), 4000); } catch (er) { fail(er); }
  await loadConfigs(); load();
});
async function setMode(mode) {
  try { await api('configs/include', { body: { source: cfgSrc, mode } }); toast(t('saved')); } catch (er) { fail(er); }
  await loadConfigs(); load();
}
$('#cfgMode').addEventListener('change', e => { if (e.target.id === 'cfgModeSel') setMode(e.target.value); });
$('#cfgMode').addEventListener('click', e => { if (e.target.id === 'cfgModeOnly') setMode('only'); });
$('#cfgList').addEventListener('click', e => { const b = e.target.closest('[data-cedit]'); if (b) cfgForm(CF.configs.find(c => c.id === b.dataset.cedit)); });
// one request for every config of the source (not only the ones the search
// shows); it also sets the source's "new configs" choice
async function setAll(include) {
  if (!cfgSrc) return;
  try { await api('configs/include', { body: { source: cfgSrc, all: true, include } }); toast(t(include ? 'allToast' : 'noneToast'), 4500); } catch (er) { fail(er); }
  await loadConfigs(); load();
}
$('#cfgAll').onclick = () => setAll(true);
$('#cfgNone').onclick = () => setAll(false);
$('#cfgRefresh').onclick = async () => {
  if (!cfgSrc) return; const b = $('#cfgRefresh'); b.disabled = true;
  try { const r = await api('source/refresh', { body: { id: cfgSrc } }); if (!r.ok) toast(t('error') + ': ' + r.error, 5000); } catch (er) { fail(er); }
  b.disabled = false; await loadConfigs(); load();
};
async function cfgForm(c) {
  if (!c) return;
  await ensureCountries();
  const ctry = `<label><span>${t('cfgCountry')}</span>${countryPicker('country', c.countryOv)}</label>
      <p class="muted small">${t('detected')}: ${c.detected ? esc(ctryLabel(c.detected)) : t('noneDetected')}${c.country && c.country !== c.detected ? ' · ' + t('result') + ': ' + esc(ctryLabel(c.country)) : ''}</p>`;
  const btns = `<p class="err" id="cfErr"></p><div class="actions"><button class="btn primary" type="submit">${t('save')}</button><button class="btn ghost" type="button" id="cfX">${t('cancel')}</button></div>`;
  const m = modal(`<h3>${t('cfgEdit')}</h3>
    <p class="muted small">${t('original')}: <span class="pill">${esc(c.proto)}</span> ${esc(c.remark)} · ${ltr(c.host + ':' + c.port)}${c.sni ? ' · SNI ' + ltr(c.sni) : ''}${c.hostHdr ? ' · Host ' + ltr(c.hostHdr) : ''}</p>
    ${c.editable ? `<form id="cf">
      <div class="form"><label><span>${t('remark')}</span><input name="remark" placeholder="${esc(t('remarkPh'))}" value="${esc(c.remarkOv || '')}"></label>${ctry}</div>
      <div class="form">${ovFields(c.override, '')}</div>
      <p class="muted small">${t('ovHint')}</p>
      ${btns}
    </form>` : `<p class="sm-err">${t('cantEdit')}</p><form id="cf"><div class="form"><label><span>${t('remark')}</span><input name="remark" placeholder="${esc(t('remarkPh'))}" value="${esc(c.remarkOv || '')}"></label>${ctry}</div>${btns}</form>`}
    <h4 class="sm-h4">${t('result')}</h4><p class="sm-name"><b>${esc(c.outRemark)}</b></p><textarea class="ports" rows="4" readonly>${esc(c.out)}</textarea>`, true);
  wireCountryPickers(m);
  m.querySelector('#cfX').onclick = closeModal;
  m.querySelector('#cf').onsubmit = async e => {
    e.preventDefault(); const f = new FormData(e.target);
    try { await api('configs/override', { body: { source: cfgSrc, id: c.id, remark: f.get('remark') || '', country: f.get('country') || '', override: c.editable ? readOv(f) : {} } }); closeModal(); toast(t('saved')); loadConfigs(); }
    catch (er) { m.querySelector('#cfErr').textContent = er.message; }
  };
}

// ---------- users ----------
function renderUsers() {
  const box = $('#userList');
  if (!S.users.length) { box.innerHTML = `<div class="card empty">${t('noUsers')}</div>`; return; }
  box.innerHTML = S.users.map(u => `<div class="card">
    <div class="ib-head"><div class="ib-title"><span class="sm-dot ${u.enabled ? 'ok' : 'gray'}"></span><b class="sm-name">${esc(u.name)}</b><span class="pill gray">${u.count} ${t('configs0')}</span>${u.enabled ? '' : `<span class="pill warn">${t('disabled')}</span>`}</div>
      <div class="actions"><button class="btn small ghost" data-uact="prev" data-id="${u.id}">${t('preview')}</button><button class="btn small ghost" data-uact="edit" data-id="${u.id}">${t('edit')}</button><button class="btn small ghost" data-uact="tok" data-id="${u.id}">${t('newLink')}</button><button class="btn small ghost danger" data-uact="del" data-id="${u.id}">${t('del')}</button></div></div>
    <div class="sm-sub"><div class="mono sub-url">${esc(u.url)}</div><div class="actions"><button class="btn small primary" data-copy="${esc(u.url)}">${t('copy')}</button><button class="btn small" data-qr="${esc(u.url)}" data-name="${esc(u.name)}">QR</button></div></div>
    <div class="muted small sm-meta"><span>${t('lastSeen')}: ${u.lastSeen ? ago(u.lastSeen) : t('never')}</span>${u.note ? `<span>${esc(u.note)}</span>` : ''}${nodeLine(u)}</div>
    ${Object.entries(u.nodeErrs || {}).map(([nid, er]) => `<div class="sm-err">${esc(nodeNameOf(nid))}: ${esc(er)}</div>`).join('')}
  </div>`).join('');
}
function nodeNameOf(id) { const n = (S.nodes || []).find(x => x.id === id); return n ? n.name : id; }
function nodeLine(u) {
  if (!Object.values(u.nodePick || {}).some(x => x && x.length)) return '';
  const st = { off: t('stOff'), expired: t('stExpired'), traffic: t('stTraffic') }[u.nodeState];
  return `<span>${t('usedOf')}: ${ltr(fmtB(u.used) + ' / ' + (u.limit ? fmtB(u.limit) : '∞'))}</span>${u.expiry ? `<span>${t('expires')}: ${ltr(date(u.expiry))}</span>` : ''}${st ? `<span class="sm-bad">${st}</span>` : ''}`;
}
$('#userList').addEventListener('click', async e => {
  const b = e.target.closest('[data-uact]'); if (!b) return;
  const u = S.users.find(x => x.id === b.dataset.id); if (!u) return;
  if (b.dataset.uact === 'edit') return userForm(u);
  if (b.dataset.uact === 'prev') return userPreview(u);
  if (b.dataset.uact === 'del') { if (!confirm(t('confirmDel') + ' ' + u.name)) return; await api('user/delete', { body: { id: u.id } }).catch(fail); return load(); }
  if (b.dataset.uact === 'tok') { if (!confirm(t('newLinkQ'))) return; await api('user/token', { body: { id: u.id } }).catch(fail); return load(); }
});
$('#addUser').onclick = () => userForm(null);

async function userForm(u) {
  const n = !u; u = u || { enabled: true, all: true, infoMode: 'sum', pick: {} };
  const srcCfgs = {}, nodes = S.nodes || [];
  await Promise.all(S.sources.map(async s => { try { srcCfgs[s.id] = (await api('configs?source=' + s.id)).configs.filter(c => c.include); } catch { srcCfgs[s.id] = []; } }));
  const pick = JSON.parse(JSON.stringify(u.pick || {}));
  const srcMode = id => { const p = pick[id]; if (!p || !p.length) return 'none'; return p.includes('*') ? 'all' : 'pick'; };
  const m = modal(`<h3>${n ? t('addUser') : t('edit') + ' · ' + esc(u.name)}</h3>
    <form id="uf">
      <div class="form">
        <label><span>${t('name')}</span><input name="name" required value="${esc(u.name || '')}"></label>
        <label><span>${t('note')}</span><input name="note" value="${esc(u.note || '')}"></label>
        <label><span>${t('title')}</span><input name="title" value="${esc(u.title || '')}"></label>
        <label><span>${t('infoMode')}</span><select name="infoMode">
          <option value="sum"${u.infoMode === 'sum' ? ' selected' : ''}>${t('infoSum')}</option>
          <option value="none"${u.infoMode === 'none' ? ' selected' : ''}>${t('infoNone')}</option>
          ${S.sources.map(s => `<option value="src:${s.id}"${u.infoMode === 'src:' + s.id ? ' selected' : ''}>${t('infoFrom')}${srcName(s)}</option>`).join('')}
        </select></label>
        <label><span>${t('themeUser')}</span><select name="theme"><option value="">${t('themeDefault')}</option>${(S.dashThemes || []).map(x => `<option value="${esc(x.id)}"${u.theme === x.id ? ' selected' : ''}>${esc(lang === 'fa' ? x.fa : x.name)}</option>`).join('')}</select></label>
      </div>
      ${chk('enabled', u.enabled, t('enabled'))}
      ${nodes.length ? `<h4 class="sm-h4">${t('nodeAccess')}</h4><p class="muted small">${t('nodeAccessHint')}</p>
      <div class="form">
        <label><span>${t('limitGB')}</span><input name="limitGB" type="number" min="0" step="any" dir="ltr" value="${u.limit ? +(u.limit / 1073741824).toFixed(3) : ''}"></label>
        <label><span>${t('expiryDate')}</span><input name="expiry" type="date" dir="ltr" value="${u.expiry ? isoDay(u.expiry) : ''}"></label>
      </div>
      ${n ? '' : chk('resetUsage', false, t('resetUsage') + (u.used ? ` (${fmtB(u.used)})` : ''))}
      <div class="stack">${nodes.map(nd => {
        const picked = (u.nodePick || {})[nd.id] || [], ids = new Set((nd.inbounds || []).map(i => i.id));
        const gone = picked.filter(x => !ids.has(x));
        return `<div class="sm-pick"><div class="row-between"><b>${esc(flagEmoji(nd.flag))} ${esc(nd.name)}</b><span class="pill ${nd.online ? '' : 'gray'}">${nd.online ? t('nodeOnline') : t('nodeOffline')}</span></div>
          <div class="pgrid sm-pgrid" data-node="${nd.id}">${(nd.inbounds || []).map(i => `<label class="pitem"><input type="checkbox" data-ib="${esc(i.id)}"${picked.includes(i.id) ? ' checked' : ''}> <span>${ltr(ibLabel(i))}</span></label>`).join('')}${gone.map(x => `<label class="pitem"><input type="checkbox" data-ib="${esc(x)}" checked> <span>${ltr(x)} · ${t('notShared')}</span></label>`).join('')}${!(nd.inbounds || []).length && !gone.length ? `<span class="muted small">${t('nodeNoIb')}</span>` : ''}</div></div>`;
      }).join('')}</div>` : ''}
      <h4 class="sm-h4">${t('access')}</h4>
      <div class="stack sm-checks">
        <label class="pitem sm-chk"><input type="radio" name="acc" value="all"${u.all ? ' checked' : ''}> <span>${t('accessAll')}</span></label>
        <label class="pitem sm-chk"><input type="radio" name="acc" value="pick"${u.all ? '' : ' checked'}> <span>${t('accessPick')}</span></label>
      </div>
      <div id="pickBox" class="stack${u.all ? ' hidden' : ''}">
        ${S.sources.map(s => `<div class="sm-pick" data-src="${s.id}">
          <div class="row-between"><b>${srcName(s)}</b><select data-mode="${s.id}" class="sm-small-sel">
            <option value="none"${srcMode(s.id) === 'none' ? ' selected' : ''}>${t('srcNone')}</option>
            <option value="all"${srcMode(s.id) === 'all' ? ' selected' : ''}>${t('srcAll')} (${srcCfgs[s.id].length})</option>
            <option value="pick"${srcMode(s.id) === 'pick' ? ' selected' : ''}>${t('srcPick')}</option></select></div>
          <div class="pgrid sm-pgrid${srcMode(s.id) === 'pick' ? '' : ' hidden'}" data-list="${s.id}">
            ${srcCfgs[s.id].map(c => `<label class="pitem"><input type="checkbox" data-c="${c.id}"${(pick[s.id] || []).includes(c.id) ? ' checked' : ''}> <span class="sm-name">${esc(c.outRemark || c.remark)}</span><small>${esc(c.proto)}</small></label>`).join('')}
          </div></div>`).join('')}
      </div>
      <p class="err" id="ufErr"></p>
      <div class="actions"><button class="btn primary" type="submit">${t('save')}</button><button class="btn ghost" type="button" id="ufX">${t('cancel')}</button></div>
    </form>`, true);
  m.querySelector('#ufX').onclick = closeModal;
  m.querySelectorAll('input[name=acc]').forEach(r => r.onchange = () => m.querySelector('#pickBox').classList.toggle('hidden', m.querySelector('input[name=acc]:checked').value === 'all'));
  m.querySelectorAll('[data-mode]').forEach(sel => sel.onchange = () => m.querySelector(`[data-list="${sel.dataset.mode}"]`).classList.toggle('hidden', sel.value !== 'pick'));
  m.querySelector('#uf').onsubmit = async e => {
    e.preventDefault(); const f = new FormData(e.target);
    const all = f.get('acc') === 'all', p = {};
    if (!all) m.querySelectorAll('[data-mode]').forEach(sel => {
      const id = sel.dataset.mode;
      if (sel.value === 'all') p[id] = ['*'];
      else if (sel.value === 'pick') { const ids = [...m.querySelectorAll(`[data-list="${id}"] input:checked`)].map(x => x.dataset.c); if (ids.length) p[id] = ids; }
    });
    const body = { id: u.id || '', name: f.get('name'), note: f.get('note'), title: f.get('title'), theme: f.get('theme') || '', infoMode: f.get('infoMode'), enabled: !!f.get('enabled'), all, pick: p };
    if (nodes.length) {
      const np = {};
      m.querySelectorAll('[data-node]').forEach(box => { const ids = [...box.querySelectorAll('input:checked')].map(x => x.dataset.ib); if (ids.length) np[box.dataset.node] = ids; });
      const d = f.get('expiry');
      Object.assign(body, { nodePick: np, limitGB: +f.get('limitGB') || 0, expiry: d ? Math.floor(new Date(d + 'T23:59:59').getTime() / 1000) : 0, resetUsage: !!f.get('resetUsage') });
    } else Object.assign(body, { nodePick: u.nodePick || {}, limitGB: (u.limit || 0) / 1073741824, expiry: u.expiry || 0 });
    try { await api('user/save', { body }); closeModal(); toast(t('saved')); load(); }
    catch (er) { m.querySelector('#ufErr').textContent = er.message; }
  };
}
async function userPreview(u) {
  try {
    const r = await api('user/preview?id=' + u.id);
    const m = modal(`<h3>${t('preview')} · ${esc(u.name)}</h3>
      <div class="sm-sub"><div class="mono sub-url">${esc(r.url)}</div><div class="actions"><button class="btn small primary" data-copy="${esc(r.url)}">${t('copy')}</button><button class="btn small" data-qr="${esc(r.url)}" data-name="${esc(u.name)}">QR</button>${S.settings.dash && S.settings.dash.off ? '' : `<a class="btn small ghost" target="_blank" rel="noopener noreferrer" href="${esc(r.url)}?format=html">${t('openDash')}</a>`}</div></div>
      <p class="muted small">${t('plainHint')} ${r.info ? '· ' + infoText(r.info) : ''}</p>
      <div class="sm-list">${r.links.map(l => `<div class="sm-row"><div class="sm-main"><b class="sm-name">${esc(l.remark)}</b><div class="mono small sm-link">${esc(l.link)}</div></div><button class="btn small ghost" data-copy="${esc(l.link)}">${t('copy')}</button></div>`).join('') || `<div class="empty">—</div>`}</div>
      <div class="actions"><button class="btn wide" id="pvX">${t('close')}</button></div>`, true);
    m.querySelector('#pvX').onclick = closeModal;
  } catch (e) { fail(e); }
}

// ---------- settings ----------
let setFilled = false;
function renderSettings() {
  const f = $('#setForm').elements;
  if (!setFilled || !$('#setForm').contains(document.activeElement)) {
    f.title.value = S.settings.title || ''; f.updateHours.value = S.settings.updateHours || 1;
    f.subHost.value = S.settings.subHost || ''; f.separator.value = S.settings.separator || ' | '; setFilled = true;
  }
  $('#setSubBase').innerHTML = `${t('subBase')}: ${ltr(S.subBase)}`;
  renderNaming();
  renderDash();
  loadTg(false);
}
// user dashboard card
let dashFilled = false;
function renderDash() {
  const fm = $('#dashForm'); if (!fm) return;
  if (dashFilled && fm._lang === lang) return;
  if (dashFilled && fm.contains(document.activeElement)) return;
  const d = S.settings.dash || {}, apps = d.apps || {};
  fm._lang = lang;
  fm.querySelector('#dashFields').innerHTML = `
    ${chk('on', !d.off, t('dashOn'))}
    <div class="form">
      <label><span>${t('dashBrand')}</span><input name="brand" maxlength="40" dir="auto" placeholder="SubMaster" value="${esc(d.brand || '')}"></label>
      <label><span>${t('dashFooter')}</span><input name="footer" maxlength="160" dir="auto" value="${esc(d.footer || '')}"></label>
      <label><span>${t('dashTheme')}</span><select name="theme">${(S.dashThemes || []).map(x => `<option value="${esc(x.id)}"${(d.theme || 'mint') === x.id ? ' selected' : ''}>${esc(lang === 'fa' ? x.fa : x.name)}</option>`).join('')}</select></label>
      <label><span>${t('dashLang')}</span><select name="lang"><option value="">English</option><option value="fa"${d.lang === 'fa' ? ' selected' : ''}>فارسی</option></select></label>
    </div>
    ${chk('pick', !d.noPick, t('dashPick'))}
    <h4 class="sm-h4">${t('dashApps')}</h4>
    <div class="stack">${(S.dashApps || []).map(a => { const x = apps[a.id] || {}; const on = x.on === undefined || x.on === null ? a.default : x.on; return `
      <div class="sm-row"><div class="sm-main">${chk('app_' + a.id, on, `<b>${esc(a.name)}</b> <span class="muted small">${esc(a.platforms)}</span>`)}
      <input name="url_${esc(a.id)}" dir="ltr" class="mono" placeholder="${esc(a.download)}" title="${esc(t('dashAppUrl'))}" value="${esc(x.url || '')}"></div></div>`; }).join('')}</div>`;
  dashFilled = true;
}
$('#dashForm').onsubmit = async e => {
  e.preventDefault(); const f = new FormData(e.target);
  const apps = {};
  (S.dashApps || []).forEach(a => { apps[a.id] = { on: !!f.get('app_' + a.id), url: (f.get('url_' + a.id) || '').trim() }; });
  const body = { off: !f.get('on'), brand: f.get('brand'), footer: f.get('footer'), theme: f.get('theme'), lang: f.get('lang'), noPick: !f.get('pick'), apps };
  try { await api('dash', { body }); toast(t('saved')); dashFilled = false; load(); } catch (er) { fail(er); }
};
$('#tgForm').onsubmit = e => { e.preventDefault(); saveTg(); };
$('#tgForm').addEventListener('click', e => { const b = e.target.closest('[data-copy]'); if (b) { e.preventDefault(); copy(b.dataset.copy); } });
$('#setForm').onsubmit = async e => {
  e.preventDefault(); const f = e.target.elements;
  try { await api('settings', { body: { title: f.title.value, updateHours: +f.updateHours.value || 1, subHost: f.subHost.value, separator: f.separator.value } }); toast(t('saved')); setFilled = false; load(); }
  catch (er) { fail(er); }
};
// naming card
const nmForm = $('#nameForm');
nmForm.querySelector('.sm-sepsel').innerHTML = SEPS.map(x => `<option value="${esc(x)}">${esc(x.trim())}</option>`).join('');
mountNamingUI(nmForm);
let nmFilled = false;
const readNaming = () => { const f = nmForm.elements; return { template: f.template.value, sep: f.sep.value, prefix: f.prefix.value, suffix: f.suffix.value, counter: f.counter.value }; };
const nmPreview = debounce(async () => {
  try { const r = await api('naming/preview', { body: { naming: readNaming(), limit: 40 } }); renderPreview($('#nmPreview'), r); } catch (er) { $('#nmPreview').textContent = er.message; }
  nmForm.querySelectorAll('[data-pre]').forEach(b => b.classList.toggle('on', b.dataset.pre === nmForm.elements.template.value));
}, 300);
function renderNaming() {
  if (nmForm._lang !== lang) { mountNamingUI(nmForm); nmForm._lang = lang; }
  if (nmFilled && nmForm.contains(document.activeElement)) return;
  if (!nmFilled) {
    const n = S.settings.naming || {}, f = nmForm.elements;
    f.template.value = n.template || ''; f.sep.value = SEPS.includes(n.sep) ? n.sep : ' | '; f.prefix.value = n.prefix || ''; f.suffix.value = n.suffix || ''; f.counter.value = n.counter === 'name' ? 'name' : 'country';
    nmFilled = true; nmPreview();
  }
}
nmForm.addEventListener('input', nmPreview); nmForm.addEventListener('change', nmPreview);
nmForm.onsubmit = async e => {
  e.preventDefault();
  try { await api('naming', { body: readNaming() }); toast(t('saved')); nmFilled = false; load(); } catch (er) { fail(er); }
};
$('#nmClear').onclick = () => { nmForm.elements.template.value = ''; nmPreview(); };
$('#restoreFile').onchange = async e => {
  const file = e.target.files[0]; e.target.value = ''; if (!file) return;
  if (!confirm(t('restoreQ'))) return;
  try { const body = JSON.parse(await file.text()); await api('restore', { body }); toast(t('restored')); load(); }
  catch (er) { fail(er); }
};

// ---------- boot ----------
applyLang();
api('me').then(r => r.authed ? start() : showLogin()).catch(showLogin);

// ---------- nodes (v0.4.0) ----------
let NODES = [];
async function loadNodes() { try { NODES = (await api('nodes')).nodes; renderNodes(); } catch (e) { fail(e); } }
function ibLabel(i) { return `${i.tag || i.id} · ${i.protocol} ${i.port}${i.network ? ' ' + i.network : ''}${i.security && i.security !== 'none' ? '/' + i.security : ''}`; }
function renderNodes() {
  const box = $('#nodeList');
  if (!NODES.length) { box.innerHTML = `<div class="card empty">${t('noNodes')}</div>`; return; }
  box.innerHTML = NODES.map(n => {
    const cls = n.online ? 'ok' : n.lastSeen ? 'bad' : 'gray', lbl = n.online ? t('nodeOnline') : n.lastSeen ? t('nodeOffline') : t('nodeNever');
    const ibs = (n.inbounds || []).map(i => `<span class="pill gray">${ltr(ibLabel(i))}${i.tunneled ? ' · ' + t('tunneled') : ''}</span>`).join(' ');
    const cl = (n.clients || []).map(c => `<div class="sm-row"><span class="sm-dot ${c.disabled ? 'gray' : 'ok'}"></span><div class="sm-main"><b>${ltr(c.email)}</b><div class="muted small">${ltr(fmtB(c.up + c.down) + ' / ' + (c.limit ? fmtB(c.limit) : '∞'))}${c.expiry ? ' · ' + t('expires') + ': ' + ltr(date(c.expiry)) : ''}${c.disabled ? ' · ' + t('paused') + (c.reason ? ' (' + esc(c.reason) + ')' : '') : ''}</div></div><div class="actions"><button class="btn small ghost danger" data-nact="rmc" data-id="${n.id}" data-email="${esc(c.email)}">${t('removeC')}</button></div></div>`).join('');
    return `<div class="card">
      <div class="ib-head"><div class="ib-title"><span class="sm-dot ${cls}"></span><b class="sm-name">${esc(flagEmoji(n.flag))} ${esc(n.name)}</b><span class="pill ${cls === 'ok' ? '' : cls === 'bad' ? 'warn' : 'gray'}">${lbl}</span></div>
      <div class="actions"><button class="btn small" data-nact="test" data-id="${n.id}">${t('nodeTest')}</button><button class="btn small ghost" data-nact="code" data-id="${n.id}">${t('nodeCodeBtn')}</button><button class="btn small ghost" data-nact="ren" data-id="${n.id}">${t('rename')}</button><button class="btn small ghost danger" data-nact="del" data-id="${n.id}">${t('del')}</button></div></div>
      <div class="sm-meta muted small">${n.app ? `<span>${ltr(n.app + ' ' + n.ver)}</span>` : ''}${n.host ? `<span>${ltr(n.host)}</span>` : ''}${n.ip ? `<span>${ltr(n.ip)}</span>` : ''}<span>${t('nodeSeen')}: ${n.lastSeen ? ago(n.lastSeen) : t('never')}</span></div>
      ${n.lastErr ? `<div class="sm-err">${t('nodeErr')}: ${esc(n.lastErr)}</div>` : ''}
      <h4 class="sm-h4">${t('nodeShared')} (${(n.inbounds || []).length})</h4>
      <div>${ibs || `<span class="muted small">${n.lastSeen ? t('nodeNoIb') : '—'}</span>`}</div>
      ${cl ? `<h4 class="sm-h4">${t('nodeClients')} (${n.clients.length})</h4><div class="sm-list">${cl}</div>` : ''}
    </div>`;
  }).join('');
}
function showCode(code) {
  const m = modal(`<h3>${t('nodeCode')}</h3><p class="muted small">${t('nodeCodeHint')}</p><div class="copy"><input readonly dir="ltr" value="${esc(code)}"><button class="btn small" id="ncc">${t('copy')}</button></div><div class="actions"><button class="btn wide" id="ncx">${t('close')}</button></div>`);
  m.querySelector('#ncc').onclick = () => copy(code); m.querySelector('#ncx').onclick = closeModal;
}
$('#addNode').onclick = () => {
  const m = modal(`<h3>${t('addNode')}</h3><form id="nf" class="form"><label><span>${t('nodeName')}</span><input name="name" required maxlength="60" placeholder="Germany 1"></label><div class="actions"><button class="btn primary">${t('save')}</button><button class="btn ghost" type="button" id="nfx">${t('cancel')}</button></div></form>`);
  m.querySelector('#nfx').onclick = closeModal;
  m.querySelector('#nf').onsubmit = async e => { e.preventDefault(); try { const r = await api('node/add', { body: { name: new FormData(e.target).get('name') } }); showCode(r.code); loadNodes(); } catch (er) { fail(er); } };
};
$('#nodeList').addEventListener('click', async e => {
  const b = e.target.closest('[data-nact]'); if (!b) return;
  const n = NODES.find(x => x.id === b.dataset.id); if (!n) return;
  const act = b.dataset.nact;
  if (act === 'code') {
    const m = modal(`<h3>${esc(n.name)}</h3><div class="actions"><button class="btn primary" id="nc1">${t('nodeCodeBtn')}</button><button class="btn ghost danger" id="nc2">${t('nodeRenew')}</button><button class="btn ghost" id="nc3">${t('close')}</button></div>`);
    m.querySelector('#nc3').onclick = closeModal;
    m.querySelector('#nc1').onclick = async () => { try { showCode((await api('node/code', { body: { id: n.id } })).code); } catch (er) { fail(er); } };
    m.querySelector('#nc2').onclick = async () => { if (!confirm(t('nodeRenewQ'))) return; try { showCode((await api('node/code', { body: { id: n.id, renew: true } })).code); } catch (er) { fail(er); } };
    return;
  }
  if (act === 'ren') {
    await ensureCountries();
    const m = modal(`<h3>${t('nodeEditT')}</h3><form id="ne" class="form"><label><span>${t('nodeName')}</span><input name="name" required maxlength="60" value="${esc(n.name)}"></label><label><span>${t('nodeCountry')}</span>${countryPicker('country', n.country || '')}</label><label><span>${t('flag')}</span><input name="flag" value="${esc(n.flag || '')}"><small class="muted">${t('flagAuto')}</small></label><p class="err" id="neErr"></p><div class="actions"><button class="btn primary">${t('save')}</button><button class="btn ghost" type="button" id="nex">${t('cancel')}</button></div></form>`);
    wireCountryPickers(m, () => autoFlag(m));
    m.querySelector('#nex').onclick = closeModal;
    m.querySelector('#ne').onsubmit = async ev => { ev.preventDefault(); const f = new FormData(ev.target); try { await api('node/save', { body: { id: n.id, name: f.get('name'), flag: f.get('flag'), country: f.get('country') } }); closeModal(); loadNodes(); load(); } catch (er) { m.querySelector('#neErr').textContent = er.message; } };
    return;
  }
  if (act === 'del') { if (!confirm(t('nodeDelQ'))) return; await api('node/delete', { body: { id: n.id } }).catch(fail); return loadNodes(); }
  if (act === 'rmc') { if (!confirm(t('removeQ') + ' ' + b.dataset.email)) return; b.disabled = true; try { await api('node/remove', { body: { id: n.id, email: b.dataset.email } }); toast(t('ok')); } catch (er) { fail(er); } return loadNodes(); }
  if (act === 'test') {
    if (!(n.inbounds || []).length) return toast(t('nodeNoIb'), 4500);
    const m = modal(`<h3>${t('testT')} · ${esc(n.name)}</h3><p class="muted small">${t('testHint')}</p><div class="sm-list">${n.inbounds.map(i => `<label class="pitem"><input type="checkbox" value="${esc(i.id)}" checked> <span>${ltr(ibLabel(i))}</span></label>`).join('')}</div><div id="tres"></div><div class="actions"><button class="btn primary" id="tgo">${t('testMake')}</button><button class="btn ghost" id="tx">${t('close')}</button></div>`, true);
    m.querySelector('#tx').onclick = () => { closeModal(); loadNodes(); };
    m.querySelector('#tgo').onclick = async ev => {
      const ids = [...m.querySelectorAll('input:checked')].map(x => x.value); if (!ids.length) return;
      ev.target.disabled = true; ev.target.textContent = '…';
      try {
        const r = await api('node/test', { body: { id: n.id, inbounds: ids } });
        m.querySelector('#tres').innerHTML = `<h4 class="sm-h4">${t('testLinks')}</h4>` + (r.links.length ? r.links.map(l => `<div class="copy"><input readonly dir="ltr" value="${esc(l)}"><button class="btn small" data-copy="${esc(l)}">${t('copy')}</button><button class="btn small ghost" data-qr="${esc(l)}" data-name="sm-test">QR</button></div>`).join('') : '<p class="muted">—</p>');
      } catch (er) { fail(er); }
      ev.target.disabled = false; ev.target.textContent = t('testMake');
    };
  }
});
setInterval(() => { if (view === 'nodes' && document.visibilityState === 'visible' && $('#modal').classList.contains('hidden')) loadNodes(); }, 5000);

// ---------- v0.7.0: flag follows the country picked ----------
// The flag field fills itself from the country when it is empty or still
// holds a country code / flag (a custom emoji is left alone).
function autoFlag(root) {
  const fl = root.querySelector('input[name=flag]'), cc = root.querySelector('.cp input[name=country]');
  if (!fl || !cc || !cc.value) return;
  const v = fl.value.trim();
  const isFlag = /^[a-z]{2}$/i.test(v) || /^(\uD83C[\uDDE6-\uDDFF]){2}$/.test(v);
  if (!v || isFlag) fl.value = cc.value;
}

// ---------- v0.7.0: shop ----------
Object.assign(T.en, {
  shopTab: 'Shop', shopHint: 'Sell plans in your Telegram bot: customers pick a plan, pay card to card and send the receipt; an admin approves it in the bot (or here) and the customer gets the service at once.',
  shopSet: 'Shop settings', shopOn: 'Sell in the bot (everyone who is not an admin sees the shop)', shopWelcome: 'Welcome text (empty = default)', shopPay: 'Payment details shown with every invoice (card number, owner …)',
  shopSupport: 'Support (e.g. @myadmin)', shopCur: 'Currency', shopTrial: 'Free trial, once per Telegram account', trialGB: 'Trial traffic, GB', trialHours: 'Trial length, hours',
  planNodes: 'Nodes (none ticked = all nodes)', allNodes: 'All nodes', plans: 'Plans', addPlan: 'Add plan', noPlansYet: 'No plans yet.', planName: 'Plan name', planGB: 'Traffic, GB (0 = unlimited)', planDays: 'Days (0 = no expiry)', planPrice: 'Price',
  planOff: 'Hidden (not for sale)', editPlan: 'Edit plan', orders: 'Orders', noOrders: 'No orders yet.', approve: 'Approve', reject: 'Reject', ordQ: 'Approve this order? The customer gets the service now.', rejQ: 'Reject this order?',
  st_wait: 'waiting for receipt', st_pending: 'waiting for approval', st_done: 'approved', st_rejected: 'rejected', st_cancelled: 'cancelled', 'st_pending-busy': 'approving…',
  renewOf: 'renew', shopNoBot: 'The Telegram bot is not working yet: set it up in Settings first.', customers: 'customers', unlimitedW: 'unlimited', noExp: 'no expiry', daysW: 'days',
  tgBackup: 'Send a backup to the admins every … hours (0 = off)', tgBackupHint: 'The same file as Settings → Backup; restore it there.', tgBackupLast: 'last', tgBackupNow: 'Send a backup now',
  nodeCountry: 'Country (for config names)', flagAuto: 'Empty = the country’s flag. You may put any emoji.'
});
Object.assign(T.fa, {
  shopTab: 'فروش', shopHint: 'فروش پلن در بات تلگرام: مشتری پلن را انتخاب می‌کند، کارت‌به‌کارت پرداخت می‌کند و رسید را می‌فرستد؛ مدیر در بات (یا همین‌جا) تأیید می‌کند و سرویس همان لحظه برای مشتری ارسال می‌شود.',
  shopSet: 'تنظیمات فروش', shopOn: 'فروش در بات (هر کسی که مدیر نیست فروشگاه را می‌بیند)', shopWelcome: 'متن خوش‌آمد (خالی = پیش‌فرض)', shopPay: 'اطلاعات پرداخت که با هر فاکتور نشان داده می‌شود (شماره کارت، نام صاحب کارت …)',
  shopSupport: 'پشتیبانی (مثلاً ‎@myadmin)', shopCur: 'واحد پول', shopTrial: 'تست رایگان، یک بار برای هر حساب تلگرام', trialGB: 'حجم تست، گیگابایت', trialHours: 'مدت تست، ساعت',
  planNodes: 'نودها (هیچ‌کدام تیک نخورد = همه نودها)', allNodes: 'همه نودها', plans: 'پلن‌ها', addPlan: 'افزودن پلن', noPlansYet: 'هنوز پلنی نیست.', planName: 'نام پلن', planGB: 'حجم، گیگابایت (۰ = نامحدود)', planDays: 'روز (۰ = بدون انقضا)', planPrice: 'قیمت',
  planOff: 'مخفی (فروخته نمی‌شود)', editPlan: 'ویرایش پلن', orders: 'سفارش‌ها', noOrders: 'هنوز سفارشی نیست.', approve: 'تأیید', reject: 'رد', ordQ: 'این سفارش تأیید شود؟ سرویس همین الان برای مشتری ارسال می‌شود.', rejQ: 'این سفارش رد شود؟',
  st_wait: 'منتظر رسید', st_pending: 'منتظر تأیید', st_done: 'تأیید شد', st_rejected: 'رد شد', st_cancelled: 'لغو شد', 'st_pending-busy': 'در حال تأیید…',
  renewOf: 'تمدید', shopNoBot: 'بات تلگرام هنوز کار نمی‌کند؛ اول در تنظیمات راهش بیندازید.', customers: 'مشتری', unlimitedW: 'نامحدود', noExp: 'بدون انقضا', daysW: 'روز',
  tgBackup: 'ارسال بکاپ برای مدیرها هر … ساعت (۰ = خاموش)', tgBackupHint: 'همان فایل تنظیمات ← پشتیبان‌گیری؛ از همان‌جا بازگردانی کنید.', tgBackupLast: 'آخرین', tgBackupNow: 'ارسال بکاپ الان',
  nodeCountry: 'کشور (برای نام کانفیگ‌ها)', flagAuto: 'خالی = پرچم همان کشور. هر ایموجی دیگری هم می‌شود گذاشت.'
});
let SHOP = null, shopNodes = [], shopFilled = false;
const money = n => (+n || 0).toLocaleString('en-US');
async function loadShop() {
  try { const [r, n] = await Promise.all([api('shop'), api('nodes')]); SHOP = r; shopNodes = n.nodes || []; renderShop(); } catch (e) { fail(e); }
}
function nodeChecks(name, picked) {
  if (!shopNodes.length) return '';
  return `<div class="sm-list">${shopNodes.map(n => `<label class="pitem"><input type="checkbox" name="${name}" value="${esc(n.id)}"${(picked || []).includes(n.id) ? ' checked' : ''}> <span>${esc(flagEmoji(n.flag))} ${esc(n.name)}</span></label>`).join('')}</div>`;
}
function nodeNames(ids) { return ids && ids.length ? ids.map(id => { const n = shopNodes.find(x => x.id === id); return n ? `${flagEmoji(n.flag)} ${n.name}` : id; }).join('، ') : t('allNodes'); }
function renderShop() {
  if (!SHOP) return;
  const sh = SHOP.shop, cur = sh.currency || '';
  $('#shopWarn').innerHTML = SHOP.botOK ? '' : `<div class="card sm-err">${t('shopNoBot')}</div>`;
  const fm = $('#shopForm');
  if (!shopFilled || fm._lang !== lang || !fm.contains(document.activeElement)) {
    fm._lang = lang;
    $('#shopFields').innerHTML = `
      ${chk('on', sh.on, t('shopOn'))}
      <p class="muted small">${SHOP.bot ? ltr(SHOP.bot) + ' · ' : ''}${SHOP.customers} ${t('customers')}</p>
      <div class="form">
        <label><span>${t('shopWelcome')}</span><textarea name="welcome" rows="2" dir="auto">${esc(sh.welcome || '')}</textarea></label>
        <label><span>${t('shopPay')}</span><textarea name="payText" rows="3" dir="auto">${esc(sh.payText || '')}</textarea></label>
        <label><span>${t('shopSupport')}</span><input name="support" dir="auto" value="${esc(sh.support || '')}"></label>
        <label><span>${t('shopCur')}</span><input name="currency" dir="auto" value="${esc(cur)}"></label>
      </div>
      ${chk('trialOn', sh.trialOn, t('shopTrial'))}
      <div class="form"><label><span>${t('trialGB')}</span><input name="trialGB" type="number" min="0" step="0.1" value="${sh.trialGB}"></label><label><span>${t('trialHours')}</span><input name="trialHours" type="number" min="1" max="720" value="${sh.trialHours}"></label></div>
      ${shopNodes.length ? `<p class="small">${t('planNodes')}</p>${nodeChecks('trialNodes', sh.trialNodes)}` : ''}
      <div class="actions"><button class="btn primary">${t('save')}</button></div>`;
    shopFilled = true;
  }
  const pl = sh.plans || [];
  $('#planList').innerHTML = pl.length ? pl.map((p, i) => `<div class="sm-row"><span class="sm-dot ${p.off ? 'gray' : 'ok'}"></span><div class="sm-main"><b>${esc(p.name)}</b>
      <div class="muted small">${p.gb ? ltr(p.gb + ' GB') : t('unlimitedW')} · ${p.days ? p.days + ' ' + t('daysW') : t('noExp')} · ${ltr(money(p.price))} ${esc(cur)} · ${esc(nodeNames(p.nodes))}${p.off ? ' · ' + t('planOff') : ''}</div></div>
      <div class="actions"><button class="btn small ghost" data-pl="up" data-i="${i}">↑</button><button class="btn small ghost" data-pl="down" data-i="${i}">↓</button><button class="btn small" data-pl="edit" data-i="${i}">${t('edit')}</button><button class="btn small ghost danger" data-pl="del" data-i="${i}">${t('del')}</button></div></div>`).join('')
    : `<p class="muted">${t('noPlansYet')}</p>`;
  const os = sh.orders || [];
  $('#orderList').innerHTML = os.length ? os.map(o => `<div class="sm-row"><span class="sm-dot ${o.state === 'done' ? 'ok' : o.state === 'pending' ? 'warn' : o.state === 'rejected' ? 'bad' : 'gray'}"></span><div class="sm-main"><b>${esc(o.tgName)}</b> <span class="pill ${o.state === 'pending' ? 'warn' : 'gray'}">${t('st_' + o.state)}</span>
      <div class="muted small">${esc(o.planName)}${o.renew ? ' · ' + t('renewOf') : ''} · ${ltr(money(o.price))} ${esc(cur)} · ${ltr(new Date(o.created * 1000).toLocaleString())} · ${ltr(String(o.tg))}</div></div>
      ${o.state === 'pending' ? `<div class="actions"><button class="btn small primary" data-od="ok" data-id="${o.id}">${t('approve')}</button><button class="btn small ghost danger" data-od="no" data-id="${o.id}">${t('reject')}</button></div>` : ''}</div>`).join('')
    : `<p class="muted">${t('noOrders')}</p>`;
}
$('#shopForm').onsubmit = async e => {
  e.preventDefault(); const f = new FormData(e.target);
  const body = { on: !!f.get('on'), welcome: f.get('welcome') || '', payText: f.get('payText') || '', support: f.get('support') || '', currency: f.get('currency') || '',
    trialOn: !!f.get('trialOn'), trialGB: +f.get('trialGB') || 0, trialHours: +f.get('trialHours') || 0, trialNodes: f.getAll('trialNodes') };
  try { SHOP = await api('shop', { body }); toast(t('saved')); shopFilled = false; renderShop(); } catch (er) { fail(er); }
};
function planModal(p) {
  p = p || { name: '', gb: 30, days: 30, price: 0, nodes: [], off: false };
  const m = modal(`<h3>${p.id ? t('editPlan') : t('addPlan')}</h3><form id="pf" class="form">
    <label><span>${t('planName')}</span><input name="name" required maxlength="40" dir="auto" value="${esc(p.name)}"></label>
    <label><span>${t('planGB')}</span><input name="gb" type="number" min="0" step="0.1" value="${p.gb}"></label>
    <label><span>${t('planDays')}</span><input name="days" type="number" min="0" max="3650" value="${p.days}"></label>
    <label><span>${t('planPrice')} (${esc(SHOP.shop.currency || '')})</span><input name="price" type="number" min="0" value="${p.price}"></label>
    ${shopNodes.length ? `<div><p class="small">${t('planNodes')}</p>${nodeChecks('nodes', p.nodes)}</div>` : ''}
    ${chk('off', p.off, t('planOff'))}
    <p class="err" id="pfErr"></p><div class="actions"><button class="btn primary">${t('save')}</button><button class="btn ghost" type="button" id="pfx">${t('cancel')}</button></div></form>`);
  m.querySelector('#pfx').onclick = closeModal;
  m.querySelector('#pf').onsubmit = async ev => {
    ev.preventDefault(); const f = new FormData(ev.target);
    const plan = { id: p.id || '', name: f.get('name'), gb: +f.get('gb') || 0, days: Math.round(+f.get('days') || 0), price: Math.round(+f.get('price') || 0), nodes: f.getAll('nodes'), off: !!f.get('off') };
    try { await api('shop/plan', { body: { plan } }); closeModal(); loadShop(); } catch (er) { m.querySelector('#pfErr').textContent = er.message; }
  };
}
$('#addPlan').onclick = () => planModal();
$('#ordRefresh').onclick = () => loadShop();
$('#planList').addEventListener('click', async e => {
  const b = e.target.closest('[data-pl]'); if (!b) return;
  const p = SHOP.shop.plans[+b.dataset.i]; if (!p) return;
  const act = b.dataset.pl;
  if (act === 'edit') return planModal(p);
  if (act === 'del' && !confirm(t('del') + ' ' + p.name + '?')) return;
  try { await api('shop/plan', { body: act === 'del' ? { plan: { id: p.id }, delete: true } : { plan: { id: p.id }, move: act === 'up' ? -1 : 1 } }); loadShop(); } catch (er) { fail(er); }
});
$('#orderList').addEventListener('click', async e => {
  const b = e.target.closest('[data-od]'); if (!b) return;
  const ok = b.dataset.od === 'ok';
  if (!confirm(ok ? t('ordQ') : t('rejQ'))) return;
  b.disabled = true;
  try { await api('shop/order', { body: { id: b.dataset.id, ok } }); toast(t('ok')); } catch (er) { fail(er); }
  loadShop();
});
setInterval(() => { if (view === 'shop' && document.visibilityState === 'visible' && $('#modal').classList.contains('hidden') && !$('#shopForm').contains(document.activeElement)) loadShop(); }, 15000);
