package main

// End-to-end: build the real binary, run `init` and `serve` in a temp
// directory, point it at fake upstream panels, drive the panel API over
// HTTP and check what a user's subscription link returns.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeUpstream struct {
	mu     sync.Mutex
	links  []string
	info   string
	mode   string // "b64" | "plain" | "fail"
	uaSeen string
}

func (f *fakeUpstream) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.uaSeen = r.UserAgent()
	if f.mode == "fail" {
		http.Error(w, "down", 502)
		return
	}
	if strings.Contains(strings.ToLower(r.UserAgent()), "clash") {
		_, _ = w.Write([]byte("proxies:\n  - name: x\n"))
		return
	}
	if f.info != "" {
		w.Header().Set("Subscription-Userinfo", f.info)
	}
	w.Header().Set("Profile-Title", "base64:"+base64.StdEncoding.EncodeToString([]byte("upstream")))
	body := strings.Join(f.links, "\n")
	if f.mode == "b64" {
		body = base64.StdEncoding.EncodeToString([]byte(body))
	} else if f.mode == "b64url" {
		body = base64.RawURLEncoding.EncodeToString([]byte(body))
	}
	_, _ = w.Write([]byte(body))
}

func (f *fakeUpstream) set(fn func(*fakeUpstream)) { f.mu.Lock(); fn(f); f.mu.Unlock() }

type panelClient struct {
	t    *testing.T
	base string
	c    *http.Client
}

func (p *panelClient) call(method, path string, body any, out any) int {
	p.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, p.base+path, rd)
	req.Header.Set("X-Requested-With", "submaster")
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.c.Do(req)
	if err != nil {
		p.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			p.t.Fatalf("%s %s: bad json %q", method, path, b)
		}
	}
	return resp.StatusCode
}

func waitPort(t *testing.T, port int) {
	for i := 0; i < 100; i++ {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
		if err == nil {
			c.Close()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("port %d never opened", port)
}

func getSub(t *testing.T, url string) ([]string, http.Header, int) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, resp.Header, resp.StatusCode
	}
	raw := string(b)
	if !strings.Contains(url, "format=plain") {
		dec, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			t.Fatalf("sub body is not standard base64: %q", raw)
		}
		raw = string(dec)
	}
	if raw == "" {
		return []string{}, resp.Header, 200
	}
	return strings.Split(raw, "\n"), resp.Header, 200
}

func TestEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "submaster")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	dir := filepath.Join(tmp, "data")
	env := append(os.Environ(), "SUBMASTER_DIR="+dir, "SUBMASTER_PUBLIC_HOST=127.0.0.1")
	cmd := exec.Command(bin, "init")
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "Subscriptions:") {
		t.Fatalf("init: %v\n%s", err, out)
	}
	cfg := LoadPanelConfig(dir)
	if cfg.Port == 0 || cfg.SubPort == 0 || cfg.Port == cfg.SubPort || cfg.InitPass == "" || len(cfg.BasePath) < 10 || len(cfg.SubPath) < 8 {
		t.Fatalf("bad init: %+v", cfg)
	}

	start := func() *exec.Cmd {
		c := exec.Command(bin, "serve")
		c.Env = env
		c.Stdout, c.Stderr = os.Stderr, os.Stderr
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		waitPort(t, cfg.Port)
		waitPort(t, cfg.SubPort)
		return c
	}
	proc := start()
	defer func() { _ = proc.Process.Kill(); _, _ = proc.Process.Wait() }()

	vmessJSON, _ := json.Marshal(map[string]any{"v": "2", "ps": "VM-DE", "add": "vm.example.com", "port": 443, "id": "aaaaaaaa-1111-2222-3333-444444444444", "aid": "0", "net": "ws", "path": "/vm", "tls": "tls", "host": "", "sni": ""})
	upA := &fakeUpstream{mode: "b64", info: "upload=100; download=900; total=10000; expire=1900000000", links: []string{
		"vless://11111111-2222-3333-4444-555555555555@de1.example.com:443?type=tcp&security=reality&pbk=PBK&fp=chrome&sni=www.speedtest.net&sid=ab&flow=xtls-rprx-vision#DE-reality-10GB📊",
		"vmess://" + base64.StdEncoding.EncodeToString(vmessJSON),
		"trojan://secret@de2.example.com:443?security=tls&type=ws&path=%2Ft#TJ-orig",
	}}
	upB := &fakeUpstream{mode: "b64url", info: "upload=1; download=2; total=5000; expire=1800000000", links: []string{
		"ss://YWVzLTI1Ni1nY206cGFzcw@nl.example.com:8388#NL-ss",
		"hysteria2://pw@nl.example.com:443?obfs=salamander&obfs-password=x#NL-hy2",
	}}
	sA, sB := httptest.NewServer(http.HandlerFunc(upA.handler)), httptest.NewServer(http.HandlerFunc(upB.handler))
	defer sA.Close()
	defer sB.Close()

	jar, _ := cookiejar.New(nil)
	p := &panelClient{t: t, base: fmt.Sprintf("http://127.0.0.1:%d%s", cfg.Port, cfg.BasePath), c: &http.Client{Jar: jar, Timeout: 90 * time.Second}}

	// security: no session, wrong password, missing CSRF header
	var e map[string]any
	if code := p.call("GET", "api/state", nil, &e); code != 401 {
		t.Fatalf("state without login: %d", code)
	}
	if code := p.call("POST", "api/login", map[string]string{"user": cfg.User, "pass": "wrong"}, &e); code != 401 {
		t.Fatalf("wrong pass: %d", code)
	}
	if code := p.call("POST", "api/login", map[string]string{"user": cfg.User, "pass": cfg.InitPass}, &e); code != 200 {
		t.Fatalf("login: %d %v", code, e)
	}
	req, _ := http.NewRequest("POST", p.base+"api/settings", strings.NewReader(`{"title":"x"}`))
	if resp, err := p.c.Do(req); err != nil || resp.StatusCode != 403 {
		t.Fatalf("POST without the CSRF header must be refused: %v %v", err, resp)
	}
	// the panel is not on the subscription port, and unknown paths are 404
	for _, u := range []string{fmt.Sprintf("http://127.0.0.1:%d%s", cfg.SubPort, cfg.BasePath), fmt.Sprintf("http://127.0.0.1:%d/", cfg.Port), fmt.Sprintf("http://127.0.0.1:%d%sXXXXXXXXXXXXXXXXXXXXXX", cfg.SubPort, cfg.SubPath)} {
		if resp, err := http.Get(u); err != nil || resp.StatusCode != 404 {
			t.Fatalf("%s must be 404", u)
		}
	}
	// the page itself loads
	if resp, err := p.c.Get(p.base); err != nil || resp.StatusCode != 200 {
		t.Fatalf("index: %v", err)
	}

	// sources
	var sv struct{ ID string }
	if code := p.call("POST", "api/source/save", map[string]any{"name": "A", "flag": "de", "url": sA.URL + "/sub/abc", "enabled": true, "interval": 10,
		"includeNew": true, "prefix": true, "override": map[string]any{"address": "ir-mid.example.ir"}}, &sv); code != 200 || sv.ID == "" {
		t.Fatalf("add source A: %d", code)
	}
	idA := sv.ID
	if code := p.call("POST", "api/source/save", map[string]any{"name": "B", "url": sB.URL + "/x", "enabled": true, "interval": 10, "includeNew": false}, &sv); code != 200 {
		t.Fatalf("add source B: %d", code)
	}
	idB := sv.ID
	for _, id := range []string{idA, idB} {
		var rr struct {
			OK     bool
			Error  string
			Status srcStatus
		}
		p.call("POST", "api/source/refresh", map[string]string{"id": id}, &rr)
		if !rr.OK && !strings.Contains(rr.Error, "already") {
			t.Fatalf("refresh %s: %+v", id, rr)
		}
	}
	if !strings.HasPrefix(upA.uaSeen, "v2rayNG") {
		t.Fatalf("default UA: %q", upA.uaSeen)
	}
	var cA, cB struct{ Configs []cfgOut }
	p.call("GET", "api/configs?source="+idA, nil, &cA)
	p.call("GET", "api/configs?source="+idB, nil, &cB)
	if len(cA.Configs) != 3 || len(cB.Configs) != 2 {
		t.Fatalf("configs: A=%d B=%d", len(cA.Configs), len(cB.Configs))
	}
	for _, c := range cA.Configs {
		if !c.Include {
			t.Fatalf("A includes new configs: %+v", c)
		}
	}
	for _, c := range cB.Configs {
		if c.Include {
			t.Fatalf("B must not include new configs: %+v", c)
		}
	}
	var trojanID, hy2ID string
	for _, c := range cA.Configs {
		if c.Proto == "trojan" {
			trojanID = c.ID
		}
	}
	for _, c := range cB.Configs {
		if c.Proto == "hysteria2" {
			hy2ID = c.ID
		}
	}
	p.call("POST", "api/configs/override", map[string]any{"source": idA, "id": trojanID, "remark": "TJ", "override": map[string]any{"port": 9443, "address": "ir2.example.ir"}}, nil)
	p.call("POST", "api/configs/include", map[string]any{"source": idB, "ids": []string{hy2ID}, "include": true}, nil)
	// v0.3.1: includeNew from the form became the source's "new configs" choice
	var mA, mB struct{ Source Source }
	p.call("GET", "api/configs?source="+idA, nil, &mA)
	p.call("GET", "api/configs?source="+idB, nil, &mB)
	if mA.Source.SelectMode != selectAll || mB.Source.SelectMode != selectOnly {
		t.Fatalf("select modes: A=%q B=%q", mA.Source.SelectMode, mB.Source.SelectMode)
	}

	// users
	var u1, u2 struct{ ID string }
	p.call("POST", "api/user/save", map[string]any{"name": "ali", "enabled": true, "all": true, "infoMode": "sum"}, &u1)
	p.call("POST", "api/user/save", map[string]any{"name": "sara", "enabled": true, "all": false, "pick": map[string][]string{idB: {"*"}}, "infoMode": "src:" + idB, "title": "Sara VPN"}, &u2)
	var st struct {
		SubBase string
		Users   []struct {
			ID, Token, URL string
			Count          int
		}
	}
	p.call("GET", "api/state", nil, &st)
	if len(st.Users) != 2 || len(st.Users[0].Token) < 24 {
		t.Fatalf("users: %+v", st.Users)
	}
	urlAli, urlSara := st.Users[0].URL, st.Users[1].URL
	if !strings.HasPrefix(urlAli, fmt.Sprintf("http://127.0.0.1:%d%s", cfg.SubPort, cfg.SubPath)) {
		t.Fatalf("sub url %s", urlAli)
	}

	lines, h, code := getSub(t, urlAli)
	if code != 200 || len(lines) != 4 {
		t.Fatalf("ali sub: %d %q", code, lines)
	}
	byProto := map[string]*Link{}
	for _, ln := range lines {
		l := mustParse(t, ln)
		byProto[l.Protocol()] = l
	}
	vl := byProto["vless"]
	if vl.Host() != "ir-mid.example.ir" || vl.Port() != "443" || vl.SNI() != "www.speedtest.net" || vl.param("pbk") != "PBK" || vl.Remark() != "🇩🇪 A | DE-reality-10GB📊" {
		t.Errorf("vless: %s", vl.String())
	}
	vm := byProto["vmess"]
	if vm.Host() != "ir-mid.example.ir" || vm.SNI() != "vm.example.com" || vm.HostHeader() != "vm.example.com" || vm.Path() != "/vm" || vm.Remark() != "🇩🇪 A | VM-DE" {
		t.Errorf("vmess: %v", vm.vm)
	}
	tj := byProto["trojan"]
	if tj.Host() != "ir2.example.ir" || tj.Port() != "9443" || tj.SNI() != "de2.example.com" || tj.Remark() != "🇩🇪 A | TJ" {
		t.Errorf("trojan: %s", tj.String())
	}
	if hy := byProto["hysteria2"]; hy == nil || hy.Host() != "nl.example.com" || hy.Remark() != "NL-hy2" {
		t.Errorf("hy2: %v", lines)
	}
	if got := h.Get("Subscription-Userinfo"); got != "upload=101; download=902; total=15000; expire=1800000000" {
		t.Errorf("summed userinfo: %q", got)
	}
	if h.Get("Profile-Title") != "base64:"+base64.StdEncoding.EncodeToString([]byte("SubMaster")) || h.Get("Profile-Update-Interval") != "1" {
		t.Errorf("headers: %v", h)
	}

	// v0.3.0 user dashboard: a browser gets the page, assets load, the panel saves its settings
	breq, _ := http.NewRequest("GET", urlAli, nil)
	breq.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/126.0 Safari/537.36")
	breq.Header.Set("Accept", "text/html,*/*;q=0.8")
	if resp, err := http.DefaultClient.Do(breq); err != nil || resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("dashboard: %v %v", err, resp)
	} else {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(b), "upload") && !strings.Contains(string(b), "Upload") || !strings.Contains(string(b), urlAli) {
			t.Errorf("dashboard body: %.300s", b)
		}
	}
	if resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s_/dash.css?v=1", cfg.SubPort, cfg.SubPath)); err != nil || resp.StatusCode != 200 {
		t.Fatalf("dashboard css: %v %v", err, resp)
	}
	if code := p.call("POST", "api/dash", map[string]any{"brand": "MyVPN", "theme": "gold", "lang": "fa", "apps": map[string]any{"happ": map[string]any{"on": true}}}, &e); code != 200 {
		t.Fatalf("save dashboard settings: %d %v", code, e)
	}
	if resp, err := http.DefaultClient.Do(breq); err == nil {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(b), "MyVPN") || !strings.Contains(string(b), `data-theme="gold"`) || !strings.Contains(string(b), `lang="fa"`) || !strings.Contains(string(b), "happ://add/") {
			t.Errorf("dashboard settings not applied")
		}
	}
	if code := p.call("POST", "api/dash", map[string]any{"off": true}, &e); code != 200 {
		t.Fatalf("dashboard off: %d", code)
	}
	if resp, err := http.DefaultClient.Do(breq); err != nil || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Errorf("dashboard off but a page was served")
	}

	lines, h, _ = getSub(t, urlSara+"?format=plain")
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "hysteria2://") {
		t.Fatalf("sara sub: %q", lines)
	}
	if h.Get("Subscription-Userinfo") != "upload=1; download=2; total=5000; expire=1800000000" || h.Get("Profile-Title") != "base64:"+base64.StdEncoding.EncodeToString([]byte("Sara VPN")) {
		t.Errorf("sara headers: %v", h)
	}

	// upstream down: error shown, cached copy still served
	upA.set(func(f *fakeUpstream) { f.mode = "fail" })
	var rr struct {
		OK     bool
		Status srcStatus
	}
	p.call("POST", "api/source/refresh", map[string]string{"id": idA}, &rr)
	if rr.OK || rr.Status.LastErr == "" || rr.Status.LastOK == 0 {
		t.Fatalf("failed refresh status: %+v", rr)
	}
	if lines, _, _ = getSub(t, urlAli); len(lines) != 4 {
		t.Fatalf("cache not served: %q", lines)
	}

	// restart: the cache on disk is used
	_ = proc.Process.Kill()
	_, _ = proc.Process.Wait()
	time.Sleep(300 * time.Millisecond)
	proc = start()
	if lines, _, _ = getSub(t, urlAli); len(lines) != 4 {
		t.Fatalf("cache after restart: %q", lines)
	}
	jar, _ = cookiejar.New(nil)
	p.c.Jar = jar
	p.call("POST", "api/login", map[string]string{"user": cfg.User, "pass": cfg.InitPass}, nil)

	// upstream changes the trojan port and the remarks: choices survive
	upA.set(func(f *fakeUpstream) {
		f.mode = "b64"
		f.links[2] = "trojan://secret@de2.example.com:2087?security=tls&type=ws&path=%2Ft#TJ-renamed-3GB"
		f.links[0] = strings.Replace(f.links[0], "10GB", "9GB", 1)
	})
	p.call("POST", "api/source/refresh", map[string]string{"id": idA}, &rr)
	if !rr.OK {
		t.Fatalf("refresh after recovery: %+v", rr)
	}
	lines, _, _ = getSub(t, urlAli)
	found := false
	for _, ln := range lines {
		if strings.HasPrefix(ln, "trojan://") {
			l := mustParse(t, ln)
			found = l.Port() == "9443" && l.Host() == "ir2.example.ir" && l.Remark() == "🇩🇪 A | TJ"
		}
	}
	if !found || len(lines) != 4 {
		t.Fatalf("trojan override lost after the upstream port change: %q", lines)
	}

	// naming templates (v0.2.0)
	var cl struct{ Countries []Country }
	if p.call("GET", "api/countries", nil, &cl); len(cl.Countries) != 250 {
		t.Fatalf("countries: %d", len(cl.Countries))
	}
	tpl := map[string]any{"template": "{flag} {cc}-{n} · {proto}", "counter": "country"}
	var pv struct {
		Items []previewItem
		Total int
	}
	p.call("POST", "api/naming/preview", map[string]any{"naming": tpl}, &pv)
	if pv.Total != 4 || len(pv.Items) != 4 || pv.Items[0].Name != "🇩🇪 DE-1 · VLESS" {
		t.Fatalf("naming preview: %+v", pv)
	}
	if st := p.call("POST", "api/naming", tpl, nil); st != 200 {
		t.Fatalf("save naming: %d", st)
	}
	names := func() map[string]string {
		lines, _, _ := getSub(t, urlAli)
		m := map[string]string{}
		for _, ln := range lines {
			l := mustParse(t, ln)
			m[l.Protocol()] = l.Remark()
		}
		return m
	}
	want := map[string]string{"vless": "🇩🇪 DE-1 · VLESS", "vmess": "🇩🇪 DE-2 · VMess", "trojan": "TJ", "hysteria2": "🇳🇱 NL-1 · Hy2"}
	if got := names(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("templated names: %v", got)
	}
	// source B keeps its original names; a config's own country wins
	p.call("POST", "api/source/save", map[string]any{"id": idB, "name": "B", "url": sB.URL + "/x", "enabled": true, "interval": 10, "nameMode": "original"}, nil)
	var vmID string
	for _, c := range cA.Configs {
		if c.Proto == "vmess" {
			vmID = c.ID
		}
	}
	p.call("POST", "api/configs/override", map[string]any{"source": idA, "id": vmID, "country": "fi"}, nil)
	want["hysteria2"], want["vmess"] = "NL-hy2", "🇫🇮 FI-1 · VMess"
	if got := names(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("original mode / config country: %v", got)
	}
	if code := p.call("POST", "api/configs/override", map[string]any{"source": idA, "id": vmID, "country": "XX"}, nil); code != 400 {
		t.Fatalf("bad country accepted: %d", code)
	}
	// empty template: back to the v0.1.0 names
	p.call("POST", "api/naming", map[string]any{}, nil)
	p.call("POST", "api/configs/override", map[string]any{"source": idA, "id": vmID}, nil)
	if got := names(); got["vless"] != "🇩🇪 A | DE-reality-9GB📊" || got["vmess"] != "🇩🇪 A | VM-DE" || got["trojan"] != "🇩🇪 A | TJ" || got["hysteria2"] != "NL-hy2" {
		t.Fatalf("legacy names after clearing the template: %v", got)
	}

	// disable a user: 404
	p.call("POST", "api/user/save", map[string]any{"id": u2.ID, "name": "sara", "enabled": false, "all": true}, nil)
	if _, _, code := getSub(t, urlSara); code != 404 {
		t.Fatalf("disabled user: %d", code)
	}

	// backup and restore
	req, _ = http.NewRequest("GET", p.base+"api/backup", nil)
	resp, err := p.c.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("backup: %v", err)
	}
	backup, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	p.call("POST", "api/user/delete", map[string]string{"id": u1.ID}, nil)
	if _, _, code := getSub(t, urlAli); code != 404 {
		t.Fatal("deleted user still served")
	}
	var bk map[string]any
	_ = json.Unmarshal(backup, &bk)
	if code := p.call("POST", "api/restore", bk, nil); code != 200 {
		t.Fatalf("restore: %d", code)
	}
	if lines, _, code = getSub(t, urlAli); code != 200 || len(lines) != 4 {
		t.Fatalf("after restore: %d %q", code, lines)
	}
	// data files are private
	for _, f := range []string{"panel.json", "data.json"} {
		if fi, err := os.Stat(filepath.Join(dir, f)); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("%s mode: %v", f, fi.Mode())
		}
	}
}
