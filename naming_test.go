package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderName(t *testing.T) {
	v := map[string]string{"flag": "🇩🇪", "country": "Germany", "country_fa": "آلمان", "cc": "DE", "source": "XRay One", "proto": "VLESS", "net": "WS", "sec": "TLS", "n": "2", "n_fa": "۲"}
	cases := []struct{ tpl, want string }{
		{"{flag} {country} | {proto}", "🇩🇪 Germany | VLESS"},
		{"{flag} {country_fa} {n_fa}", "🇩🇪 آلمان ۲"},
		{"{flag} {cc}-{n} · {source}", "🇩🇪 DE-2 · XRay One"},
		{"{flag} {country} • {sec} {net}", "🇩🇪 Germany • TLS WS"},
		{"{flag} {country}{sep}{proto}", "🇩🇪 Germany | VLESS"},
		{"{unknown} {cc}", "{unknown} DE"},
	}
	for _, c := range cases {
		if got := RenderName(Naming{Template: c.tpl}, v); got != c.want {
			t.Errorf("%q: got %q want %q", c.tpl, got, c.want)
		}
	}
	if got := RenderName(Naming{Template: "{cc}{sep}{proto}", Sep: " • ", Prefix: "⚡ ", Suffix: " [{n}]"}, v); got != "⚡ DE • VLESS [2]" {
		t.Errorf("prefix/suffix: %q", got)
	}
}

func TestRenderNameEmptyCollapse(t *testing.T) {
	v := map[string]string{"proto": "Trojan", "source": "A"}
	cases := []struct{ tpl, want string }{
		{"{flag} {country} | {proto}", "Trojan"},
		{"{flag} {cc}-{n} · {source}", "A"},
		{"{proto} ({cc}) [{n}] | {source}", "Trojan | A"},
		{"{flag} {country} • {sec} {net}", ""},
		{"{proto} | {cc} - {n} | {source}", "Trojan | A"},
		{"{proto}  ·  {cc} | {source}", "Trojan  ·  A"},
	}
	for _, c := range cases {
		if got := RenderName(Naming{Template: c.tpl}, v); got != c.want {
			t.Errorf("%q: got %q want %q", c.tpl, got, c.want)
		}
	}
}

func TestDetectCountry(t *testing.T) {
	cases := map[string]string{
		"🇩🇪 Server 1":                        "DE",
		"fast 🇳🇱 then 🇩🇪":                    "NL",
		"DE-reality-10GB📊":                   "DE",
		"Germany 2":                          "DE",
		"germany-vless":                      "DE",
		"سرور آلمان ۲":                       "DE",
		"ايران":                              "IR",
		"ترکیه‌ای":                           "",
		"Frankfurt TLS":                      "DE",
		"New Jersey 1":                       "US",
		"BUS line":                           "",
		"US-1":                               "US",
		"USA fast":                           "US",
		"UK 3":                               "GB",
		"10GB left":                          "",
		"20GB 🇫🇷":                            "FR",
		"vless WS TLS":                       "",
		"SS 1":                               "",
		"Netherlands / Germany":              "NL",
		"Amsterdam":                          "NL",
		"مالی":                               "",
		"Mali":                               "ML",
		"Germanyx":                           "",
		"سرور هلند":                          "NL",
		"x-ray TR":                           "TR",
		"🏳️ free":                            "",
		"Server in United States of America": "US",
	}
	for in, want := range cases {
		if got := DetectCountry(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestCleanName(t *testing.T) {
	cases := map[string]string{
		"🇩🇪 DE-reality-10GB📊":               "DE-reality",
		"Ali | 25.5GB | 20D":                "Ali",
		"Main - 📊 10GB - ⏳ 12 روز مانده":    "Main",
		"سرور اصلی | حجم باقی‌مانده ۱۰ گیگ": "سرور اصلی",
		"Germany 2":      "Germany 2",
		"x-ray fast":     "x-ray fast",
		"remaining: 3GB": "",
		"fast 20D":       "fast",
	}
	for in, want := range cases {
		if got := cleanName(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func cfgs(t *testing.T, lines ...string) []*Config { return ParseConfigs(lines) }

func namesOf(st *State, configs map[string][]*Config) map[string]string {
	nums := computeNumbers(st, func(id string) []*Config { return configs[id] })
	out := map[string]string{}
	for _, s := range st.Sources {
		for _, c := range configs[s.ID] {
			set := s.Configs[c.ID]
			if set == nil {
				set = &ConfigSet{}
			}
			out[s.ID+":"+c.Link.Remark()] = finalLink(st, s, set, c, nums).Remark()
		}
	}
	return out
}

func includeAll(s *Source, cs []*Config) {
	for _, c := range cs {
		s.Configs[c.ID] = &ConfigSet{Include: true}
	}
}

func TestCountersPerCountry(t *testing.T) {
	a := cfgs(t, "vless://u1@a.example.com:443?type=ws&security=tls#🇩🇪 one", "vless://u2@a.example.com:443?type=tcp&security=reality#NL two",
		"trojan://p@b.example.com:443#Germany three", "vless://u3@a.example.com:443#Germany notincluded")
	b := cfgs(t, "vless://u9@c.example.com:443?security=tls#🇩🇪 b-one", "vless://u10@c.example.com:443#nothing")
	sa := &Source{ID: "a", Name: "A", Enabled: true, Configs: map[string]*ConfigSet{}}
	sb := &Source{ID: "b", Name: "B", Enabled: true, Configs: map[string]*ConfigSet{}}
	includeAll(sa, a[:3])
	includeAll(sb, b)
	st := &State{Sources: []*Source{sa, sb}, Settings: Settings{Separator: " | ", Naming: Naming{Template: "{flag} {cc}-{n}", Counter: "country"}}}
	got := namesOf(st, map[string][]*Config{"a": a, "b": b})
	want := map[string]string{
		"a:🇩🇪 one": "🇩🇪 DE-1", "a:NL two": "🇳🇱 NL-1", "a:Germany three": "🇩🇪 DE-2",
		"a:Germany notincluded": "🇩🇪 DE-4", // not included: numbered after every included one
		"b:🇩🇪 b-one":            "🇩🇪 DE-3", "b:nothing": "1",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q want %q", k, got[k], w)
		}
	}
	// a source with its own template keeps its own counters
	sb.NameMode, sb.Naming = nameModeOwn, &Naming{Template: "{cc} #{n}"}
	got = namesOf(st, map[string][]*Config{"a": a, "b": b})
	if got["b:🇩🇪 b-one"] != "DE #1" || got["a:Germany notincluded"] != "🇩🇪 DE-3" {
		t.Errorf("own template counters: %v", got)
	}
}

func TestCountersPerName(t *testing.T) {
	a := cfgs(t, "vless://u1@a.example.com:443#🇩🇪 x", "vless://u2@a.example.com:443#Germany y", "vless://u3@a.example.com:443#🇳🇱 z")
	sa := &Source{ID: "a", Name: "A", Enabled: true, Configs: map[string]*ConfigSet{}}
	includeAll(sa, a)
	st := &State{Sources: []*Source{sa}, Settings: Settings{Naming: Naming{Template: "{flag} {country} {n}", Counter: "name"}}}
	got := namesOf(st, map[string][]*Config{"a": a})
	if got["a:🇩🇪 x"] != "🇩🇪 Germany 1" || got["a:Germany y"] != "🇩🇪 Germany 2" || got["a:🇳🇱 z"] != "🇳🇱 Netherlands" {
		t.Errorf("per name: %v", got)
	}
}

func TestNamingPriorityAndInfo(t *testing.T) {
	a := cfgs(t, "vless://u1@a.example.com:443?type=ws&security=tls#DE-1", "vless://u0@0.0.0.0:1#📊 10GB left",
		"vless://u2@a.example.com:443#NL-2", "trojan://p@a.example.com:443#Germany 2 | 10GB")
	sa := &Source{ID: "a", Name: "A", Enabled: true, Prefix: true, Flag: "fr", Configs: map[string]*ConfigSet{}}
	includeAll(sa, a)
	sa.Configs[a[2].ID].Remark = "Manual"
	sa.Configs[a[3].ID].Country = "tr"
	st := &State{Sources: []*Source{sa}, Settings: Settings{Separator: " | ", Naming: Naming{Template: "{flag} {country} | {proto} {net} {sec}"}}}
	got := namesOf(st, map[string][]*Config{"a": a})
	want := map[string]string{"a:DE-1": "🇩🇪 Germany | VLESS WS TLS", "a:📊 10GB left": "📊 10GB left", "a:NL-2": "Manual", "a:Germany 2 | 10GB": "🇹🇷 Turkey | Trojan TCP TLS"}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q want %q", k, got[k], w)
		}
	}
	// source country: always, or only as a fallback
	sa.Country = "FI"
	if g := namesOf(st, map[string][]*Config{"a": a}); g["a:DE-1"] != "🇫🇮 Finland | VLESS WS TLS" {
		t.Errorf("source country: %v", g)
	}
	sa.CountryFallback = true
	a2 := cfgs(t, "vless://u5@a.example.com:443#plain")
	includeAll(sa, a2)
	g := namesOf(st, map[string][]*Config{"a": append(a, a2...)})
	if g["a:DE-1"] != "🇩🇪 Germany | VLESS WS TLS" || g["a:plain"] != "🇫🇮 Finland | VLESS TCP" {
		t.Errorf("fallback: %v", g)
	}
	// {name} and the original mode
	st.Settings.Naming.Template = "{flag} {name}"
	if g := namesOf(st, map[string][]*Config{"a": a}); g["a:Germany 2 | 10GB"] != "🇹🇷 Germany 2" {
		t.Errorf("{name}: %v", g)
	}
	sa.NameMode = nameModeOriginal
	if g := namesOf(st, map[string][]*Config{"a": a}); g["a:DE-1"] != "DE-1" || g["a:NL-2"] != "Manual" {
		t.Errorf("original: %v", g)
	}
	// hideInfo leaves the info line out of users' subscriptions
	sa.HideInfo, sa.NameMode = true, ""
	app := &App{rt: map[string]*srcRT{"a": {Configs: a}}}
	out, _ := app.BuildUser(st, &User{All: true}, nil)
	if len(out) != 3 {
		t.Errorf("hideInfo: %d configs", len(out))
	}
}

// Every link kind carries emoji + Persian names through a write and a read.
func TestRemarkRoundTrips(t *testing.T) {
	vm, _ := json.Marshal(map[string]any{"v": "2", "ps": "old", "add": "vm.example.com", "port": 443, "id": "aaaaaaaa-1111-2222-3333-444444444444", "net": "ws", "tls": "tls"})
	links := []string{
		"vmess://" + base64.StdEncoding.EncodeToString(vm),
		"vless://11111111-2222-3333-4444-555555555555@de.example.com:443?type=ws&security=tls&path=%2F#old",
		"trojan://secret@de.example.com:443?security=tls#old",
		"ss://YWVzLTI1Ni1nY206cGFzcw@nl.example.com:8388#old",
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pass@nl.example.com:8388")) + "#old",
	}
	names := []string{"🇩🇪 آلمان ۲", "🇩🇪 Germany | VLESS WS TLS", "🇮🇷 ایران #1 & co?=/%", "🇺🇸 US-1 · src+x"}
	for _, raw := range links {
		for _, n := range names {
			l := mustParse(t, raw)
			l.SetRemark(n)
			s := l.String()
			if strings.ContainsAny(s, " \n") {
				t.Errorf("%s: raw space in %q", l.Form, s)
			}
			back := mustParse(t, s)
			if back.Remark() != n || back.Host() != l.Host() || back.Cred() != l.Cred() {
				t.Errorf("%s: %q -> %q (%s)", l.Form, n, back.Remark(), s)
			}
		}
	}
}

// A v0.1.0 data.json loads unchanged and gives exactly the v0.1.0 names.
func TestV010StateCompat(t *testing.T) {
	dir := t.TempDir()
	old := `{"sources":[{"id":"s1","name":"XRay One","flag":"de","url":"https://x/sub","enabled":true,"interval":10,"includeNew":true,"prefix":true,"configs":{}},
	{"id":"s2","name":"B","url":"https://y/sub","enabled":true,"interval":10,"includeNew":true,"prefix":false,"configs":{}},
	{"id":"s3","name":"C","url":"https://z/sub","enabled":true,"interval":10,"includeNew":true,"prefix":true,"prefixText":"VIP","configs":{}}],
	"users":[],"settings":{"title":"SubMaster","updateHours":1,"separator":" • "}}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	st := store.Get()
	c1 := cfgs(t, "vless://u1@a.example.com:443#DE-reality-10GB📊", "vless://u0@0.0.0.0:1#📊 10GB")
	c2 := cfgs(t, "vless://u2@a.example.com:443#🇳🇱 NL")
	c3 := cfgs(t, "vless://u3@a.example.com:443#x", "vless://u4@a.example.com:443")
	for i, s := range st.Sources {
		includeAll(s, [][]*Config{c1, c2, c3}[i])
	}
	st.Sources[2].Configs[c3[0].ID].Remark = "Manual"
	got := namesOf(st, map[string][]*Config{"s1": c1, "s2": c2, "s3": c3})
	want := map[string]string{"s1:DE-reality-10GB📊": "🇩🇪 XRay One • DE-reality-10GB📊", "s1:📊 10GB": "🇩🇪 XRay One • 📊 10GB",
		"s2:🇳🇱 NL": "🇳🇱 NL", "s3:x": "VIP • Manual", "s3:": "VIP"}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q want %q", k, got[k], w)
		}
	}
	// unchanged links are written back byte for byte
	l := finalLink(st, st.Sources[1], st.Sources[1].Configs[c2[0].ID], c2[0], nil)
	if l.String() != c2[0].Link.Raw {
		t.Errorf("untouched link changed: %s", l.String())
	}
	if st.Settings.Naming.Template != "" || st.Sources[0].NameMode != "" {
		t.Errorf("migration must not invent a template: %+v", st.Settings.Naming)
	}
}
