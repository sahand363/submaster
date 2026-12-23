package main

// The user dashboard (v0.3.0): a web page on the user's own subscription
// link. A browser opening the link (Accept: text/html, not a VPN app's
// User-Agent) or any request with ?format=html gets the page; apps keep
// getting the subscription exactly as before.
//
// Themes: every dash/themes/<id>.css starts with a header line
//
//	/* theme: gold | layout: compact | mode: dark | name: Gold | fa: طلایی */
//
// and scopes its rules with [data-theme=<id>]. All theme files are joined
// into one stylesheet at start-up, so a theme is added by dropping a file in
// dash/themes/ (plus any images it uses, served from the same folder);
// nothing in Go changes. layout picks one of the layouts in base.css
// ("stacked" or "compact"); mode is "both" (light + dark) or "dark" / "light"
// (one look only: the page hides its light/dark button).

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"mime"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

//go:embed dash
var dashFS embed.FS

// ---------- settings ----------

// DashSettings: Settings → User dashboard.
type DashSettings struct {
	Off    bool                `json:"off,omitempty"`    // dashboard switched off (apps unaffected)
	Brand  string              `json:"brand,omitempty"`  // "" = SubMaster
	Footer string              `json:"footer,omitempty"` // "" = built-in tagline per language
	Theme  string              `json:"theme,omitempty"`  // default theme ("" = mint)
	Lang   string              `json:"lang,omitempty"`   // default page language ("" = en)
	NoPick bool                `json:"noPick,omitempty"` // users may not switch the theme
	Apps   map[string]*DashApp `json:"apps,omitempty"`   // per app: shown, own download URL
}

type DashApp struct {
	On  *bool  `json:"on,omitempty"`  // nil = the app's default
	URL string `json:"url,omitempty"` // own download link (e.g. a mirror reachable from Iran)
}

// ---------- apps ----------

type dashAppDef struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Platforms string `json:"platforms"`
	Download  string `json:"download"`
	Default   bool   `json:"default"`
	add       func(sub, name string) string
}

var dashApps = []dashAppDef{
	{"v2rayng", "v2rayNG", "Android", "https://github.com/2dust/v2rayNG/releases/latest", true,
		func(s, n string) string {
			return "v2rayng://install-sub?url=" + url.QueryEscape(s) + "%23" + url.QueryEscape(n)
		}},
	{"hiddify", "Hiddify", "Android · iOS · Windows · macOS · Linux", "https://github.com/hiddify/hiddify-app/releases/latest", true,
		func(s, n string) string { return "hiddify://import/" + s + "#" + url.PathEscape(n) }},
	{"streisand", "Streisand", "iOS", "https://apps.apple.com/app/streisand/id6450534064", true,
		func(s, n string) string { return "streisand://import/" + s + "#" + url.PathEscape(n) }},
	{"v2box", "V2Box", "iOS · macOS", "https://apps.apple.com/app/v2box-v2ray-client/id6446814690", true,
		func(s, n string) string {
			return "v2box://install-sub?url=" + url.QueryEscape(s) + "&name=" + url.QueryEscape(n)
		}},
	{"happ", "Happ", "Android · iOS · Windows · macOS", "https://apps.apple.com/app/happ-proxy-utility/id6504287215", false,
		func(s, n string) string { return "happ://add/" + s }},
	{"nekobox", "NekoBox", "Android", "https://github.com/MatsuriDayo/NekoBoxForAndroid/releases/latest", false, nil},
}

func (d DashSettings) appOn(def dashAppDef) bool {
	if x := d.Apps[def.ID]; x != nil && x.On != nil {
		return *x.On
	}
	return def.Default
}

// ---------- themes ----------

type dashTheme struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	NameFA string `json:"fa"`
	Layout string `json:"layout"` // stacked | compact
	Mode   string `json:"mode"`   // both | dark | light
}

var (
	dashThemes []dashTheme
	dashCSS    []byte // base.css + every theme
	dashTpl    *template.Template
	dashETag   string
)

func init() {
	base, _ := dashFS.ReadFile("dash/base.css")
	var css bytes.Buffer
	css.Write(base)
	files, _ := fs.Glob(dashFS, "dash/themes/*.css")
	sort.Strings(files)
	for _, f := range files {
		b, _ := dashFS.ReadFile(f)
		th := parseThemeHeader(strings.TrimSuffix(path.Base(f), ".css"), string(b))
		dashThemes = append(dashThemes, th)
		css.WriteString("\n/* ---- " + path.Base(f) + " ---- */\n")
		css.Write(b)
	}
	// mint first: it is the default
	sort.SliceStable(dashThemes, func(i, j int) bool { return dashThemes[i].ID == "mint" && dashThemes[j].ID != "mint" })
	dashCSS = css.Bytes()
	dashTpl = template.Must(template.New("page.html").Funcs(template.FuncMap{
		"icon": dashIcon,
	}).ParseFS(dashFS, "dash/page.html"))
}

func parseThemeHeader(id, css string) dashTheme {
	th := dashTheme{ID: id, Name: id, Layout: "stacked", Mode: "both"}
	line, _, _ := strings.Cut(css, "\n")
	line = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "/*"), "*/"))
	for _, part := range strings.Split(line, "|") {
		k, v, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "name":
			th.Name = v
		case "fa":
			th.NameFA = v
		case "layout":
			if v == "compact" || v == "stacked" {
				th.Layout = v
			}
		case "mode":
			if v == "dark" || v == "light" {
				th.Mode = v
			}
		}
	}
	if th.NameFA == "" {
		th.NameFA = th.Name
	}
	return th
}

func findTheme(id string) (dashTheme, bool) {
	for _, t := range dashThemes {
		if t.ID == id {
			return t, true
		}
	}
	return dashTheme{}, false
}

// ---------- who gets the page ----------

// vpnClients: User-Agent parts of subscription apps; these always get the
// subscription even if they send Accept: text/html.
var vpnClients = []string{"v2rayng", "v2rayn", "hiddify", "streisand", "v2box", "sing-box", "singbox", "sfa/", "sfi/", "sfm/",
	"clash", "mihomo", "stash", "nekobox", "nekoray", "happ", "foxray", "shadowrocket", "quantumult", "surge", "loon",
	"karing", "throne", "v2raytun", "incy", "furious", "oneclick", "onexray", "v2ray", "xray", "okhttp", "dart:io"}

func isVPNClient(ua string) bool {
	ua = strings.ToLower(ua)
	for _, c := range vpnClients {
		if strings.Contains(ua, c) {
			return true
		}
	}
	return false
}

// wantsDashboard: ?format=html always; any other format= never; otherwise a
// browser (Accept: text/html) that is not a known VPN app.
func wantsDashboard(r *http.Request) bool {
	if f := r.URL.Query().Get("format"); f != "" {
		return f == "html"
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html") && !isVPNClient(r.UserAgent())
}

// ---------- assets ----------

const dashCSP = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// serveDashAsset serves <subPath>_/<file> (css, js, font, theme images).
func (a *App) serveDashAsset(w http.ResponseWriter, r *http.Request, name string) {
	var b []byte
	var err error
	switch {
	case name == "dash.css":
		b = dashCSS
	case name == "vazirmatn.woff2":
		b, err = webFS.ReadFile("web/fonts/vazirmatn.woff2")
	case name == "dash.js" || name == "boot.js" || (strings.HasPrefix(name, "themes/") && !strings.HasSuffix(name, ".css")):
		if strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		b, err = dashFS.ReadFile("dash/" + name)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := mime.TypeByExtension(path.Ext(name))
	if ct == "" {
		ct = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	if r.URL.Query().Get("v") != "" {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=3600")
	}
	if r.Method == "HEAD" {
		return
	}
	_, _ = w.Write(b)
}

// ---------- QR ----------

// qrSVG: a QR code as a small SVG (one path, 2-module quiet zone).
func qrSVG(text string) (string, error) {
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return "", err
	}
	q.DisableBorder = true
	bm := q.Bitmap()
	n := len(bm)
	var p strings.Builder
	for y, row := range bm {
		for x := 0; x < len(row); x++ {
			if !row[x] {
				continue
			}
			s := x
			for x < len(row) && row[x] {
				x++
			}
			fmt.Fprintf(&p, "M%d %dh%dv1h-%dz", s+2, y+2, x-s, x-s)
		}
	}
	w := n + 4
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges" class="qr-svg" role="img" aria-label="QR"><rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="%s"/></svg>`, w, w, w, w, p.String()), nil
}

func serveQR(w http.ResponseWriter, r *http.Request, text string) {
	svg, err := qrSVG(text)
	if err != nil {
		http.Error(w, "QR too long", http.StatusRequestEntityTooLarge)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	if r.Method != "HEAD" {
		_, _ = w.Write([]byte(svg))
	}
}

// ---------- the page ----------

var dashText = map[string]map[string]string{
	"en": {
		"subscription": "Subscription", "vpnSub": "VPN Subscription", "trafficUsage": "Traffic usage", "left": "left",
		"active": "Active", "expired": "Expired", "limited": "Traffic used up", "disabled": "Disabled",
		"expires": "Expires", "expiresOn": "Expires on", "expiresIn": "Expires in", "noExpiry": "Never expires", "unlimited": "Unlimited",
		"upload": "Upload", "download": "Download", "days": "days", "day": "day", "inDays": "in %s days", "inDay": "in 1 day", "today": "today",
		"agoDays": "%s days ago", "agoDay": "1 day ago",
		"daily": "Daily Usage", "d7": "7 Days", "d30": "30 Days", "d90": "90 Days", "noHistory": "Daily history starts once your app has used the link.",
		"subLink": "Subscription link", "subHint": "Add this link to your app so every config updates by itself.",
		"copy": "Copy", "copied": "Copied", "qr": "QR", "close": "Close", "scan": "Scan to connect", "configLink": "Config link",
		"configs": "Configs", "configsHint": "Single configs, if your app cannot use the subscription link.",
		"apps": "Apps", "addToApp": "Add to app", "dl": "Download", "language": "Language", "theme": "Theme", "mode": "Light / dark",
		"footer": "Secure, private, unlimited.", "disabledHint": "This subscription is switched off. Contact your provider.",
		"noInfo": "Traffic and expiry are not reported for this subscription.",
	},
	"fa": {
		"subscription": "اشتراک", "vpnSub": "اشتراک VPN", "trafficUsage": "مصرف ترافیک", "left": "باقی‌مانده",
		"active": "فعال", "expired": "منقضی شده", "limited": "حجم تمام شده", "disabled": "غیرفعال",
		"expires": "انقضا", "expiresOn": "تاریخ انقضا", "expiresIn": "روزهای باقی‌مانده", "noExpiry": "بدون انقضا", "unlimited": "نامحدود",
		"upload": "آپلود", "download": "دانلود", "days": "روز", "day": "روز", "inDays": "%s روز دیگر", "inDay": "۱ روز دیگر", "today": "امروز",
		"agoDays": "%s روز پیش", "agoDay": "۱ روز پیش",
		"daily": "مصرف روزانه", "d7": "۷ روز", "d30": "۳۰ روز", "d90": "۹۰ روز", "noHistory": "تاریخچه روزانه از اولین استفاده اپ از لینک شروع می‌شود.",
		"subLink": "لینک اشتراک", "subHint": "این لینک را در اپ خود اضافه کنید تا همه کانفیگ‌ها خودکار به‌روز شوند.",
		"copy": "کپی", "copied": "کپی شد", "qr": "QR", "close": "بستن", "scan": "برای اتصال اسکن کنید", "configLink": "لینک کانفیگ",
		"configs": "کانفیگ‌ها", "configsHint": "کانفیگ‌های تکی، اگر اپ شما لینک اشتراک را نمی‌پذیرد.",
		"apps": "اپلیکیشن‌ها", "addToApp": "افزودن به اپ", "dl": "دانلود", "language": "زبان", "theme": "پوسته", "mode": "روشن / تیره",
		"footer": "امن، خصوصی، نامحدود.", "disabledHint": "این اشتراک غیرفعال است. با پشتیبانی تماس بگیرید.",
		"noInfo": "حجم و انقضای این اشتراک گزارش نمی‌شود.",
	},
}

type dashThemeOpt struct {
	dashTheme
	Label string
	Sel   bool
}

type dashTile struct{ Icon, Label, Value string }

type dashChart struct {
	Days   int
	Label  string
	Active bool
	Bars   template.HTML // svg
	YTicks []string      // top → bottom
	XTicks []dashXTick
	Empty  bool
}

type dashXTick struct {
	Pos   string // percent from the start
	Label string
}

type dashCfg struct {
	I          int
	Name, Link string
}

type dashAppOut struct {
	ID, Name, Initial, Platforms string
	Add                          template.URL
	Download                     string
}

type dashPage struct {
	Lang, Dir        string
	FA               bool
	T                map[string]string
	V                string // asset version
	Assets           string // <subPath>_/
	Brand, Footer    string
	Theme            dashTheme
	Themes           []dashThemeOpt
	ThemeMap         string
	Pick             bool
	Langs            [][2]string
	Name             string
	Status, StatusTx string
	HasInfo          bool
	Unlimited        bool
	UsedNum, UsedU   string
	Total            string
	Pct              int
	PctTx            string
	RingLen          string
	Left             string
	NoExpiry         bool
	ExpDate          string
	ExpDateAlt       string
	ExpIn            string
	Tiles            []dashTile
	Charts           []dashChart
	ShowLinks        bool
	SubURL           string
	SubShort         string
	QR               template.HTML
	Configs          []dashCfg
	ConfigCount      string
	Apps             []dashAppOut
}

// subURLFor: the link as the user knows it.
func (a *App) subURLFor(st *State, u *User, r *http.Request) string {
	base := a.subBase(st)
	if strings.Contains(base, "SERVER_IP") && r != nil && r.Host != "" {
		base = a.scheme() + "://" + r.Host + a.cfg.SubPath
	}
	return base + u.Token
}

func pickLang(r *http.Request, d DashSettings) string {
	for _, v := range []string{r.URL.Query().Get("lang"), cookieVal(r, "smd_lang"), d.Lang} {
		if v == "en" || v == "fa" {
			return v
		}
	}
	return "en"
}

func pickTheme(r *http.Request, d DashSettings, u *User) dashTheme {
	c := []string{r.URL.Query().Get("theme")}
	if !d.NoPick {
		c = append(c, cookieVal(r, "smd_theme"))
	}
	c = append(c, u.Theme, d.Theme, "mint")
	for _, id := range c {
		if t, ok := findTheme(id); ok && id != "" {
			return t
		}
	}
	return dashThemes[0]
}

func cookieVal(r *http.Request, name string) string {
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}
	return ""
}

// buildDash puts together everything the page shows.
func (a *App) buildDash(st *State, u *User, r *http.Request, now time.Time) dashPage {
	d := st.Settings.Dash
	lang := pickLang(r, d)
	fa := lang == "fa"
	T := dashText[lang]
	f := dfmt{fa: fa, loc: time.Local}
	th := pickTheme(r, d, u)
	p := dashPage{Lang: lang, Dir: "ltr", FA: fa, T: T, V: version, Assets: a.cfg.SubPath + "_/",
		Brand: orDefault(strings.TrimSpace(d.Brand), "SubMaster"), Footer: orDefault(strings.TrimSpace(d.Footer), T["footer"]),
		Theme: th, Pick: !d.NoPick, Name: u.Name, Langs: [][2]string{{"en", "English"}, {"fa", "فارسی"}}}
	if fa {
		p.Dir = "rtl"
	}
	maps := []string{}
	for _, t := range dashThemes {
		lb := t.Name
		if fa {
			lb = t.NameFA
		}
		p.Themes = append(p.Themes, dashThemeOpt{t, lb, t.ID == th.ID})
		maps = append(maps, t.ID+":"+t.Layout+":"+t.Mode)
	}
	p.ThemeMap = strings.Join(maps, ",")

	cfgs, used := a.BuildUser(st, u, nil)
	info := a.userInfoFor(u, used)
	if u.Enabled {
		a.recordUsage(u, used, info)
	}
	var up, down, total, expire int64
	if info != nil {
		p.HasInfo = true
		up, down, total, expire = info.Upload, info.Download, info.Total, info.Expire
	}
	usedB := up + down
	p.UsedNum, p.UsedU = f.bytesParts(usedB)
	p.Unlimited = total <= 0
	if p.Unlimited {
		p.Total, p.Left, p.PctTx = "∞", T["unlimited"], "∞"
	} else {
		p.Total = f.total(total)
		pct := float64(usedB) / float64(total) * 100
		p.Pct = int(math.Min(100, math.Round(pct)))
		if usedB > 0 && p.Pct == 0 {
			p.Pct = 1
		}
		p.PctTx = f.int(p.Pct) + "%"
		if fa {
			p.PctTx = "٪" + f.int(p.Pct)
		}
		left := total - usedB
		if left < 0 {
			left = 0
		}
		p.Left = f.bytes(left) + " " + T["left"]
	}
	p.RingLen = strconv.FormatFloat(339.292*float64(p.Pct)/100, 'f', 2, 64)

	expDays := ""
	p.NoExpiry = expire <= 0
	if p.NoExpiry {
		p.ExpDate, expDays = T["noExpiry"], "∞"
	} else {
		et := time.Unix(expire, 0)
		p.ExpDate = f.date(et)
		if fa {
			p.ExpDateAlt = et.In(time.Local).Format("2006-01-02")
		}
		secs := expire - now.Unix()
		days := int(math.Ceil(float64(secs) / 86400))
		switch {
		case secs <= 0:
			ago := int(math.Floor(float64(-secs) / 86400))
			if ago == 1 {
				p.ExpIn = T["agoDay"]
			} else if ago < 1 {
				p.ExpIn = T["today"]
			} else {
				p.ExpIn = fmt.Sprintf(T["agoDays"], f.int(ago))
			}
			expDays = f.int(0) + " " + T["days"]
		case days == 1:
			p.ExpIn, expDays = T["inDay"], f.int(1)+" "+T["day"]
		default:
			p.ExpIn, expDays = fmt.Sprintf(T["inDays"], f.int(days)), f.int(days)+" "+T["days"]
		}
	}
	switch {
	case !u.Enabled:
		p.Status = "disabled"
	case expire > 0 && expire <= now.Unix():
		p.Status = "expired"
	case total > 0 && usedB >= total:
		p.Status = "limited"
	default:
		p.Status = "active"
	}
	p.StatusTx = T[p.Status]
	p.Tiles = []dashTile{{"upload", T["upload"], f.bytes(up)}, {"download", T["download"], f.bytes(down)}, {"calendar", T["expiresIn"], expDays}}

	for i, n := range []int{7, 30, 90} {
		vals, days := a.usage.Daily(u.ID, n, now)
		c := renderChart(vals, days, f)
		c.Days, c.Label, c.Active = n, T["d"+strconv.Itoa(n)], i == 0
		p.Charts = append(p.Charts, c)
	}

	p.ShowLinks = u.Enabled
	if p.ShowLinks {
		p.SubURL = a.subURLFor(st, u, r)
		p.SubShort = shortURL(p.SubURL)
		if svg, err := qrSVG(p.SubURL); err == nil {
			p.QR = template.HTML(svg) // generated here: digits and fixed markup only
		}
		for i, c := range cfgs {
			p.Configs = append(p.Configs, dashCfg{i, c.Link.Remark(), c.Link.String()})
		}
		p.ConfigCount = f.int(len(p.Configs))
		name := orDefault(u.Title, st.Settings.Title)
		for _, def := range dashApps {
			if !d.appOn(def) {
				continue
			}
			o := dashAppOut{ID: def.ID, Name: def.Name, Initial: strings.ToUpper(def.Name[:1]), Platforms: def.Platforms, Download: def.Download}
			if x := d.Apps[def.ID]; x != nil && safeHTTP(x.URL) {
				o.Download = x.URL
			}
			if def.add != nil {
				o.Add = template.URL(def.add(p.SubURL, name)) // built from escaped parts
			}
			p.Apps = append(p.Apps, o)
		}
	}
	return p
}

func safeHTTP(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// shortURL: "host/…/end" for the compact hero.
func shortURL(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	p := u.Path
	if len(p) > 14 {
		p = "/…" + p[len(p)-8:]
	}
	return u.Host + p
}

// renderChart draws the bars of one range as SVG (the axis labels are HTML
// so they stay readable however wide the chart is).
func renderChart(vals []int64, days []time.Time, f dfmt) dashChart {
	n := len(vals)
	var max int64
	for _, v := range vals {
		if v > max {
			max = v
		}
	}
	c := dashChart{Empty: max == 0}
	// axis: 0, step, 2*step with a round step in the unit of the maximum
	unit, uname := int64(1<<30), "GB"
	switch {
	case max < 1<<20:
		unit, uname = 1<<10, "KB"
	case max < 1<<30:
		unit, uname = 1<<20, "MB"
	}
	if f.fa {
		uname = map[string]string{"GB": "گیگ", "MB": "مگ", "KB": "کیلو"}[uname]
	}
	step := niceStep(float64(max) / float64(unit) / 2)
	top := step * 2 * float64(unit)
	if top <= 0 {
		top = float64(1 << 30)
		step = 0.5
	}
	fs := func(v float64) string {
		s := strconv.FormatFloat(v, 'f', -1, 64)
		return f.num(s) + " " + uname
	}
	c.YTicks = []string{fs(step * 2), fs(step), f.num("0")}

	const H = 100.0
	W := float64(n) * 10
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="bars" viewBox="0 0 %.0f %.0f" preserveAspectRatio="none" aria-hidden="false" role="img">`, W, H)
	for _, y := range []float64{0, H / 2} {
		fmt.Fprintf(&b, `<line class="grid" x1="0" x2="%.0f" y1="%.2f" y2="%.2f" vector-effect="non-scaling-stroke"/>`, W, y+0.5, y+0.5)
	}
	fmt.Fprintf(&b, `<line class="base" x1="0" x2="%.0f" y1="%.2f" y2="%.2f" vector-effect="non-scaling-stroke"/>`, W, H-0.5, H-0.5)
	bw := 6.0
	if n > 40 {
		bw = 7.0
	}
	for i, v := range vals {
		if v <= 0 {
			continue
		}
		h := float64(v) / top * H
		if h < 1.5 {
			h = 1.5
		}
		x := float64(i)*10 + (10-bw)/2
		fmt.Fprintf(&b, `<rect class="col" x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="1"><title>%s · %s</title></rect>`,
			x, H-h, bw, h, template.HTMLEscapeString(f.date(days[i])), template.HTMLEscapeString(f.bytes(v)))
	}
	b.WriteString(`</svg>`)
	c.Bars = template.HTML(b.String()) // numbers and our own escaped labels only

	every := int(math.Ceil(float64(n) / 15))
	if every < 1 {
		every = 1
	}
	for i := n - 1; i >= 0; i -= every {
		c.XTicks = append([]dashXTick{{strconv.FormatFloat((float64(i)+0.5)/float64(n)*100, 'f', 3, 64), f.dayOfMonth(days[i])}}, c.XTicks...)
	}
	return c
}

// niceStep: 1, 2 or 5 × 10^k, at least v.
func niceStep(v float64) float64 {
	if v <= 0 {
		return 0
	}
	e := math.Pow(10, math.Floor(math.Log10(v)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*e >= v-1e-12 {
			return m * e
		}
	}
	return 10 * e
}

// serveDash writes the page.
func (a *App) serveDash(w http.ResponseWriter, r *http.Request, st *State, u *User) {
	p := a.buildDash(st, u, r, time.Now())
	var buf bytes.Buffer
	if err := dashTpl.Execute(&buf, p); err != nil {
		http.Error(w, "page error", 500)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Vary", "Accept, User-Agent, Cookie")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", dashCSP)
	if r.Method == "HEAD" {
		return
	}
	_, _ = w.Write(buf.Bytes())
}

// ---------- icons ----------

var dashIcons = map[string]string{
	"upload":   `<path d="M12 16V4m0 0-5 5m5-5 5 5"/><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3"/>`,
	"download": `<path d="M12 4v12m0 0-5-5m5 5 5-5"/><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3"/>`,
	"calendar": `<rect x="3.5" y="5" width="17" height="15" rx="2.5"/><path d="M3.5 10h17M8 3v4m8-4v4"/>`,
	"calplus":  `<rect x="3.5" y="5" width="17" height="15" rx="2.5"/><path d="M3.5 10h17M8 3v4m8-4v4M12 13v4m-2-2h4"/>`,
	"link":     `<path d="M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1"/><path d="M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1"/>`,
	"copy":     `<rect x="8" y="8" width="12" height="12" rx="2.5"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/>`,
	"qr":       `<rect x="4" y="4" width="6" height="6" rx="1"/><rect x="14" y="4" width="6" height="6" rx="1"/><rect x="4" y="14" width="6" height="6" rx="1"/><path d="M14 14h2v2h-2zM18 18h2v2h-2zM14 18h2M18 14h2"/>`,
	"apps":     `<rect x="4" y="4" width="7" height="7" rx="2"/><rect x="13" y="4" width="7" height="7" rx="2"/><rect x="4" y="13" width="7" height="7" rx="2"/><rect x="13" y="13" width="7" height="7" rx="2"/>`,
	"chart":    `<path d="M5 20V14M10 20V9M15 20v-7M20 20V5"/>`,
	"globe":    `<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.5 2.6 3.5 5.4 3.5 8.5s-1 5.9-3.5 8.5c-2.5-2.6-3.5-5.4-3.5-8.5s1-5.9 3.5-8.5z"/>`,
	"sun":      `<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>`,
	"moon":     `<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"/>`,
	"palette":  `<path d="M12 3.5a8.5 8.5 0 0 0 0 17c1.2 0 1.8-.9 1.8-1.8 0-1.2-1-1.6-1-2.6 0-.9.7-1.6 1.6-1.6h2.1a4 4 0 0 0 4-4c0-4-3.8-7-8.5-7z"/><circle cx="7.5" cy="11" r="1"/><circle cx="10" cy="7.5" r="1"/><circle cx="14.5" cy="7.5" r="1"/>`,
	"chev":     `<path d="m7 10 5 5 5-5"/>`,
	"check":    `<path d="m5 12.5 4.5 4.5L19 7.5"/>`,
	"shield":   `<path d="M12 3 19.5 6v5.5c0 4.6-3.1 8.2-7.5 9.5-4.4-1.3-7.5-4.9-7.5-9.5V6z"/>`,
}

func dashIcon(name string) template.HTML {
	return template.HTML(`<svg class="i i-` + name + `" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + dashIcons[name] + `</svg>`)
}

// ---------- panel API ----------

// apiDash saves Settings → User dashboard.
func (a *App) apiDash(w http.ResponseWriter, r *http.Request) {
	var in DashSettings
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Brand, in.Footer = strings.TrimSpace(in.Brand), strings.TrimSpace(in.Footer)
	if len([]rune(in.Brand)) > 40 || len([]rune(in.Footer)) > 160 {
		jsonErr(w, 400, "brand or footer too long")
		return
	}
	if _, ok := findTheme(in.Theme); !ok {
		in.Theme = ""
	}
	if in.Lang != "fa" {
		in.Lang = ""
	}
	apps := map[string]*DashApp{}
	for _, def := range dashApps {
		x := in.Apps[def.ID]
		if x == nil {
			continue
		}
		x.URL = strings.TrimSpace(x.URL)
		if x.URL != "" && !safeHTTP(x.URL) {
			jsonErr(w, 400, def.Name+": the download link must start with http:// or https://")
			return
		}
		if x.On != nil && *x.On == def.Default {
			x.On = nil
		}
		if x.On != nil || x.URL != "" {
			apps[def.ID] = x
		}
	}
	in.Apps = apps
	if len(in.Apps) == 0 {
		in.Apps = nil
	}
	if err := a.store.Update(func(st *State) error { st.Settings.Dash = in; return nil }); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true})
}
