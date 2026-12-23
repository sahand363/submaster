package main

// v0.3.1: the admin's config choices must survive upstream refreshes of
// free / public feeds (CF-worker style) whose links change on every fetch:
// rotating remarks with counters, clean IPs, random paths, new order.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type feed struct {
	mu    sync.Mutex
	links []string
}

func (f *feed) set(l []string) { f.mu.Lock(); f.links = l; f.mu.Unlock() }
func (f *feed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _ = w.Write([]byte(strings.Join(f.links, "\n")))
}

var cfPorts = []int{443, 8443, 2053, 2083, 2087, 2096}

// cfLink: one config of a CF-worker style feed. round changes what such
// feeds change between fetches: the clean IP (when rotateIP), the random
// path and the remark with its traffic counter.
func cfLink(i, round int, rotateIP bool) string {
	ip := fmt.Sprintf("104.%d.%d.%d", 16+i%8, i, 10+i)
	if rotateIP {
		ip = fmt.Sprintf("172.%d.%d.%d", 64+(i+round*7)%20, (i*3+round*11)%250, (i+round*13)%250)
	}
	path := url.QueryEscape(fmt.Sprintf("/r%d%dx?ed=2560", round*977+i, round))
	remark := url.PathEscape(fmt.Sprintf("🇩🇪 Free-%d | %d.%dGB left | ping %dms", i+1, 50-round, i%10, 40+round*3+i))
	return fmt.Sprintf("vless://d342d11e-d424-4583-b36e-524ab1f0afa4@%s:%d?encryption=none&security=tls&sni=w.example.workers.dev&fp=chrome&type=ws&host=w.example.workers.dev&path=%s#%s",
		ip, cfPorts[i%len(cfPorts)], path, remark)
}

func cfFeed(n, round int, rotateIP bool) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = cfLink(i, round, rotateIP)
	}
	return out
}

// selApp: an App with one source on f and one user who gets everything.
func selApp(t *testing.T, f *feed) (*App, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	a, err := NewApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.SubPath, a.cfg.Port, a.cfg.PublicHost = "/s3cret/", 2096, "sub.example.com"
	err = a.store.Update(func(st *State) error {
		st.Sources = []*Source{{ID: "cf", Name: "CF", URL: srv.URL + "/sub", Enabled: true, IncludeNew: true, Configs: map[string]*ConfigSet{}}}
		st.Users = []*User{{ID: "u1", Name: "u", Token: testToken, Enabled: true, All: true, InfoMode: "none"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return a, srv
}

// post calls a panel API handler the way the panel's JavaScript does.
func post(t *testing.T, h http.HandlerFunc, body any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("POST", "/api/x", bytes.NewReader(b)))
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 {
		t.Fatalf("api: %d %s", w.Code, w.Body.String())
	}
	return out
}

// refresh fetches a source now; a refresh already running (a source save
// starts one) is waited for first.
func refresh(t *testing.T, a *App, id string) {
	t.Helper()
	for i := 0; ; i++ {
		for j := 0; j < 500 && a.rtSnap(id).Busy; j++ {
			time.Sleep(10 * time.Millisecond)
		}
		err := a.Refresh(id)
		if err == nil {
			return
		}
		if err.Error() != "already refreshing" || i > 20 {
			t.Fatal(err)
		}
	}
}

// subHosts: "host:port" of every config the user's subscription carries.
func subHosts(a *App) []string {
	st := a.store.Get()
	cfgs, _ := a.BuildUser(st, st.Users[0], nil)
	out := []string{}
	for _, c := range cfgs {
		out = append(out, c.Link.Host()+":"+c.Link.Port())
	}
	sort.Strings(out)
	return out
}

func includedCount(a *App, id string) int {
	return a.status(a.store.Get().Source(id)).Included
}

// The user's report: deselect all configs of a source, pick 3, and after
// the next refresh every config is selected again.
func TestSelectionSurvivesRotatingFeed(t *testing.T) {
	f := &feed{}
	f.set(cfFeed(50, 0, true))
	a, _ := selApp(t, f)
	refresh(t, a, "cf")
	cfgs := a.rtSnap("cf").Configs
	if len(cfgs) != 50 || includedCount(a, "cf") != 50 {
		t.Fatalf("first fetch: %d configs, %d included", len(cfgs), includedCount(a, "cf"))
	}
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	picked := []int{4, 17, 33}
	for _, i := range picked {
		post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{cfgs[i].ID}, "include": true})
	}
	if n := len(subHosts(a)); n != 3 {
		t.Fatalf("after picking: %d configs in the subscription, want 3", n)
	}
	for round := 1; round <= 4; round++ {
		f.set(cfFeed(50, round, true))
		refresh(t, a, "cf")
		if n := includedCount(a, "cf"); n != 3 {
			t.Fatalf("round %d: %d configs included after a refresh, want 3", round, n)
		}
		if n := len(subHosts(a)); n != 3 {
			t.Fatalf("round %d: %d configs in the subscription, want 3", round, n)
		}
		// the same slots stay picked (the feed keeps its order here)
		now := a.rtSnap("cf").Configs
		st := a.store.Get()
		for _, i := range picked {
			if set := st.Source("cf").Configs[now[i].ID]; set == nil || !set.Include {
				t.Fatalf("round %d: config #%d lost its selection", round, i)
			}
		}
	}
	// a 51st config appears: not added, the admin picked only 3
	f.set(cfFeed(51, 9, true))
	refresh(t, a, "cf")
	if n := includedCount(a, "cf"); n != 3 {
		t.Fatalf("a new upstream config was added: %d included", n)
	}
}

// A feed that keeps its servers but shuffles their order and changes the
// remark and path on every fetch: exactly the picked servers stay.
func TestSelectionSurvivesShuffleAndRemarks(t *testing.T) {
	f := &feed{}
	f.set(cfFeed(45, 0, false))
	a, _ := selApp(t, f)
	refresh(t, a, "cf")
	cfgs := a.rtSnap("cf").Configs
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	want := []string{}
	for _, i := range []int{2, 20, 40, 41} {
		post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{cfgs[i].ID}, "include": true})
		want = append(want, cfgs[i].Link.Host()+":"+cfgs[i].Link.Port())
	}
	sort.Strings(want)
	rng := rand.New(rand.NewSource(7))
	for round := 1; round <= 3; round++ {
		l := cfFeed(45, round, false)
		rng.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
		f.set(l)
		refresh(t, a, "cf")
		if got := subHosts(a); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("round %d: subscription has %v, want %v", round, got, want)
		}
	}
}

// Saving the source form (same URL, or a changed URL that fetches again)
// and saving one config's edit never brings the other configs back.
func TestSaveKeepsSelection(t *testing.T) {
	f := &feed{}
	f.set(cfFeed(40, 0, true))
	a, srv := selApp(t, f)
	refresh(t, a, "cf")
	cfgs := a.rtSnap("cf").Configs
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "all": true, "include": false})
	post(t, a.apiConfigsInclude, map[string]any{"source": "cf", "ids": []string{cfgs[1].ID, cfgs[2].ID}, "include": true})
	// the source form as the panel sends it (includeNew still ticked)
	src := map[string]any{"id": "cf", "name": "CF renamed", "url": srv.URL + "/sub", "interval": 10, "enabled": true, "includeNew": true}
	post(t, a.apiSourceSave, src)
	if n := includedCount(a, "cf"); n != 2 {
		t.Fatalf("after saving the source: %d included", n)
	}
	f.set(cfFeed(40, 1, true))
	src["url"] = srv.URL + "/sub?changed=1"
	post(t, a.apiSourceSave, src)
	refresh(t, a, "cf") // the save starts a refresh; wait for one to finish
	if n := includedCount(a, "cf"); n != 2 {
		t.Fatalf("after saving with a new URL and a refresh: %d included", n)
	}
	// edit one config's name after the feed changed under the open list
	f.set(cfFeed(40, 2, true))
	refresh(t, a, "cf")
	post(t, a.apiConfigOverride, map[string]any{"source": "cf", "id": cfgs[5].ID, "remark": "mine"})
	if n := includedCount(a, "cf"); n != 2 {
		t.Fatalf("after editing a config: %d included", n)
	}
	f.set(cfFeed(40, 3, true))
	refresh(t, a, "cf")
	if n := len(subHosts(a)); n != 2 {
		t.Fatalf("subscription has %d configs, want 2", n)
	}
}
