package main

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string) *Link {
	t.Helper()
	l, err := ParseLink(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return l
}

func TestRoundTripUnchanged(t *testing.T) {
	links := []string{
		"vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?type=tcp&security=reality&pbk=Zk8Q_abc&fp=chrome&sni=www.speedtest.net&sid=6ba8&spx=%2F&flow=xtls-rprx-vision#DE-reality%20%F0%9F%87%A9%F0%9F%87%AA",
		"trojan://pa%40ss@host.example.com:443?security=tls&type=grpc&serviceName=g&mode=gun#t1",
		"ss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8388#ss1",
		"ss://YWVzLTI1Ni1nY206cGFzcy9hK2I9@1.1.1.1:8388/?plugin=obfs-local%3Bobfs%3Dhttp#plug",
		"hysteria2://letmein@example.com:443,20000-30000/?sni=real.example.com&obfs=salamander&obfs-password=x&insecure=0#hy",
		"hy2://pw@1.2.3.4:8443?sni=a.com#short",
		"wireguard://cHJpdmtleQ%3D%3D@162.159.192.1:2408?publickey=bmXOC%2B&reserved=1,2,3&address=172.16.0.2%2F32&mtu=1280#wg",
		"tuic://u-u-i-d:pass@[2001:db8::1]:443?congestion_control=bbr&alpn=h3&allow_insecure#t6",
		"socks://dXNlcjpwYXNz@5.5.5.5:1080#s",
		"http://user:pass@6.6.6.6:8080#h",
		"vless://id@h.com:443?type=xhttp&path=%2Fx&mode=auto&extra=%7B%22a%22%3A1%7D&security=tls#x",
		"ssr://c29tZXRoaW5n",
		"unknown://whatever",
	}
	for _, s := range links {
		if got := mustParse(t, s).String(); got != s {
			t.Errorf("round trip changed\n in: %s\nout: %s", s, got)
		}
	}
}

func TestVlessRealityOverride(t *testing.T) {
	in := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?type=tcp&security=reality&pbk=Zk8Q_abc&fp=chrome&sni=www.speedtest.net&sid=6ba8&spx=%2F&flow=xtls-rprx-vision#DE"
	l := mustParse(t, in)
	if l.Protocol() != "vless" || l.Host() != "1.2.3.4" || l.Port() != "443" || l.SNI() != "www.speedtest.net" || l.Security() != "reality" {
		t.Fatalf("bad parse: %+v", l)
	}
	l.Apply(Override{Address: "ir.example.org", Port: 8443})
	want := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@ir.example.org:8443?type=tcp&security=reality&pbk=Zk8Q_abc&fp=chrome&sni=www.speedtest.net&sid=6ba8&spx=%2F&flow=xtls-rprx-vision#DE"
	if got := l.String(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	l.Apply(Override{SNI: "www.google.com"})
	if l.SNI() != "www.google.com" || strings.Count(l.String(), "sni=") != 1 {
		t.Fatalf("sni override: %s", l.String())
	}
}

func TestOverrideKeepsDomainSNIAndHost(t *testing.T) {
	l := mustParse(t, "vless://id@foreign.example.com:443?type=ws&security=tls&path=%2Fws#x")
	l.Apply(Override{Address: "9.9.9.9"})
	want := "vless://id@9.9.9.9:443?type=ws&security=tls&path=%2Fws&sni=foreign.example.com&host=foreign.example.com#x"
	if got := l.String(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	// an explicit Host wins, SNI still kept
	l = mustParse(t, "trojan://pw@foreign.example.com:443?type=ws&path=%2F#t")
	l.Apply(Override{Address: "9.9.9.9", Host: "cdn.example.net"})
	if l.SNI() != "foreign.example.com" || l.HostHeader() != "cdn.example.net" || l.Host() != "9.9.9.9" {
		t.Fatalf("trojan: %s", l.String())
	}
	// IP to IP: nothing added
	l = mustParse(t, "vless://id@1.1.1.1:443?type=ws&security=tls#x")
	l.Apply(Override{Address: "2.2.2.2"})
	if got := l.String(); got != "vless://id@2.2.2.2:443?type=ws&security=tls#x" {
		t.Fatalf("ip->ip: %s", got)
	}
	// IPv6 address gets brackets
	l = mustParse(t, "vless://id@1.1.1.1:443?security=none#x")
	l.Apply(Override{Address: "2001:db8::5"})
	if got := l.String(); got != "vless://id@[2001:db8::5]:443?security=none#x" {
		t.Fatalf("ipv6: %s", got)
	}
}

func vmessLink(m map[string]any) string {
	b, _ := json.Marshal(m)
	return "vmess://" + base64.StdEncoding.EncodeToString(b)
}

func decodeVmess(t *testing.T, s string) map[string]any {
	t.Helper()
	b, _, ok := decodeB64(strings.TrimPrefix(s, "vmess://"))
	if !ok {
		t.Fatalf("not base64: %s", s)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestVmessJSON(t *testing.T) {
	orig := map[string]any{"v": "2", "ps": "🇩🇪 Germany", "add": "de.example.com", "port": 443, "id": "11111111-2222-3333-4444-555555555555",
		"aid": "0", "scy": "auto", "net": "ws", "type": "none", "host": "", "path": "/vm", "tls": "tls", "sni": "", "alpn": "h2,http/1.1", "fp": "chrome"}
	raw := vmessLink(orig)
	for _, variant := range []string{raw, "vmess://" + strings.TrimRight(strings.TrimPrefix(raw, "vmess://"), "=")} {
		l := mustParse(t, variant)
		if l.Form != formVmess || l.Host() != "de.example.com" || l.Port() != "443" || l.Remark() != "🇩🇪 Germany" || l.Network() != "ws" {
			t.Fatalf("bad vmess parse: %v", l.vm)
		}
		l.Apply(Override{Address: "5.6.7.8", Port: 2083})
		l.SetRemark("IR | " + l.Remark())
		m := decodeVmess(t, l.String())
		if m["add"] != "5.6.7.8" || m["port"] != float64(2083) || m["sni"] != "de.example.com" || m["host"] != "de.example.com" || m["ps"] != "IR | 🇩🇪 Germany" {
			t.Fatalf("vmess rewrite: %v", m)
		}
		for _, k := range []string{"id", "aid", "scy", "net", "type", "path", "tls", "alpn", "fp", "v"} {
			if m[k] != orig[k] && !(k == "port") {
				t.Errorf("field %s changed: %v -> %v", k, orig[k], m[k])
			}
		}
	}
	// port as a string stays a string
	o2 := map[string]any{"v": "2", "ps": "x", "add": "1.1.1.1", "port": "80", "id": "u", "net": "tcp", "tls": ""}
	l := mustParse(t, vmessLink(o2))
	l.Apply(Override{Port: 8080})
	if m := decodeVmess(t, l.String()); m["port"] != "8080" {
		t.Fatalf("string port: %v", m["port"])
	}
	// URL-form vmess falls back to URL editing
	l = mustParse(t, "vmess://uuid@h.com:443?type=ws&security=tls&sni=h.com#u")
	if l.Form != formURL {
		t.Fatalf("url vmess form %s", l.Form)
	}
}

func TestTrojan(t *testing.T) {
	l := mustParse(t, "trojan://pa%40ss@host.example.com:443?security=tls&type=grpc&serviceName=g&sni=host.example.com#t1")
	if l.Cred() != "pa@ss" || l.Path() != "g" || l.Security() != "tls" {
		t.Fatalf("trojan parse cred=%q path=%q", l.Cred(), l.Path())
	}
	l.Apply(Override{Address: "1.2.3.4", Port: 8443})
	want := "trojan://pa%40ss@1.2.3.4:8443?security=tls&type=grpc&serviceName=g&sni=host.example.com#t1"
	if got := l.String(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestShadowsocks(t *testing.T) {
	// SIP002 with base64 user info
	l := mustParse(t, "ss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8388#ss1")
	if l.Cred() != "aes-256-gcm:pass" || l.Host() != "1.1.1.1" || l.Port() != "8388" {
		t.Fatalf("sip002: %q %q %q", l.Cred(), l.Host(), l.Port())
	}
	l.Apply(Override{Address: "2.2.2.2"})
	if got := l.String(); got != "ss://YWVzLTI1Ni1nY206cGFzcw@2.2.2.2:8388#ss1" {
		t.Fatalf("sip002 rewrite: %s", got)
	}
	// SIP002 base64 containing '/', '+' and '=' in user info
	l = mustParse(t, "ss://YWVzLTI1Ni1nY206cGFzcy9hK2I9@1.1.1.1:8388/?plugin=x#p")
	if l.Cred() != "aes-256-gcm:pass/a+b=" || l.Host() != "1.1.1.1" {
		t.Fatalf("sip002 b64 specials: %q %q", l.Cred(), l.Host())
	}
	// 2022 plain user info
	l = mustParse(t, "ss://2022-blake3-aes-128-gcm:a%2Bb%3D@1.1.1.1:443#x")
	if l.Cred() != "2022-blake3-aes-128-gcm:a+b=" {
		t.Fatalf("2022: %q", l.Cred())
	}
	// legacy: whole thing in base64
	for _, enc := range b64Encodings {
		raw := "ss://" + enc.EncodeToString([]byte("aes-128-gcm:test@192.168.100.1:8888")) + "#Example%20one"
		l = mustParse(t, raw)
		if l.Form != formSSLegacy || l.Cred() != "aes-128-gcm:test" || l.Host() != "192.168.100.1" || l.Port() != "8888" || l.Remark() != "Example one" {
			t.Fatalf("legacy %s: %+v", raw, l)
		}
		if l.String() != raw {
			t.Fatalf("legacy round trip: %s -> %s", raw, l.String())
		}
		l.Apply(Override{Address: "10.0.0.1", Port: 9999})
		out := l.String()
		body := strings.SplitN(strings.TrimPrefix(out, "ss://"), "#", 2)[0]
		dec, _, _ := decodeB64(body)
		if string(dec) != "aes-128-gcm:test@10.0.0.1:9999" || !strings.HasSuffix(out, "#Example%20one") {
			t.Fatalf("legacy rewrite: %s (%s)", out, dec)
		}
	}
}

func TestHysteria2(t *testing.T) {
	l := mustParse(t, "hysteria2://letmein@example.com:443,20000-30000/?obfs=salamander&obfs-password=x#hy")
	if l.Protocol() != "hysteria2" || l.Port() != "443,20000-30000" || l.Security() != "tls" {
		t.Fatalf("hy2 parse: %q %q", l.Port(), l.Security())
	}
	l.Apply(Override{Address: "7.7.7.7"})
	want := "hysteria2://letmein@7.7.7.7:443,20000-30000/?obfs=salamander&obfs-password=x&sni=example.com#hy"
	if got := l.String(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	l.Apply(Override{Port: 5555})
	if !strings.Contains(l.String(), "@7.7.7.7:5555/?") {
		t.Fatalf("hy2 port: %s", l.String())
	}
	l = mustParse(t, "hy2://pw@1.2.3.4:8443?sni=a.com#short")
	if l.Protocol() != "hysteria2" || l.SNI() != "a.com" {
		t.Fatal("hy2 short scheme")
	}
}

func TestWireGuard(t *testing.T) {
	in := "wireguard://cHJpdmtleQ%3D%3D@162.159.192.1:2408?publickey=bmXOC%2B&reserved=1,2,3&address=172.16.0.2%2F32&mtu=1280#wg"
	l := mustParse(t, in)
	if l.Protocol() != "wireguard" || l.Cred() != "cHJpdmtleQ==" || l.Port() != "2408" {
		t.Fatalf("wg parse %q", l.Cred())
	}
	l.Apply(Override{Address: "engage.cloudflareclient.com", Port: 500})
	want := "wireguard://cHJpdmtleQ%3D%3D@engage.cloudflareclient.com:500?publickey=bmXOC%2B&reserved=1,2,3&address=172.16.0.2%2F32&mtu=1280#wg"
	if got := l.String(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestRemarkEscaping(t *testing.T) {
	l := mustParse(t, "vless://id@1.1.1.1:443?security=none#old")
	l.SetRemark("🇩🇪 DE | a+b c#d")
	if l.Remark() != "🇩🇪 DE | a+b c#d" {
		t.Fatalf("remark round trip: %q (%s)", l.Remark(), l.String())
	}
	if strings.Contains(strings.SplitN(l.String(), "#", 2)[1], "+") {
		t.Fatalf("'+' must be encoded: %s", l.String())
	}
	// opaque links can still get a remark
	o := mustParse(t, "ssr://abc#x")
	o.SetRemark("new")
	if o.String() != "ssr://abc#new" {
		t.Fatalf("opaque remark: %s", o.String())
	}
}

func TestStableIDs(t *testing.T) {
	a := ParseConfigs([]string{
		"vless://id1@1.1.1.1:443?type=tcp&security=reality&sni=a.com#user-10.5GB📊-20D⏳",
		"vless://id1@1.1.1.1:443?type=tcp&security=reality&sni=a.com#copy",
		"trojan://pw@2.2.2.2:443#t",
	})
	b := ParseConfigs([]string{
		"vless://id1@1.1.1.1:443?type=tcp&security=reality&sni=a.com#user-9.1GB📊-19D⏳",
		"vless://id1@1.1.1.1:443?type=tcp&security=reality&sni=a.com#copy changed",
		"trojan://pw@2.2.2.2:443#t renamed",
	})
	if len(a) != 3 || len(b) != 3 {
		t.Fatal("count")
	}
	for i := range a {
		if a[i].ID != b[i].ID {
			t.Errorf("id %d changed with the remark: %s -> %s", i, a[i].ID, b[i].ID)
		}
	}
	if a[0].ID == a[1].ID || !strings.HasSuffix(a[1].ID, "-2") {
		t.Errorf("duplicates must get distinct ids: %s %s", a[0].ID, a[1].ID)
	}
	c := ParseConfigs([]string{"vless://id1@1.1.1.1:8443?type=tcp&security=reality&sni=a.com#x"})
	if c[0].ID == a[0].ID {
		t.Error("a new port must give a new id")
	}
	if c[0].Link.AltKey() != a[0].Link.AltKey() {
		t.Error("alt key must survive a port change")
	}
}

func TestDecodeSub(t *testing.T) {
	links := []string{"vless://a@1.1.1.1:443?security=none#one", "trojan://b@2.2.2.2:443#two", "ss://YWVzLTI1Ni1nY206cGFzcw@3.3.3.3:8388#three"}
	plain := strings.Join(links, "\n")
	wrap := func(s string) string {
		var b strings.Builder
		for i := 0; i < len(s); i += 76 {
			e := i + 76
			if e > len(s) {
				e = len(s)
			}
			b.WriteString(s[i:e] + "\r\n")
		}
		return b.String()
	}
	cases := map[string]string{
		"plain":          plain,
		"plain crlf bom": "\ufeff" + strings.ReplaceAll(plain, "\n", "\r\n") + "\r\n\r\n",
		"std padded":     base64.StdEncoding.EncodeToString([]byte(plain)),
		"std raw":        base64.RawStdEncoding.EncodeToString([]byte(plain)),
		"url padded":     base64.URLEncoding.EncodeToString([]byte(plain)),
		"url raw":        base64.RawURLEncoding.EncodeToString([]byte(plain)),
		"std wrapped":    wrap(base64.StdEncoding.EncodeToString([]byte(plain))),
		"b64 of crlf":    base64.StdEncoding.EncodeToString([]byte(strings.ReplaceAll(plain, "\n", "\r\n") + "\n")),
	}
	for name, body := range cases {
		got, err := DecodeSub([]byte(body))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if strings.Join(got, "\n") != plain {
			t.Errorf("%s: got %q", name, got)
		}
	}
	for _, bad := range []string{"", "proxies:\n  - name: x", `{"outbounds":[]}`, "<html>login</html>", "hello world"} {
		if _, err := DecodeSub([]byte(bad)); err == nil {
			t.Errorf("expected an error for %q", bad)
		}
	}
}

func TestUserInfo(t *testing.T) {
	u, ok := ParseUserInfo("upload=100; download=2000; total=10737418240; expire=1767225600")
	if !ok || u.Upload != 100 || u.Download != 2000 || u.Total != 10737418240 || u.Expire != 1767225600 {
		t.Fatalf("parse: %+v", u)
	}
	if _, ok := ParseUserInfo(""); ok {
		t.Fatal("empty header must not count")
	}
	u2, _ := ParseUserInfo("upload=1.5e3;download=0;total=1000;expire=0")
	if u2.Upload != 1500 {
		t.Fatalf("float: %+v", u2)
	}
	m := MergeUserInfo([]UserInfo{u, {Upload: 5, Download: 6, Total: 1000, Expire: 1700000000}})
	if m.Upload != 105 || m.Download != 2006 || m.Total != 10737419240 || m.Expire != 1700000000 {
		t.Fatalf("merge: %+v", m)
	}
	m = MergeUserInfo([]UserInfo{u, {Upload: 1, Total: 0}})
	if m.Total != 0 || m.Expire != 1767225600 {
		t.Fatalf("unlimited merge: %+v", m)
	}
	if s := m.String(); s != "upload=101; download=2000; total=0; expire=1767225600" {
		t.Fatalf("string: %s", s)
	}
}

func TestFinalLinkPrefixAndOverrides(t *testing.T) {
	c := ParseConfigs([]string{"vless://id@de.example.com:443?type=ws&security=tls&path=%2F#Germany%201"})[0]
	s := &Source{Name: "XRay One", Flag: "de", Prefix: true, Override: Override{Address: "ir1.example.ir"}}
	set := &ConfigSet{Include: true, Override: Override{Port: 2053}}
	st := &State{Settings: Settings{Separator: " | "}}
	l := finalLink(st, s, set, c, nil)
	if l.Host() != "ir1.example.ir" || l.Port() != "2053" || l.SNI() != "de.example.com" || l.Remark() != "🇩🇪 XRay One | Germany 1" {
		t.Fatalf("final: %s (remark %q)", l.String(), l.Remark())
	}
	set.Override.Address, set.Remark = "ir2.example.ir", "Fast"
	l = finalLink(st, s, set, c, nil)
	if l.Host() != "ir2.example.ir" || l.Remark() != "🇩🇪 XRay One | Fast" {
		t.Fatalf("config override must win: %s", l.String())
	}
	// the original is never changed
	if c.Link.Host() != "de.example.com" {
		t.Fatal("original changed")
	}
}
