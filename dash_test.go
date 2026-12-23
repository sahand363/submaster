package main

import (
	"encoding/base64"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	uaChrome  = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Mobile Safari/537.36"
	accHTML   = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	testToken = "tok0123456789abcdefghijklmnop"
)

func TestWantsDashboard(t *testing.T) {
	cases := []struct {
		ua, accept, query string
		want              bool
	}{
		{uaChrome, accHTML, "", true},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0) AppleWebKit/605.1.15 Version/17.0 Mobile/15E148 Safari/604.1", accHTML, "", true},
		{uaChrome, accHTML, "format=plain", false},
		{uaChrome, accHTML, "format=base64", false},
		{uaChrome, "*/*", "", false},
		{"curl/8.5", "*/*", "", false},
		{"curl/8.5", "*/*", "format=html", true},
		{"v2rayNG/1.9.16", accHTML, "", false},
		{"HiddifyNext/2.5.7 (android) like ClashMeta v2ray sing-box", accHTML, "", false},
		{"Streisand/1.6 CFNetwork", accHTML, "", false},
		{"V2Box/3.2", accHTML, "", false},
		{"sing-box 1.10.1", accHTML, "", false},
		{"SFA/1.10 (sing-box)", accHTML, "", false},
		{"ClashMetaForAndroid/2.10", accHTML, "", false},
		{"clash-verge/v1.7", accHTML, "", false},
		{"NekoBox/Android/1.3.4", accHTML, "", false},
		{"Happ/2.7.0", accHTML, "", false},
		{"FoXray/3.1", accHTML, "", false},
		{"Shadowrocket/2070 CFNetwork/1494", accHTML, "", false},
		{"v2rayN/7.0", accHTML, "", false},
		{"okhttp/4.12.0", accHTML, "", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/sub/x?"+c.query, nil)
		r.Header.Set("User-Agent", c.ua)
		r.Header.Set("Accept", c.accept)
		if got := wantsDashboard(r); got != c.want {
			t.Errorf("UA %q accept %q query %q: got %v, want %v", c.ua, c.accept, c.query, got, c.want)
		}
	}
}

func TestUsageRecorderDeltas(t *testing.T) {
	u := OpenUsage(t.TempDir())
	u.loc = time.UTC
	d0 := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	GB := int64(1 << 30)
	if !u.Record("a", 10*GB, "s", d0) { // first snapshot: baseline only
		t.Fatal("first snapshot not taken")
	}
	if u.Record("a", 11*GB, "s", d0.Add(30*time.Minute)) {
		t.Fatal("second snapshot within the hour was taken")
	}
	u.Record("a", 11*GB, "s", d0.Add(time.Hour))     // +1 GB on the 20th
	u.Record("a", 13*GB, "s", d0.Add(26*time.Hour))  // +2 GB on the 21st
	u.Record("a", 1*GB, "s", d0.Add(27*time.Hour))   // upstream reset: new baseline, nothing added
	u.Record("a", 3*GB, "s", d0.Add(28*time.Hour))   // +2 GB on the 21st
	u.Record("a", 50*GB, "s2", d0.Add(50*time.Hour)) // another source set: new baseline
	u.Record("a", 51*GB, "s2", d0.Add(51*time.Hour)) // +1 GB on the 22nd
	vals, days := u.Daily("a", 7, d0.Add(52*time.Hour))
	want := []int64{0, 0, 0, 0, GB, 4 * GB, GB}
	for i := range want {
		if vals[i] != want[i] {
			t.Fatalf("day %d (%s): got %d, want %d (all %v)", i, days[i].Format("01-02"), vals[i], want[i], vals)
		}
	}
	if days[6].Format("2006-01-02") != "2026-12-22" {
		t.Fatalf("last day %s", days[6])
	}
	if err := u.Flush(); err != nil {
		t.Fatal(err)
	}
	u2 := OpenUsage(strings.TrimSuffix(u.path, "/usage.json"))
	u2.loc = time.UTC
	if v, _ := u2.Daily("a", 7, d0.Add(52*time.Hour)); v[5] != 4*GB {
		t.Fatalf("usage.json not reloaded: %v", v)
	}
	// history is pruned after usageKeepDays
	u2.Record("a", 52*GB, "s2", d0.Add(time.Duration(usageKeepDays+5)*24*time.Hour))
	if _, ok := u2.users["a"].Days["2026-12-20"]; ok {
		t.Fatal("old day not pruned")
	}
	if v, _ := u2.Daily("nobody", 30, d0); len(v) != 30 || v[29] != 0 {
		t.Fatal("unknown user must give zeros")
	}
}

func TestJalali(t *testing.T) {
	for _, c := range [][6]int{{2024, 3, 20, 1403, 1, 1}, {2027, 1, 7, 1405, 10, 17}, {2026, 12, 24, 1405, 10, 3}, {2025, 3, 21, 1404, 1, 1}} {
		y, m, d := gregorianToJalali(c[0], c[1], c[2])
		if y != c[3] || m != c[4] || d != c[5] {
			t.Errorf("%v: got %d/%d/%d", c[:3], y, m, d)
		}
	}
	f := dfmt{fa: true, loc: time.UTC}
	if s := f.bytes(10136122818); s != "۹٫۴۴ گیگابایت" {
		t.Errorf("fa bytes %q", s)
	}
	if s := (dfmt{loc: time.UTC}).bytes(569 << 20); s != "569 MB" {
		t.Errorf("en bytes %q", s)
	}
}

func TestThemesRegistered(t *testing.T) {
	want := map[string][2]string{"mint": {"stacked", "both"}, "gold": {"compact", "dark"}, "emerald": {"compact", "dark"}}
	if len(dashThemes) != len(want) || dashThemes[0].ID != "mint" {
		t.Fatalf("themes %+v", dashThemes)
	}
	for _, th := range dashThemes {
		w := want[th.ID]
		if th.Layout != w[0] || th.Mode != w[1] || th.NameFA == "" {
			t.Errorf("theme %+v", th)
		}
		if !strings.Contains(string(dashCSS), "[data-theme="+th.ID+"]") {
			t.Errorf("theme %s not in dash.css", th.ID)
		}
	}
}

// testApp: one source with two configs and the given userinfo, one user.
func testApp(t *testing.T, info *UserInfo, mut func(*State)) *App {
	t.Helper()
	dir := t.TempDir()
	a, err := NewApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.SubPath, a.cfg.Port, a.cfg.PublicHost = "/s3cret/", 2096, "sub.example.com"
	links := []string{
		"vless://11111111-2222-3333-4444-555555555555@1.2.3.4:443?security=tls&type=ws#DE-1",
		"trojan://pass@5.6.7.8:443?security=tls#\"><img src=x onerror=alert(1)>",
	}
	cfgs := ParseConfigs(links)
	src := &Source{ID: "s1", Name: "Up", URL: "http://x", Enabled: true, Configs: map[string]*ConfigSet{}}
	for _, c := range cfgs {
		src.Configs[c.ID] = &ConfigSet{Include: true}
	}
	err = a.store.Update(func(st *State) error {
		st.Sources = []*Source{src}
		st.Users = []*User{{ID: "u1", Name: "us63637", Token: testToken, Enabled: true, All: true, InfoMode: "sum"}}
		if mut != nil {
			mut(st)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	r := a.rtGet("s1")
	r.Configs, r.Info = cfgs, info
	return a
}

func get(t *testing.T, a *App, path, ua, accept string) (*http.Response, string) {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("User-Agent", ua)
	r.Header.Set("Accept", accept)
	w := httptest.NewRecorder()
	a.SubRoutes().ServeHTTP(w, r)
	b, _ := io.ReadAll(w.Result().Body)
	return w.Result(), string(b)
}

func TestDashboardStates(t *testing.T) {
	now := time.Now().Unix()
	GB := int64(1 << 30)
	cases := []struct {
		name string
		info *UserInfo
		mut  func(*State)
		want []string
	}{
		{"active", &UserInfo{Upload: 63 << 20, Download: 505 << 20, Total: 10 * GB, Expire: now + 30*86400 - 60},
			nil, []string{"st-active", ">Active<", "10.00 GB", "(in 30 days)", "left", `width: 6%`}},
		{"unlimited", &UserInfo{Upload: GB, Download: GB}, nil,
			[]string{"st-active", "∞", "Unlimited", "Never expires"}},
		{"expired", &UserInfo{Download: GB, Total: 10 * GB, Expire: now - 3*86400 - 60}, nil,
			[]string{"st-expired", ">Expired<", "3 days ago"}},
		{"limited", &UserInfo{Download: 10 * GB, Total: 10 * GB, Expire: now + 5*86400}, nil,
			[]string{"st-limited", "Traffic used up", "100%"}},
		{"noinfo", nil, nil, []string{"st-active", "not reported", "∞"}},
		{"disabled", &UserInfo{Total: 10 * GB}, func(st *State) { st.Users[0].Enabled = false },
			[]string{"st-disabled", ">Disabled<", "switched off"}},
	}
	for _, c := range cases {
		a := testApp(t, c.info, c.mut)
		resp, body := get(t, a, "/s3cret/"+testToken, uaChrome, accHTML)
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
			t.Fatalf("%s: status %d %s", c.name, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		if resp.Header.Get("Content-Security-Policy") == "" {
			t.Errorf("%s: no CSP", c.name)
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: page lacks %q", c.name, w)
			}
		}
		if c.name == "disabled" {
			if strings.Contains(body, testToken) {
				t.Error("disabled page shows the link")
			}
			// apps still get 404, as before
			if resp, _ := get(t, a, "/s3cret/"+testToken, "v2rayNG/1.9", "*/*"); resp.StatusCode != 404 {
				t.Errorf("disabled user sub: %d", resp.StatusCode)
			}
		} else if !strings.Contains(body, "https://sub.example.com:2096/s3cret/"+testToken) && !strings.Contains(body, "http://sub.example.com:2096/s3cret/"+testToken) {
			t.Errorf("%s: sub link missing", c.name)
		}
	}
}

func TestDashboardPersianAndThemes(t *testing.T) {
	a := testApp(t, &UserInfo{Download: 569 << 20, Total: 10 << 30, Expire: time.Date(2027, 1, 7, 12, 0, 0, 0, time.Local).Unix()}, nil)
	_, body := get(t, a, "/s3cret/"+testToken+"?lang=fa&theme=gold", uaChrome, accHTML)
	for _, w := range []string{`dir="rtl"`, `lang="fa"`, "۱۷ دی ۱۴۰۵", "۵۶۹", "مگابایت", `data-theme="gold"`, `data-layout="compact"`, "vazirmatn.woff2"} {
		if !strings.Contains(body, w) {
			t.Errorf("fa page lacks %q", w)
		}
	}
	// per-user theme, then the admin default, then the visitor's own choice (cookie)
	a2 := testApp(t, nil, func(st *State) { st.Settings.Dash.Theme = "emerald" })
	if _, b := get(t, a2, "/s3cret/"+testToken, uaChrome, accHTML); !strings.Contains(b, `data-theme="emerald"`) {
		t.Error("default theme not used")
	}
	a3 := testApp(t, nil, func(st *State) { st.Settings.Dash.Theme = "emerald"; st.Users[0].Theme = "gold" })
	if _, b := get(t, a3, "/s3cret/"+testToken, uaChrome, accHTML); !strings.Contains(b, `data-theme="gold"`) {
		t.Error("user theme not used")
	}
	r := httptest.NewRequest("GET", "/s3cret/"+testToken, nil)
	r.Header.Set("Accept", accHTML)
	r.AddCookie(&http.Cookie{Name: "smd_theme", Value: "mint"})
	w := httptest.NewRecorder()
	a3.SubRoutes().ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `data-theme="mint"`) {
		t.Error("visitor's theme not used")
	}
	// assets
	for _, p := range []string{"dash.css", "dash.js", "boot.js", "vazirmatn.woff2", "themes/gold-silk.svg", "themes/emerald-waves.svg"} {
		if resp, b := get(t, a, "/s3cret/_/"+p+"?v=1", uaChrome, "*/*"); resp.StatusCode != 200 || len(b) < 100 {
			t.Errorf("asset %s: %d", p, resp.StatusCode)
		}
	}
	for _, p := range []string{"page.html", "base.css", "themes/gold.css", "../web.go", "themes/../page.html"} {
		if resp, _ := get(t, a, "/s3cret/_/"+p, uaChrome, "*/*"); resp.StatusCode != 404 {
			t.Errorf("asset %s served: %d", p, resp.StatusCode)
		}
	}
}

func TestDashboardEscaping(t *testing.T) {
	a := testApp(t, &UserInfo{Total: 1 << 30}, func(st *State) {
		st.Users[0].Name = `<script>alert("x")</script>`
		st.Settings.Dash.Brand = `"><b onmouseover=x>`
		st.Settings.Dash.Footer = `</footer><script>1</script>`
		st.Settings.Title = `t"&<>`
	})
	_, body := get(t, a, "/s3cret/"+testToken, uaChrome, accHTML)
	for _, bad := range []string{`<script>alert`, `<b onmouseover`, `<script>1`, `<img src=x`} {
		if strings.Contains(body, bad) {
			t.Errorf("unescaped %q in page", bad)
		}
	}
	if !strings.Contains(body, "&lt;script&gt;alert") || !strings.Contains(body, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Error("escaped user data not shown")
	}
	if !strings.Contains(body, `href="v2rayng://install-sub?url=http%3A%2F%2Fsub.example.com%3A2096%2Fs3cret%2F`+testToken+`%23t%22%26%3C%3E"`) {
		t.Error("v2rayNG deep link wrong")
	}
	if strings.Contains(body, "#ZgotmplZ") {
		t.Error("a deep link was blocked by html/template")
	}
}

func TestDashboardClientsAndFormats(t *testing.T) {
	a := testApp(t, &UserInfo{Total: 1 << 30}, nil)
	// a VPN app gets the subscription even with Accept: text/html
	resp, body := get(t, a, "/s3cret/"+testToken, "v2rayNG/1.9.16", accHTML)
	dec, err := base64.StdEncoding.DecodeString(body)
	if resp.StatusCode != 200 || err != nil || !strings.Contains(string(dec), "vless://") {
		t.Fatalf("client got %d %q", resp.StatusCode, body)
	}
	if resp.Header.Get("Subscription-Userinfo") == "" || resp.Header.Get("Profile-Title") == "" {
		t.Error("client headers missing")
	}
	// format=plain in a browser keeps working
	if _, b := get(t, a, "/s3cret/"+testToken+"?format=plain", uaChrome, accHTML); !strings.HasPrefix(b, "vless://") {
		t.Errorf("format=plain: %q", b)
	}
	// format=html forces the page
	if resp, b := get(t, a, "/s3cret/"+testToken+"?format=html", "v2rayNG/1.9.16", "*/*"); !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || !strings.Contains(b, "<!doctype html>") {
		t.Error("format=html did not give the page")
	}
	// dashboard switched off: browsers get the subscription, assets are gone
	_ = a.store.Update(func(st *State) error { st.Settings.Dash.Off = true; return nil })
	if resp, _ := get(t, a, "/s3cret/"+testToken, uaChrome, accHTML); strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Error("dashboard off but page served")
	}
	if resp, _ := get(t, a, "/s3cret/_/dash.css", uaChrome, "*/*"); resp.StatusCode != 404 {
		t.Error("assets served with dashboard off")
	}
}

func TestQREndpoint(t *testing.T) {
	a := testApp(t, nil, nil)
	for _, q := range []string{"?format=qr", "?format=qr&i=0", "?format=qr&i=1"} {
		resp, body := get(t, a, "/s3cret/"+testToken+q, uaChrome, "*/*")
		if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/svg+xml" {
			t.Fatalf("%s: %d %s", q, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		var doc struct {
			XMLName xml.Name `xml:"svg"`
			ViewBox string   `xml:"viewBox,attr"`
			Path    struct {
				D string `xml:"d,attr"`
			} `xml:"path"`
		}
		if err := xml.Unmarshal([]byte(body), &doc); err != nil {
			t.Fatalf("%s: not valid SVG: %v", q, err)
		}
		f := strings.Fields(doc.ViewBox)
		if len(f) != 4 {
			t.Fatalf("viewBox %q", doc.ViewBox)
		}
		w, _ := strconv.Atoi(f[2])
		h, _ := strconv.Atoi(f[3])
		if w != h || (w-4-21)%4 != 0 || len(doc.Path.D) < 100 {
			t.Fatalf("%s: odd QR viewBox %q", q, doc.ViewBox)
		}
	}
	if resp, _ := get(t, a, "/s3cret/"+testToken+"?format=qr&i=9", uaChrome, "*/*"); resp.StatusCode != 404 {
		t.Error("out-of-range config QR")
	}
	if resp, _ := get(t, a, "/s3cret/wrongtoken0123456789?format=qr", uaChrome, "*/*"); resp.StatusCode != 404 {
		t.Error("QR for an unknown token")
	}
}

// TestDashServe serves a demo dashboard for screenshots (SMD_SERVE=:port).
func TestDashServe(t *testing.T) {
	addr := os.Getenv("SMD_SERVE")
	if addr == "" {
		t.Skip("set SMD_SERVE to serve a demo dashboard")
	}
	now := time.Now()
	a := testApp(t, &UserInfo{Upload: 66886451, Download: 529530880, Total: 10 << 30, Expire: now.Add(30*24*time.Hour - time.Minute).Unix()}, func(st *State) {
		st.Settings.Dash.Brand = "SecureVPN"
	})
	a.usage.loc = time.Local
	MB := int64(1 << 20)
	day := map[int]int64{15: 480 * MB, 9: 90 * MB, 7: 110 * MB, 6: 120 * MB, 4: 620 * MB, 3: 210 * MB, 2: 1950 * MB, 1: 130 * MB, 20: 300 * MB, 33: 700 * MB, 45: 1200 * MB, 60: 400 * MB, 75: 900 * MB}
	x := &userUsage{Days: map[string]int64{}, LastT: now.Unix(), Last: 596417331, Sig: "sum:s1"}
	for d, v := range day {
		x.Days[now.AddDate(0, 0, -d+1).Format("2006-01-02")] = v
	}
	a.usage.users["u1"] = x
	t.Logf("serving on %s", addr)
	srv := &http.Server{Addr: addr, Handler: a.SubRoutes()}
	go func() { time.Sleep(100 * time.Second); _ = srv.Close() }()
	_ = srv.ListenAndServe()
}
