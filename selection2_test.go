package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// data.json as v0.3.0 wrote it: legacy IDs (strict key hashes), includeNew,
// no selectMode, a manual name and country, a user picking two configs.
func TestMigrateFromV030(t *testing.T) {
	dir := t.TempDir()
	f := &feed{}
	links := cfFeed(12, 0, true)
	f.set(links)
	cfgs := ParseConfigs(links) // v0.3.0 IDs
	sets := map[string]any{}
	for i, c := range cfgs {
		set := map[string]any{"include": i == 3 || i == 7, "alt": hashID(c.Link.AltKey()), "seen": 1700000000}
		if i == 7 {
			set["remark"], set["country"] = "My pick", "nl"
		}
		sets[c.ID] = set
	}
	srv := newFeedServer(t, f)
	data := map[string]any{
		"sources": []any{map[string]any{"id": "cf", "name": "CF", "url": srv + "/sub", "enabled": true, "interval": 10, "includeNew": true, "prefix": false, "configs": sets, "created": 1}},
		"users": []any{
			map[string]any{"id": "u1", "name": "u", "token": testToken, "enabled": true, "all": false, "infoMode": "none", "created": 1,
				"pick": map[string]any{"cf": []string{cfgs[3].ID, cfgs[7].ID}}},
		},
		"settings": map[string]any{"title": "SubMaster", "updateHours": 1},
	}
	b, _ := json.Marshal(data)
	if err := os.WriteFile(filepath.Join(dir, "data.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	cb, _ := json.Marshal(cacheFile{FetchedAt: 1700000000, Body: strings.Join(links, "\n")})
	_ = os.MkdirAll(filepath.Join(dir, "cache"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "cache", "cf.json"), cb, 0o600)

	a, err := NewApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.loadCaches()
	st := a.store.Get()
	s := st.Source("cf")
	if s.SelectMode != selectAll || !s.IncludeNew {
		t.Fatalf("includeNew:true must become selectMode all, got %q", s.SelectMode)
	}
	for i, c := range a.rtSnap("cf").Configs {
		if c.ID != cfgs[i].ID {
			t.Fatalf("config %d: stored ID %s changed to %s", i, cfgs[i].ID, c.ID)
		}
	}
	if len(s.Configs) != 12 {
		t.Fatalf("migration added or dropped sets: %d", len(s.Configs))
	}
	if n := len(subHosts(a)); n != 2 {
		t.Fatalf("user's picks after the upgrade: %d configs, want 2", n)
	}
	// the admin switches to "only the ones I pick", then the feed rotates
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "mode": "only"})
	f.set(cfFeed(13, 1, true))
	refresh(t, a, "cf")
	st = a.store.Get()
	now := a.rtSnap("cf").Configs
	if now[7].ID != cfgs[7].ID || now[3].ID != cfgs[3].ID {
		t.Fatalf("picked configs lost their IDs: %s %s", now[3].ID, now[7].ID)
	}
	set := st.Source("cf").Configs[now[7].ID]
	if set.Remark != "My pick" || set.Country != "nl" || !set.Include {
		t.Fatalf("manual name / country / selection not carried: %+v", set)
	}
	if n := includedCount(a, "cf"); n != 2 {
		t.Fatalf("%d included, want 2 (the 13th config is new, mode only)", n)
	}
	got := subHosts(a)
	if len(got) != 2 {
		t.Fatalf("user subscription: %v", got)
	}
	// a v0.3.0 source with includeNew:false is an allowlist
	st2 := &State{Sources: []*Source{{ID: "x", IncludeNew: false}}}
	st2.normalize()
	if st2.Sources[0].SelectMode != selectOnly {
		t.Fatal("includeNew:false must become selectMode only")
	}
}

func newFeedServer(t *testing.T, f *feed) string {
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return srv.URL
}

// Bulk buttons: one request for every config (not the visible ones), and
// they set the "new configs" choice; the source form and old cached panel
// pages keep it; unknown IDs from a stale list are not stored.
func TestBulkAndModes(t *testing.T) {
	f := &feed{}
	f.set(cfFeed(30, 0, true))
	a, srv := selApp(t, f)
	refresh(t, a, "cf")
	r := post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	if r["selectMode"] != selectOnly || includedCount(a, "cf") != 0 {
		t.Fatalf("select none: %v, %d included", r, includedCount(a, "cf"))
	}
	r = post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{"deadbeef0000", a.rtSnap("cf").Configs[0].ID}, "include": true})
	if r["stale"].(float64) != 1 || a.store.Get().Source("cf").Configs["deadbeef0000"] != nil {
		t.Fatalf("stale id stored: %v", r)
	}
	// the source form (new panel) keeps "only"
	src := map[string]any{"id": "cf", "name": "CF", "url": srv.URL + "/sub", "interval": 10, "enabled": true, "selectMode": "only"}
	post(t, a.apiSourceSave, src)
	if s := a.store.Get().Source("cf"); s.SelectMode != selectOnly || s.IncludeNew {
		t.Fatalf("source save changed the mode: %q", s.SelectMode)
	}
	// a v0.3.0 panel page (cached JS) sends includeNew only
	delete(src, "selectMode")
	src["includeNew"] = false
	post(t, a.apiSourceSave, src)
	if s := a.store.Get().Source("cf"); s.SelectMode != selectOnly || includedCount(a, "cf") != 1 {
		t.Fatalf("old form: mode %q, %d included", s.SelectMode, includedCount(a, "cf"))
	}
	f.set(cfFeed(30, 1, true))
	refresh(t, a, "cf")
	if includedCount(a, "cf") != 1 {
		t.Fatalf("after refresh: %d", includedCount(a, "cf"))
	}
	r = post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": true})
	if r["selectMode"] != selectAll || includedCount(a, "cf") != 30 {
		t.Fatalf("select all: %v %d", r, includedCount(a, "cf"))
	}
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{a.rtSnap("cf").Configs[0].ID}, "include": false})
	f.set(cfFeed(31, 2, true))
	refresh(t, a, "cf")
	if n := includedCount(a, "cf"); n != 30 { // 29 kept + the new one (mode all)
		t.Fatalf("mode all: %d included, want 30", n)
	}
	if code := postCode(a.apiConfigsInclude, map[string]any{"source": "cf", "mode": "bogus"}); code != 400 {
		t.Fatalf("bad mode accepted: %d", code)
	}
}

func postCode(h http.HandlerFunc, body any) int {
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("POST", "/api/x", bytes.NewReader(b)))
	return w.Code
}

// A slightly changed link keeps its manual name, country and selection;
// an unrelated new config does not take them.
func TestFuzzyCarryOver(t *testing.T) {
	base := []string{
		"vless://aaaa-1@de.example.com:443?type=ws&security=tls&sni=de.example.com&path=%2Fa#DE 1",
		"trojan://pw2@nl.example.com:8443?security=tls&type=grpc&serviceName=g#NL 2",
		"vmess://" + vmB64(map[string]any{"v": "2", "ps": "FR 3", "add": "fr.example.com", "port": 2083, "id": "cccc-3", "net": "ws", "path": "/v", "tls": "tls", "host": "cdn.fr"}),
		"ss://YWVzLTI1Ni1nY206cGFzcw@4.4.4.4:8388#SS 4",
	}
	f := &feed{}
	f.set(base)
	a, _ := selApp(t, f)
	refresh(t, a, "cf")
	ids := []string{}
	for _, c := range a.rtSnap("cf").Configs {
		ids = append(ids, c.ID)
	}
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	for _, id := range ids {
		post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{id}, "include": true})
		post(t, a.apiConfigOverride, map[string]any{"source": "cf", "id": id, "remark": "own " + id, "country": "de"})
	}
	changed := []string{
		"vmess://" + vmB64(map[string]any{"v": "2", "ps": "FR 3 · 9GB", "add": "8.8.8.8", "port": 2083, "id": "cccc-3", "net": "ws", "path": "/v?x=1", "tls": "tls", "host": "cdn.fr"}), // address rotated
		"ss://YWVzLTI1Ni1nY206cGFzcw@4.4.4.4:8399#SS 4 new port",                                                       // port moved
		"vless://bbbb-new@other.example.com:443?type=tcp&security=reality&sni=x.com#brand new",                         // unrelated
		"vless://aaaa-1@de.example.com:443?type=ws&security=tls&sni=de.example.com&path=%2Fb%3Fed%3D2048#DE 1 | 3.2GB", // path + remark
		"trojan://pw2@nl.example.com:8443?security=tls&type=grpc&serviceName=g&mode=multi#NL 2 (ping 99)",              // extra param
	}
	f.set(changed)
	refresh(t, a, "cf")
	st := a.store.Get()
	now := a.rtSnap("cf").Configs
	want := map[int]string{0: ids[2], 1: ids[3], 3: ids[0], 4: ids[1]}
	for i, id := range want {
		if now[i].ID != id {
			t.Errorf("changed link %d: id %s, want %s", i, now[i].ID, id)
		}
		set := st.Source("cf").Configs[now[i].ID]
		if set == nil || !set.Include || set.Remark != "own "+id || !strings.EqualFold(set.Country, "de") {
			t.Errorf("changed link %d lost its choices: %+v", i, set)
		}
	}
	if set := st.Source("cf").Configs[now[2].ID]; set == nil || set.Include || set.Remark != "" {
		t.Errorf("unrelated new config took choices: %+v", set)
	}
	if n := len(subHosts(a)); n != 4 {
		t.Errorf("subscription: %d configs, want 4", n)
	}
}

func vmB64(m map[string]any) string {
	b, _ := json.Marshal(m)
	return base64.StdEncoding.EncodeToString(b)
}

// BPB-style feed: one clean IP list times several ports, a random path and
// a new remark every fetch; the IP list rotates.
func TestSelectionManyPortsSameAddress(t *testing.T) {
	gen := func(round int) []string {
		out := []string{}
		for ip := 0; ip < 8; ip++ {
			for _, p := range cfPorts {
				out = append(out, fmt.Sprintf("vless://same-uuid@162.159.%d.%d:%d?security=tls&sni=bpb.pages.dev&type=ws&host=bpb.pages.dev&path=%%2F%d%d#%%F0%%9F%%92%%A6%%20BPB%%20-%%20%d%%20-%%20%d",
					round%3, ip+round*8, p, round, ip*p, ip, p))
			}
		}
		return out
	}
	f := &feed{}
	f.set(gen(0))
	a, _ := selApp(t, f)
	refresh(t, a, "cf")
	c := a.rtSnap("cf").Configs
	if len(c) != 48 {
		t.Fatalf("%d configs", len(c))
	}
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{c[0].ID, c[13].ID, c[47].ID}, "include": true})
	for round := 1; round < 5; round++ {
		f.set(gen(round))
		refresh(t, a, "cf")
		if n := includedCount(a, "cf"); n != 3 {
			t.Fatalf("round %d: %d included", round, n)
		}
		now := a.rtSnap("cf").Configs
		for _, i := range []int{0, 13, 47} {
			if now[i].ID != c[i].ID {
				t.Fatalf("round %d: slot %d changed id", round, i)
			}
		}
		if len(a.store.Get().Source("cf").Configs) != 48 {
			t.Fatalf("round %d: %d stored sets (ghosts pile up)", round, len(a.store.Get().Source("cf").Configs))
		}
	}
}
