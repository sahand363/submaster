package main

// Building and serving each SubMaster user's merged subscription.

import (
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// OutConfig: one config as a user receives it.
type OutConfig struct {
	SourceID string
	ConfigID string
	Link     *Link
}

// finalLink applies a source's and a config's choices to one upstream
// config. nums: the {n} of every config (computeNumbers), may be nil.
func finalLink(st *State, s *Source, set *ConfigSet, c *Config, nums Numbers) *Link {
	l := c.Link.Clone()
	l.Apply(s.Override.Merge(set.Override))
	remark, legacy := ConfigName(st, s, set, c, nums)
	if remark != c.Link.Remark() || (legacy && (set.Remark != "" || s.Prefix)) {
		l.SetRemark(remark)
	}
	return l
}

// numbers: {n} for the current state, computed once per request.
func (a *App) numbers(st *State) Numbers {
	return computeNumbers(st, func(id string) []*Config { return a.rtSnap(id).Configs })
}

// flagEmoji turns a 2-letter country code into its flag; anything else
// (an emoji already) is kept.
func flagEmoji(f string) string {
	f = strings.TrimSpace(f)
	if len(f) == 2 && isAlpha(f) {
		f = strings.ToUpper(f)
		return string(rune(0x1F1E6+rune(f[0]-'A'))) + string(rune(0x1F1E6+rune(f[1]-'A')))
	}
	return f
}

func isAlpha(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

func userGets(u *User, srcID, cfgID string) bool {
	if u.All {
		return true
	}
	for _, id := range u.Pick[srcID] {
		if id == "*" || id == cfgID {
			return true
		}
	}
	return false
}

// BuildUser returns the configs a user gets: node configs first, then
// sources in order, and the sources ("node:<id>" for nodes) they came from.
func (a *App) BuildUser(st *State, u *User, nums Numbers) ([]OutConfig, []string) {
	if nums == nil {
		nums = a.numbers(st)
	}
	out, used := a.nodeConfigs(st, u) // node configs first (v0.5.0)
	for _, s := range st.Sources {
		if !s.Enabled {
			continue
		}
		r := a.rtSnap(s.ID)
		n := 0
		for _, c := range r.Configs {
			set := s.Configs[c.ID]
			if set == nil || !set.Include || !userGets(u, s.ID, c.ID) || (s.HideInfo && isInfoLink(c.Link)) {
				continue
			}
			out = append(out, OutConfig{s.ID, c.ID, finalLink(st, s, set, c, nums)})
			n++
		}
		if n > 0 {
			used = append(used, s.ID)
		}
	}
	return out, used
}

// userInfoFor: the subscription-userinfo for a user (nil = no header).
func (a *App) userInfoFor(u *User, used []string) *UserInfo {
	switch {
	case u.InfoMode == "none":
		return nil
	case u.hasNodes() && !strings.HasPrefix(u.InfoMode, "src:"):
		return u.nodeInfo() // the user's own limit, expiry and usage on the nodes
	case strings.HasPrefix(u.InfoMode, "src:"):
		r := a.rtSnap(strings.TrimPrefix(u.InfoMode, "src:"))
		return r.Info
	}
	list := []UserInfo{}
	for _, id := range used {
		if r := a.rtSnap(id); r.Info != nil {
			list = append(list, *r.Info)
		}
	}
	if len(list) == 0 {
		return nil
	}
	m := MergeUserInfo(list)
	return &m
}

// handleSub serves <subPath><token>. Anything else is a plain 404 that
// says nothing about the panel.
func (a *App) handleSub(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		http.NotFound(w, r)
		return
	}
	tok := strings.TrimPrefix(r.URL.Path, a.cfg.SubPath)
	if tok == r.URL.Path || tok == "" {
		http.NotFound(w, r)
		return
	}
	st := a.store.Get()
	dash := !st.Settings.Dash.Off
	if strings.HasPrefix(tok, "_/") && dash {
		a.serveDashAsset(w, r, strings.TrimPrefix(tok, "_/"))
		return
	}
	if strings.Contains(tok, "/") {
		http.NotFound(w, r)
		return
	}
	var u *User
	for _, x := range st.Users {
		if len(x.Token) >= 16 && subtle.ConstantTimeCompare([]byte(x.Token), []byte(tok)) == 1 {
			u = x
		}
	}
	if u == nil {
		http.NotFound(w, r)
		return
	}
	if dash && wantsDashboard(r) {
		a.serveDash(w, r, st, u) // a disabled user sees "Disabled" and no links
		return
	}
	if !u.Enabled {
		http.NotFound(w, r)
		return
	}
	if dash && r.URL.Query().Get("format") == "qr" {
		text := a.subURLFor(st, u, r)
		if i := r.URL.Query().Get("i"); i != "" {
			cfgs, _ := a.BuildUser(st, u, nil)
			n, err := strconv.Atoi(i)
			if err != nil || n < 0 || n >= len(cfgs) {
				http.NotFound(w, r)
				return
			}
			text = cfgs[n].Link.String()
		}
		serveQR(w, r, text)
		return
	}
	a.touchUser(u.ID)
	cfgs, used := a.BuildUser(st, u, nil)
	lines := make([]string, 0, len(cfgs))
	for _, c := range cfgs {
		lines = append(lines, c.Link.String())
	}
	body := strings.Join(lines, "\n")
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Profile-Update-Interval", strconv.Itoa(st.Settings.UpdateHours))
	title := orDefault(u.Title, st.Settings.Title)
	h.Set("Profile-Title", "base64:"+base64.StdEncoding.EncodeToString([]byte(title)))
	h.Set("Content-Disposition", `attachment; filename="`+asciiName(title)+`"`)
	if info := a.userInfoFor(u, used); info != nil {
		h.Set("Subscription-Userinfo", info.String())
		a.recordUsage(u, used, info)
	}
	if r.URL.Query().Get("format") != "plain" {
		body = base64.StdEncoding.EncodeToString([]byte(body))
	}
	if r.Method == "HEAD" {
		return
	}
	_, _ = w.Write([]byte(body))
}

func asciiName(s string) string {
	b := strings.Builder{}
	for _, r := range s {
		if r < 128 && r > 31 && r != '"' && r != '\\' {
			b.WriteRune(r)
		}
	}
	return orDefault(strings.TrimSpace(b.String()), "submaster")
}

// touchUser records the last time a user's app fetched the subscription
// (written at most once a minute).
func (a *App) touchUser(id string) {
	a.seenMu.Lock()
	last := a.seen[id]
	now := time.Now()
	if now.Sub(last) < time.Minute {
		a.seenMu.Unlock()
		return
	}
	a.seen[id] = now
	a.seenMu.Unlock()
	go func() {
		_ = a.store.Update(func(st *State) error {
			if u := st.User(id); u != nil {
				u.LastSeen = now.Unix()
			}
			return nil
		})
	}()
}
