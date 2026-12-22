package main

// Reading the upstream subscriptions. SubMaster only ever sends GET
// requests to the source URLs: upstream panels are never changed.

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const defaultUA = "v2rayNG/1.9.16"

// Config: one upstream config as last fetched.
type Config struct {
	ID   string
	Link *Link
}

// srcRT: what SubMaster knows about a source right now (not in data.json).
type srcRT struct {
	Configs []*Config
	Info    *UserInfo
	Title   string
	LastTry int64
	LastOK  int64
	LastErr string
	Busy    bool
}

// cacheFile: the last good copy of a source, plus the last attempt.
type cacheFile struct {
	FetchedAt int64  `json:"fetchedAt"`
	Body      string `json:"body"`
	UserInfo  string `json:"userInfo,omitempty"`
	Title     string `json:"title,omitempty"`
	LastTry   int64  `json:"lastTry,omitempty"`
	LastErr   string `json:"lastErr,omitempty"`
}

func (a *App) cachePath(id string) string { return filepath.Join(a.dir, "cache", id+".json") }

func (a *App) rtGet(id string) *srcRT {
	a.rtMu.Lock()
	defer a.rtMu.Unlock()
	r := a.rt[id]
	if r == nil {
		r = &srcRT{}
		a.rt[id] = r
	}
	return r
}

// rtSnap: a copy that is safe to read without the lock.
func (a *App) rtSnap(id string) srcRT {
	a.rtMu.Lock()
	defer a.rtMu.Unlock()
	if r := a.rt[id]; r != nil {
		return *r
	}
	return srcRT{}
}

// ParseConfigs parses share links and gives each one its stable ID.
func ParseConfigs(lines []string) []*Config {
	out := []*Config{}
	seen := map[string]int{}
	for _, ln := range lines {
		l, err := ParseLink(ln)
		if err != nil {
			continue
		}
		id := hashID(l.IDKey())
		seen[id]++
		if n := seen[id]; n > 1 { // the same server twice: number them in order
			id = fmt.Sprintf("%s-%d", id, n)
		}
		out = append(out, &Config{ID: id, Link: l})
	}
	return out
}

// loadCaches fills the runtime from the cache files (at start).
func (a *App) loadCaches() {
	for _, s := range a.store.Get().Sources {
		b, err := os.ReadFile(a.cachePath(s.ID))
		if err != nil {
			continue
		}
		var c cacheFile
		if json.Unmarshal(b, &c) != nil {
			continue
		}
		r := a.rtGet(s.ID)
		a.rtMu.Lock()
		r.LastTry, r.LastErr, r.LastOK, r.Title = c.LastTry, c.LastErr, c.FetchedAt, c.Title
		if lines, err := DecodeSub([]byte(c.Body)); err == nil {
			r.Configs = ParseConfigs(lines)
		}
		if u, ok := ParseUserInfo(c.UserInfo); ok {
			r.Info = &u
		}
		a.rtMu.Unlock()
	}
}

func sourceClient(s *Source) (*http.Client, error) {
	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: s.Insecure}, //nolint:gosec // the admin's choice per source
	}
	if p := strings.TrimSpace(s.Proxy); p != "" {
		u, err := url.Parse(p)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("bad proxy URL %q (use http://host:port or socks5://user:pass@host:port)", p)
		}
		switch strings.ToLower(u.Scheme) {
		case "http", "https", "socks5":
		case "socks5h", "socks":
			u.Scheme = "socks5" // Go sends the host name to the proxy anyway
		default:
			return nil, fmt.Errorf("proxy scheme %q not supported (http, https, socks5)", u.Scheme)
		}
		tr.Proxy = http.ProxyURL(u)
	}
	return &http.Client{Timeout: 60 * time.Second, Transport: tr}, nil
}

type fetchResult struct {
	body     []byte
	userInfo string
	title    string
}

func fetchURL(s *Source) (fetchResult, error) {
	var r fetchResult
	c, err := sourceClient(s)
	if err != nil {
		return r, err
	}
	req, err := http.NewRequest("GET", strings.TrimSpace(s.URL), nil)
	if err != nil {
		return r, err
	}
	req.Header.Set("User-Agent", orDefault(s.UserAgent, defaultUA))
	req.Header.Set("Accept", "*/*")
	resp, err := c.Do(req)
	if err != nil {
		return r, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return r, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return r, fmt.Errorf("HTTP %s", resp.Status)
	}
	r.body, r.userInfo, r.title = body, resp.Header.Get("Subscription-Userinfo"), resp.Header.Get("Profile-Title")
	return r, nil
}

// Refresh fetches one source now. On failure the cached copy stays in use.
func (a *App) Refresh(id string) error {
	st := a.store.Get()
	s := st.Source(id)
	if s == nil {
		return errors.New("no such source")
	}
	r := a.rtGet(id)
	a.rtMu.Lock()
	if r.Busy {
		a.rtMu.Unlock()
		return errors.New("already refreshing")
	}
	r.Busy = true
	a.rtMu.Unlock()
	defer func() { a.rtMu.Lock(); r.Busy = false; a.rtMu.Unlock() }()

	now := nowUnix()
	res, err := fetchURL(s)
	var cfgs []*Config
	if err == nil {
		var lines []string
		if lines, err = DecodeSub(res.body); err == nil {
			cfgs = ParseConfigs(lines)
		}
	}
	var cf cacheFile
	if b, e := os.ReadFile(a.cachePath(id)); e == nil {
		_ = json.Unmarshal(b, &cf)
	}
	cf.LastTry = now
	a.rtMu.Lock()
	r.LastTry = now
	if err != nil {
		r.LastErr = shortErr(err)
		cf.LastErr = r.LastErr
		a.rtMu.Unlock()
		a.saveCache(id, cf)
		log.Printf("source %s (%s): %v", s.Name, id, err)
		return err
	}
	r.LastErr, r.LastOK, r.Configs, r.Title = "", now, cfgs, decodeTitle(res.title)
	r.Info = nil
	if u, ok := ParseUserInfo(res.userInfo); ok {
		r.Info = &u
	}
	a.rtMu.Unlock()
	cf = cacheFile{FetchedAt: now, Body: string(res.body), UserInfo: res.userInfo, Title: r.Title, LastTry: now}
	a.saveCache(id, cf)
	return a.reconcile(id, cfgs)
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// decodeTitle reads profile-title ("base64:…" or plain).
func decodeTitle(t string) string {
	if strings.HasPrefix(t, "base64:") {
		if b, _, ok := decodeB64(strings.TrimPrefix(t, "base64:")); ok {
			return string(b)
		}
	}
	return t
}

func (a *App) saveCache(id string, c cacheFile) {
	b, _ := json.Marshal(c)
	if err := writeAtomic(a.cachePath(id), b, 0o600); err != nil {
		log.Printf("cache %s: %v", id, err)
	}
}

// reconcile records the configs a fetch found: new ones get the source's
// default (include or not), and a config whose port or path changed
// upstream keeps its choices when its looser key (protocol + credential +
// server) still matches exactly one config that disappeared.
func (a *App) reconcile(id string, cfgs []*Config) error {
	now := nowUnix()
	return a.store.Update(func(st *State) error {
		s := st.Source(id)
		if s == nil {
			return nil
		}
		present := map[string]bool{}
		for _, c := range cfgs {
			present[c.ID] = true
		}
		// sets that vanished, by looser key
		gone := map[string][]string{}
		for cid, set := range s.Configs {
			if !present[cid] && set.Alt != "" {
				gone[set.Alt] = append(gone[set.Alt], cid)
			}
		}
		for _, c := range cfgs {
			alt := ""
			if k := c.Link.AltKey(); k != "" {
				alt = hashID(k)
			}
			set := s.Configs[c.ID]
			if set == nil {
				if old := gone[alt]; alt != "" && len(old) == 1 {
					set = s.Configs[old[0]]
					delete(s.Configs, old[0])
					delete(gone, alt)
				} else {
					set = &ConfigSet{Include: s.IncludeNew}
				}
				s.Configs[c.ID] = set
			}
			set.Alt, set.Seen = alt, now
		}
		// forget configs that have been gone for 30 days
		for cid, set := range s.Configs {
			if !present[cid] && set.Seen > 0 && now-set.Seen > 30*86400 {
				delete(s.Configs, cid)
			}
		}
		return nil
	})
}

// fetchLoop refreshes every enabled source on its own interval.
func (a *App) fetchLoop() {
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for {
		now := nowUnix()
		for _, s := range a.store.Get().Sources {
			if !s.Enabled {
				continue
			}
			r := a.rtSnap(s.ID)
			if r.Busy || now-r.LastTry < int64(s.Interval)*60 {
				continue
			}
			id := s.ID
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				_ = a.Refresh(id)
			}()
		}
		wg.Wait()
		time.Sleep(15 * time.Second)
	}
}
