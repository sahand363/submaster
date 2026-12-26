package main

// The web panel: login, dashboard, sources, configs, users, settings.

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"golang.org/x/crypto/bcrypt"
)

//go:embed web
var webFS embed.FS

type App struct {
	dir   string
	cfg   PanelConfig
	store *Store
	tls   bool

	sessMu   sync.Mutex
	sessions map[string]time.Time
	fails    map[string][]time.Time

	rtMu sync.Mutex
	rt   map[string]*srcRT

	seenMu sync.Mutex
	seen   map[string]time.Time

	usage    *UsageStore
	nodes    *nodeHub
	nsync    nodeSync
	relay    *nodeHub // the Telegram relay (telegram.go)
	bot      *tgBot
	nodeErrs map[string]string // "<user>/<node>" -> last error (nsync.mu)
}

func NewApp(dir string) (*App, error) {
	st, err := OpenStore(dir)
	if err != nil {
		return nil, err
	}
	c := LoadPanelConfig(dir)
	a := &App{dir: dir, cfg: c, store: st, sessions: map[string]time.Time{}, fails: map[string][]time.Time{},
		rt: map[string]*srcRT{}, seen: map[string]time.Time{}, usage: OpenUsage(dir), nodes: newNodeHub(), nsync: nodeSync{kick: make(chan struct{}, 1), busy: map[string]bool{}}, relay: newNodeHub(), bot: newTgBot()}
	a.tls = c.CertFile != "" && c.KeyFile != ""
	return a, nil
}

func (a *App) host() string {
	if a.cfg.Domain != "" && a.tls {
		return a.cfg.Domain
	}
	return orDefault(a.cfg.PublicHost, "SERVER_IP")
}

func (a *App) scheme() string {
	if a.tls {
		return "https"
	}
	return "http"
}

func (a *App) panelURL() string {
	return fmt.Sprintf("%s://%s:%d%s", a.scheme(), bracketHost(a.host()), a.cfg.Port, a.cfg.BasePath)
}

// subBase: the start of every subscription link (token goes after it).
func (a *App) subBase(st *State) string {
	h := a.host()
	if st != nil && st.Settings.SubHost != "" {
		h = st.Settings.SubHost
	}
	return fmt.Sprintf("%s://%s:%d%s", a.scheme(), bracketHost(h), a.subPort(), a.cfg.SubPath)
}

func (a *App) subPort() int {
	if a.cfg.SubPort == 0 {
		return a.cfg.Port
	}
	return a.cfg.SubPort
}

// ---------- sessions ----------

const cookieName = "submaster_s"

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (a *App) authed(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	exp, ok := a.sessions[c.Value]
	if !ok || time.Now().After(exp) {
		delete(a.sessions, c.Value)
		return false
	}
	return true
}

// sameOrigin: a state-changing request must carry our header (a form or
// image on another site cannot set it) and, when the browser sends Origin,
// come from this panel.
func sameOrigin(r *http.Request) bool {
	if r.Header.Get("X-Requested-With") != "submaster" {
		return false
	}
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return true
}

func (a *App) api(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.authed(r) {
			jsonErr(w, 401, "login required")
			return
		}
		if r.Method != "GET" && !sameOrigin(r) {
			jsonErr(w, 403, "bad request origin")
			return
		}
		h(w, r)
	}
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || !sameOrigin(r) {
		jsonErr(w, 403, "bad request")
		return
	}
	ip := clientIP(r)
	a.sessMu.Lock()
	recent := []time.Time{}
	for _, t := range a.fails[ip] {
		if time.Since(t) < 5*time.Minute {
			recent = append(recent, t)
		}
	}
	a.fails[ip] = recent
	a.sessMu.Unlock()
	if len(recent) >= 5 {
		jsonErr(w, 429, "too many attempts, wait a few minutes")
		return
	}
	var b struct{ User, Pass string }
	_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&b)
	okUser := subtle.ConstantTimeCompare([]byte(b.User), []byte(a.cfg.User)) == 1
	okPass := bcrypt.CompareHashAndPassword([]byte(a.cfg.PassHash), []byte(b.Pass)) == nil
	if !okUser || !okPass {
		a.sessMu.Lock()
		a.fails[ip] = append(a.fails[ip], time.Now())
		a.sessMu.Unlock()
		time.Sleep(700 * time.Millisecond)
		jsonErr(w, 401, "wrong username or password")
		return
	}
	tok := randHex(24)
	a.sessMu.Lock()
	for k, exp := range a.sessions {
		if time.Now().After(exp) {
			delete(a.sessions, k)
		}
	}
	a.sessions[tok] = time.Now().Add(7 * 24 * time.Hour)
	a.sessMu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: a.cfg.BasePath, HttpOnly: true, Secure: a.tls,
		SameSite: http.SameSiteStrictMode, MaxAge: 7 * 24 * 3600})
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		a.sessMu.Lock()
		delete(a.sessions, c.Value)
		a.sessMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: a.cfg.BasePath, MaxAge: -1})
	jsonOK(w, map[string]any{"ok": true})
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 8<<20))
	return d.Decode(v)
}

// ---------- routes ----------

// Routes: the panel under its secret path, and the subscription path when
// it shares the panel's port. Everything else is a bare 404.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	b := a.cfg.BasePath
	sub, _ := fs.Sub(webFS, "web")
	static := http.StripPrefix(b, http.FileServer(http.FS(sub)))
	mux.HandleFunc(b+"api/login", a.handleLogin)
	mux.HandleFunc(b+"api/logout", a.handleLogout)
	mux.HandleFunc(b+"api/me", func(w http.ResponseWriter, r *http.Request) {
		jsonOK(w, map[string]any{"authed": a.authed(r), "version": version})
	})
	mux.HandleFunc(b+"api/state", a.api(a.apiState))
	mux.HandleFunc(b+"api/configs", a.api(a.apiConfigs))
	mux.HandleFunc(b+"api/source/save", a.api(a.apiSourceSave))
	mux.HandleFunc(b+"api/source/delete", a.api(a.apiSourceDelete))
	mux.HandleFunc(b+"api/source/refresh", a.api(a.apiSourceRefresh))
	mux.HandleFunc(b+"api/configs/include", a.api(a.apiConfigsInclude))
	mux.HandleFunc(b+"api/configs/override", a.api(a.apiConfigOverride))
	mux.HandleFunc(b+"api/user/save", a.api(a.apiUserSave))
	mux.HandleFunc(b+"api/user/delete", a.api(a.apiUserDelete))
	mux.HandleFunc(b+"api/user/token", a.api(a.apiUserToken))
	mux.HandleFunc(b+"api/user/preview", a.api(a.apiUserPreview))
	mux.HandleFunc(b+"api/settings", a.api(a.apiSettings))
	mux.HandleFunc(b+"api/backup", a.api(a.apiBackup))
	mux.HandleFunc(b+"api/shop", a.api(a.apiShop))
	mux.HandleFunc(b+"api/shop/plan", a.api(a.apiShopPlan))
	mux.HandleFunc(b+"api/shop/order", a.api(a.apiShopOrder))
	mux.HandleFunc(b+"api/restore", a.api(a.apiRestore))
	mux.HandleFunc(b+"api/qr", a.api(a.apiQR))
	mux.HandleFunc(b+"api/countries", a.api(a.apiCountries))
	mux.HandleFunc(b+"api/naming", a.api(a.apiNaming))
	mux.HandleFunc(b+"api/naming/preview", a.api(a.apiNamingPreview))
	mux.HandleFunc(b+"api/dash", a.api(a.apiDash))
	mux.HandleFunc(b+"api/nodes", a.api(a.apiNodes))
	mux.HandleFunc(b+"api/node/add", a.api(a.apiNodeAdd))
	mux.HandleFunc(b+"api/node/save", a.api(a.apiNodeSave))
	mux.HandleFunc(b+"api/node/code", a.api(a.apiNodeCode))
	mux.HandleFunc(b+"api/node/delete", a.api(a.apiNodeDelete))
	mux.HandleFunc(b+"api/node/test", a.api(a.apiNodeTest))
	mux.HandleFunc(b+"api/node/remove", a.api(a.apiNodeRemoveClient))
	mux.HandleFunc(b+"api/telegram", a.api(a.apiTelegram))
	mux.HandleFunc(b, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == b || r.URL.Path == b+"index.html" {
			w.Header().Set("Cache-Control", "no-store")
		}
		static.ServeHTTP(w, r)
	})
	if b != "/" {
		mux.HandleFunc(strings.TrimSuffix(b, "/"), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, b, http.StatusFound)
		})
	}
	sharedSub := a.subPort() == a.cfg.Port
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sharedSub && strings.HasPrefix(r.URL.Path, a.cfg.SubPath) && a.cfg.SubPath != b {
			a.subOrNode(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, strings.TrimSuffix(b, "/")) {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
}

// SubRoutes: the separate subscription port.
func (a *App) SubRoutes() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, a.cfg.SubPath) {
			http.NotFound(w, r)
			return
		}
		a.subOrNode(w, r)
	})
}

// subOrNode: the subscription path also holds the nodes' poll address.
func (a *App) subOrNode(w http.ResponseWriter, r *http.Request) {
	if a.isNodePath(r.URL.Path) {
		a.handleNodePoll(w, r)
		return
	}
	if a.isRelayPath(r.URL.Path) {
		a.handleRelayPoll(w, r)
		return
	}
	a.handleSub(w, r)
}

// ---------- API ----------

type srcStatus struct {
	LastTry  int64     `json:"lastTry"`
	LastOK   int64     `json:"lastOK"`
	LastErr  string    `json:"lastErr,omitempty"`
	Busy     bool      `json:"busy"`
	Count    int       `json:"count"`
	Included int       `json:"included"`
	Info     *UserInfo `json:"info,omitempty"`
	Title    string    `json:"title,omitempty"`
}

func (a *App) status(s *Source) srcStatus {
	r := a.rtSnap(s.ID)
	inc := 0
	for _, c := range r.Configs {
		if set := s.Configs[c.ID]; set != nil && set.Include {
			inc++
		}
	}
	return srcStatus{r.LastTry, r.LastOK, r.LastErr, r.Busy, len(r.Configs), inc, r.Info, r.Title}
}

func (a *App) apiState(w http.ResponseWriter, r *http.Request) {
	st := a.store.Get()
	type srcOut struct {
		*Source
		Configs any       `json:"configs,omitempty"`
		Status  srcStatus `json:"status"`
	}
	type userOut struct {
		*User
		URL       string            `json:"url"`
		Count     int               `json:"count"`
		Used      int64             `json:"used"`      // on nodes (v0.5.0)
		NodeState string            `json:"nodeState"` // "" active, off, expired, traffic
		NodeErrs  map[string]string `json:"nodeErrs,omitempty"`
	}
	srcs := []srcOut{}
	for _, s := range st.Sources {
		srcs = append(srcs, srcOut{Source: s, Status: a.status(s)})
	}
	users := []userOut{}
	base := a.subBase(st)
	nums := a.numbers(st)
	for _, u := range st.Users {
		cfgs, _ := a.BuildUser(st, u, nums)
		up, down := u.nodeUsage()
		u.NodeLinks, u.NodeLinksAt = nil, nil // not needed in the panel
		users = append(users, userOut{u, base + u.Token, len(cfgs), up + down, u.nodeState(nowUnix()), a.userNodeErrs(u.ID)})
	}
	jsonOK(w, map[string]any{
		"version": version, "admin": a.cfg.User, "panelURL": a.panelURL(), "subBase": base,
		"subPort": a.subPort(), "tls": a.tls, "domain": a.cfg.Domain,
		"settings": st.Settings, "sources": srcs, "users": users, "now": nowUnix(),
		"dashThemes": dashThemes, "dashApps": dashApps, "nodes": a.nodeList(st),
	})
}

type cfgOut struct {
	ID        string   `json:"id"`
	Proto     string   `json:"proto"`
	Remark    string   `json:"remark"`
	Host      string   `json:"host"`
	Port      string   `json:"port"`
	Net       string   `json:"net"`
	Sec       string   `json:"sec"`
	SNI       string   `json:"sni"`
	HostHdr   string   `json:"hostHdr"`
	Editable  bool     `json:"editable"`
	Include   bool     `json:"include"`
	Override  Override `json:"override"`
	RemarkOv  string   `json:"remarkOv"`
	OutHost   string   `json:"outHost"`
	OutPort   string   `json:"outPort"`
	OutRemark string   `json:"outRemark"`
	Out       string   `json:"out"`
	Country   string   `json:"country"`   // country the name uses ("" = none)
	CountryOv string   `json:"countryOv"` // set by hand for this config
	Detected  string   `json:"detected"`  // found in the upstream remark
	Info      bool     `json:"info"`      // info-only link (traffic / expiry text)
}

func (a *App) apiConfigs(w http.ResponseWriter, r *http.Request) {
	st := a.store.Get()
	s := st.Source(r.URL.Query().Get("source"))
	if s == nil {
		jsonErr(w, 404, "no such source")
		return
	}
	out := []cfgOut{}
	nums := a.numbers(st)
	for _, c := range a.rtSnap(s.ID).Configs {
		set := s.Configs[c.ID]
		if set == nil {
			set = &ConfigSet{}
		}
		fl := finalLink(st, s, set, c, nums)
		l := c.Link
		out = append(out, cfgOut{c.ID, l.Protocol(), l.Remark(), l.Host(), l.Port(), l.Network(), l.Security(), l.SNI(), l.HostHeader(),
			l.CanEdit(), set.Include, set.Override, set.Remark, fl.Host(), fl.Port(), fl.Remark(), fl.String(),
			configCountry(s, set, l.Remark()), set.Country, DetectCountry(l.Remark()), isInfoLink(l)})
	}
	jsonOK(w, map[string]any{"source": s, "status": a.status(s), "configs": out})
}

func cleanOverride(o Override) (Override, error) {
	o.Address = strings.Trim(strings.TrimSpace(o.Address), "[]")
	o.SNI, o.Host = strings.TrimSpace(o.SNI), strings.TrimSpace(o.Host)
	if o.Port < 0 || o.Port > 65535 {
		return o, errors.New("port must be 1-65535")
	}
	if strings.ContainsAny(o.Address, " /?#@") || strings.ContainsAny(o.SNI, " /?#@") || strings.ContainsAny(o.Host, " ?#@") {
		return o, errors.New("address, SNI and Host must be plain host names or IPs")
	}
	return o, nil
}

func (a *App) apiSourceSave(w http.ResponseWriter, r *http.Request) {
	var in Source
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Name, in.URL = strings.TrimSpace(in.Name), strings.TrimSpace(in.URL)
	if u, err := url.Parse(in.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		jsonErr(w, 400, "the subscription URL must start with http:// or https://")
		return
	}
	if in.Name == "" {
		jsonErr(w, 400, "name required")
		return
	}
	if in.Interval < 1 || in.Interval > 1440 {
		in.Interval = 10
	}
	if in.Proxy != "" {
		if _, err := sourceClient(&in); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
	}
	ov, err := cleanOverride(in.Override)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Override = ov
	if err := cleanSourceNaming(&in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	// "new configs" choice: selectMode from this panel, includeNew from a
	// panel page still cached from v0.3.0
	if in.SelectMode != selectAll && in.SelectMode != selectOnly {
		in.SelectMode = selectOnly
		if in.IncludeNew {
			in.SelectMode = selectAll
		}
	}
	in.IncludeNew = in.SelectMode == selectAll
	id := in.ID
	created := false
	err = a.store.Update(func(st *State) error {
		if id == "" {
			id, created = randHex(5), true
			in.ID, in.Created, in.Configs = id, nowUnix(), map[string]*ConfigSet{}
			st.Sources = append(st.Sources, &in)
			return nil
		}
		// an edit changes the source's settings only: the config choices
		// (in.Configs, never sent by the panel) are not touched
		s := st.Source(id)
		if s == nil {
			return errors.New("no such source")
		}
		urlChanged := s.URL != in.URL
		s.Name, s.Flag, s.URL, s.Enabled, s.UserAgent = in.Name, strings.TrimSpace(in.Flag), in.URL, in.Enabled, strings.TrimSpace(in.UserAgent)
		s.Interval, s.Proxy, s.Insecure = in.Interval, strings.TrimSpace(in.Proxy), in.Insecure
		s.SelectMode, s.IncludeNew = in.SelectMode, in.IncludeNew
		s.Prefix, s.PrefixText, s.Override = in.Prefix, in.PrefixText, in.Override
		s.NameMode, s.Naming, s.Country, s.CountryFallback, s.HideInfo = in.NameMode, in.Naming, in.Country, in.CountryFallback, in.HideInfo
		created = urlChanged
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if created {
		go func() { _ = a.Refresh(id) }()
	}
	jsonOK(w, map[string]any{"ok": true, "id": id})
}

func (a *App) apiSourceDelete(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	_ = readJSON(r, &in)
	err := a.store.Update(func(st *State) error {
		out := st.Sources[:0]
		for _, s := range st.Sources {
			if s.ID != in.ID {
				out = append(out, s)
			}
		}
		st.Sources = out
		for _, u := range st.Users {
			delete(u.Pick, in.ID)
			if u.InfoMode == "src:"+in.ID {
				u.InfoMode = "sum"
			}
		}
		return nil
	})
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	a.rtMu.Lock()
	delete(a.rt, in.ID)
	a.rtMu.Unlock()
	_ = removeFile(a.cachePath(in.ID))
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) apiSourceRefresh(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	_ = readJSON(r, &in)
	if in.ID == "" {
		for _, s := range a.store.Get().Sources {
			id := s.ID
			go func() { _ = a.Refresh(id) }()
		}
		jsonOK(w, map[string]any{"ok": true})
		return
	}
	err := a.Refresh(in.ID)
	if err != nil && err.Error() == "already refreshing" {
		// a refresh is running (e.g. right after saving): wait for its result
		for i := 0; i < 150 && a.rtSnap(in.ID).Busy; i++ {
			time.Sleep(500 * time.Millisecond)
		}
		err = nil
		if e := a.rtSnap(in.ID).LastErr; e != "" {
			err = errors.New(e)
		}
	}
	s := a.store.Get().Source(in.ID)
	if s == nil {
		jsonErr(w, 404, "no such source")
		return
	}
	res := map[string]any{"ok": err == nil, "status": a.status(s)}
	if err != nil {
		res["error"] = err.Error()
	}
	jsonOK(w, res)
}

// apiConfigsInclude turns configs on or off, all in one request:
//
//	{source, ids:[…], include}   these configs
//	{source, all:true, include}  every config of the source; "Select none"
//	                             also stops new configs being added (mode
//	                             "only"), "Select all" adds them again ("all")
//	{source, mode:"all"|"only"}  only the source's "new configs" choice
//
// IDs the source no longer has (the list was open while the source
// changed) are skipped and counted in "stale", never stored as new configs.
func (a *App) apiConfigsInclude(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Source  string   `json:"source"`
		IDs     []string `json:"ids"`
		All     bool     `json:"all"`
		Include bool     `json:"include"`
		Mode    string   `json:"mode"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if in.Mode != "" && in.Mode != selectAll && in.Mode != selectOnly {
		jsonErr(w, 400, "mode must be all or only")
		return
	}
	live := map[string]bool{}
	for _, c := range a.rtSnap(in.Source).Configs {
		live[c.ID] = true
	}
	stale := 0
	mode := ""
	err := a.store.Update(func(st *State) error {
		s := st.Source(in.Source)
		if s == nil {
			return errors.New("no such source")
		}
		if in.All {
			for id := range live {
				if s.Configs[id] == nil {
					s.Configs[id] = &ConfigSet{Seen: nowUnix()}
				}
			}
			for _, set := range s.Configs { // also the ones not in the last fetch
				set.Include = in.Include
			}
			s.SelectMode = selectOnly
			if in.Include {
				s.SelectMode = selectAll
			}
		} else {
			for _, id := range in.IDs {
				set := s.Configs[id]
				if set == nil {
					if !live[id] {
						stale++
						continue
					}
					set = &ConfigSet{Seen: nowUnix()}
					s.Configs[id] = set
				}
				set.Include = in.Include
			}
		}
		if in.Mode != "" {
			s.SelectMode = in.Mode
		}
		s.IncludeNew = s.SelectMode == selectAll
		mode = s.SelectMode
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true, "selectMode": mode, "stale": stale})
}

func (a *App) apiConfigOverride(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Source   string   `json:"source"`
		ID       string   `json:"id"`
		Override Override `json:"override"`
		Remark   string   `json:"remark"`
		Country  string   `json:"country"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	ov, err := cleanOverride(in.Override)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	cc := normCountry(in.Country)
	if cc == "" && strings.TrimSpace(in.Country) != "" {
		jsonErr(w, 400, "unknown country code")
		return
	}
	isLive := false
	for _, c := range a.rtSnap(in.Source).Configs {
		isLive = isLive || c.ID == in.ID
	}
	err = a.store.Update(func(st *State) error {
		s := st.Source(in.Source)
		if s == nil {
			return errors.New("no such source")
		}
		set := s.Configs[in.ID]
		if set == nil && isLive {
			set = &ConfigSet{Include: s.SelectMode == selectAll, Seen: nowUnix()}
			s.Configs[in.ID] = set
		}
		if set == nil {
			// the list was open while the source changed: never make an
			// unknown (and so, before v0.3.1, included) config here
			return errors.New("this config is no longer in the source; reload the list")
		}
		set.Override, set.Remark, set.Country = ov, strings.TrimSpace(in.Remark), cc
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) apiUserSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		User
		LimitGB    float64 `json:"limitGB"`
		ResetUsage bool    `json:"resetUsage"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if _, ok := findTheme(in.Theme); !ok {
		in.Theme = ""
	}
	if in.Name == "" {
		jsonErr(w, 400, "name required")
		return
	}
	if in.InfoMode != "none" && !strings.HasPrefix(in.InfoMode, "src:") {
		in.InfoMode = "sum"
	}
	if in.LimitGB < 0 || in.Expiry < 0 {
		jsonErr(w, 400, "limit and expiry cannot be negative")
		return
	}
	limit := int64(in.LimitGB * float64(gib))
	id := in.ID
	err := a.store.Update(func(st *State) error {
		// node inbounds: only nodes that exist (inbounds are checked against
		// what each node shares when SubMaster talks to it)
		pick := map[string][]string{}
		for nid, ibs := range in.NodePick {
			if st.Node(nid) == nil || len(ibs) == 0 {
				continue
			}
			seen := map[string]bool{}
			for _, ib := range ibs {
				if ib = strings.TrimSpace(ib); ib != "" && !seen[ib] {
					seen[ib] = true
					pick[nid] = append(pick[nid], ib)
				}
			}
		}
		u := st.User(id)
		if id == "" {
			id = randHex(5)
			u = &User{ID: id, Token: newToken(), Created: nowUnix()}
			st.Users = append(st.Users, u)
		} else if u == nil {
			return errors.New("no such user")
		}
		u.Name, u.Enabled, u.Note, u.All, u.Pick, u.InfoMode, u.Title = in.Name, in.Enabled, strings.TrimSpace(in.Note), in.All, in.Pick, in.InfoMode, strings.TrimSpace(in.Title)
		u.Theme = in.Theme
		u.Limit, u.Expiry, u.NodePick = limit, in.Expiry, pick
		if len(pick) > 0 && u.NodeEmail == "" {
			u.NodeEmail = newNodeEmail(u.Name)
		}
		if in.ResetUsage {
			up, down := u.nodeUsage()
			u.AdjUp -= up
			u.AdjDown -= down
		}
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	a.nodeUsersKick()
	jsonOK(w, map[string]any{"ok": true, "id": id})
}

func (a *App) apiUserDelete(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	_ = readJSON(r, &in)
	err := a.store.Update(func(st *State) error {
		out := st.Users[:0]
		for _, u := range st.Users {
			if u.ID != in.ID {
				out = append(out, u)
			}
		}
		st.Users = out
		return nil
	})
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	a.nodeUsersKick() // its clients leave the nodes
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) apiUserToken(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	_ = readJSON(r, &in)
	err := a.store.Update(func(st *State) error {
		u := st.User(in.ID)
		if u == nil {
			return errors.New("no such user")
		}
		u.Token = newToken()
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) apiUserPreview(w http.ResponseWriter, r *http.Request) {
	st := a.store.Get()
	u := st.User(r.URL.Query().Get("id"))
	if u == nil {
		jsonErr(w, 404, "no such user")
		return
	}
	cfgs, used := a.BuildUser(st, u, nil)
	links := []map[string]string{}
	for _, c := range cfgs {
		links = append(links, map[string]string{"source": c.SourceID, "id": c.ConfigID, "remark": c.Link.Remark(), "link": c.Link.String()})
	}
	jsonOK(w, map[string]any{"links": links, "info": a.userInfoFor(u, used), "url": a.subBase(st) + u.Token})
}

func (a *App) apiSettings(w http.ResponseWriter, r *http.Request) {
	var in Settings
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.SubHost = strings.Trim(strings.TrimSpace(in.SubHost), "[]")
	if strings.ContainsAny(in.SubHost, " /?#@:") && !isIP(in.SubHost) {
		jsonErr(w, 400, "subscription address must be a domain or IP")
		return
	}
	if in.UpdateHours < 1 || in.UpdateHours > 168 {
		in.UpdateHours = 1
	}
	err := a.store.Update(func(st *State) error {
		st.Settings.Title = strings.TrimSpace(in.Title)
		st.Settings.UpdateHours, st.Settings.SubHost = in.UpdateHours, in.SubHost
		st.Settings.Separator = in.Separator
		return nil
	})
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true})
}

func (a *App) apiBackup(w http.ResponseWriter, r *http.Request) {
	st := a.store.Get()
	b, _ := json.MarshalIndent(map[string]any{"submaster": version, "time": nowUnix(), "data": st}, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="submaster-backup-`+time.Now().Format("20060102-1504")+`.json"`)
	_, _ = w.Write(b)
}

func (a *App) apiRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "POST only")
		return
	}
	var in struct {
		Data *State `json:"data"`
	}
	if err := readJSON(r, &in); err != nil || in.Data == nil {
		jsonErr(w, 400, "not a SubMaster backup file")
		return
	}
	for _, s := range in.Data.Sources {
		if s.ID == "" || s.URL == "" {
			return2(w, "backup has a source without id or URL")
			return
		}
	}
	for _, u := range in.Data.Users {
		if u.ID == "" || len(u.Token) < 16 {
			return2(w, "backup has a user without id or token")
			return
		}
	}
	if err := a.store.Replace(in.Data); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	a.rtMu.Lock()
	a.rt = map[string]*srcRT{}
	a.rtMu.Unlock()
	a.loadCaches()
	for _, s := range a.store.Get().Sources {
		if s.Enabled {
			id := s.ID
			go func() { _ = a.Refresh(id) }()
		}
	}
	jsonOK(w, map[string]any{"ok": true, "sources": len(in.Data.Sources), "users": len(in.Data.Users)})
}

func return2(w http.ResponseWriter, msg string) { jsonErr(w, 400, msg) }

func (a *App) apiQR(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	if text == "" || len(text) > 2000 {
		jsonErr(w, 400, "text required")
		return
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 128 || size > 1024 {
		size = 320
	}
	png, err := qrcode.Encode(text, qrcode.Medium, size)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func removeFile(p string) error { return os.Remove(p) }

// ---------- naming ----------

// cleanSourceNaming checks a source's naming fields as they arrive.
func cleanSourceNaming(s *Source) error {
	if s.NameMode != nameModeOwn && s.NameMode != nameModeOriginal {
		s.NameMode = nameModeDefault
	}
	if s.Naming != nil {
		n := cleanNaming(*s.Naming)
		if n.Template == "" && n.Prefix == "" && n.Suffix == "" && n.Sep == "" {
			s.Naming = nil
		} else {
			s.Naming = &n
		}
	}
	in := strings.TrimSpace(s.Country)
	s.Country = normCountry(in)
	if s.Country == "" && in != "" {
		return errors.New("unknown country code")
	}
	return nil
}

func (a *App) apiCountries(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"countries": countryList})
}

func (a *App) apiNaming(w http.ResponseWriter, r *http.Request) {
	var in Naming
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	n := cleanNaming(in)
	if err := a.store.Update(func(st *State) error { st.Settings.Naming = n; return nil }); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]any{"ok": true, "naming": n})
}

type previewItem struct {
	Source  string `json:"source"`
	ID      string `json:"id"`
	Orig    string `json:"orig"`
	Name    string `json:"name"`
	Country string `json:"country"`
	Include bool   `json:"include"`
	Info    bool   `json:"info"`
}

// apiNamingPreview: the names the real configs would get with the naming
// being edited (global template, or one source's settings), before saving.
func (a *App) apiNamingPreview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Naming *Naming `json:"naming"`
		Source *Source `json:"source"`
		Limit  int     `json:"limit"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	st := a.store.Get()
	if in.Naming != nil {
		st.Settings.Naming = cleanNaming(*in.Naming)
	}
	only := ""
	if p := in.Source; p != nil {
		if err := cleanSourceNaming(p); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		if s := st.Source(p.ID); s != nil {
			only = s.ID
			s.NameMode, s.Naming, s.Country, s.CountryFallback, s.HideInfo = p.NameMode, p.Naming, p.Country, p.CountryFallback, p.HideInfo
			s.Prefix, s.PrefixText, s.Flag = p.Prefix, p.PrefixText, strings.TrimSpace(p.Flag)
			if p.Name != "" {
				s.Name = strings.TrimSpace(p.Name)
			}
		} else {
			jsonOK(w, map[string]any{"items": []previewItem{}, "total": 0})
			return
		}
	}
	if in.Limit <= 0 || in.Limit > 200 {
		in.Limit = 40
	}
	nums := a.numbers(st)
	inc, rest := []previewItem{}, []previewItem{}
	for _, s := range st.Sources {
		if only != "" && s.ID != only {
			continue
		}
		for _, c := range a.rtSnap(s.ID).Configs {
			set := s.Configs[c.ID]
			if set == nil {
				set = &ConfigSet{}
			}
			info := isInfoLink(c.Link)
			if info && s.HideInfo {
				continue
			}
			it := previewItem{s.ID, c.ID, c.Link.Remark(), finalLink(st, s, set, c, nums).Remark(), configCountry(s, set, c.Link.Remark()), set.Include && s.Enabled, info}
			if it.Include {
				inc = append(inc, it)
			} else {
				rest = append(rest, it)
			}
		}
	}
	items := inc
	if len(items) == 0 {
		items = rest
	}
	total := len(items)
	if len(items) > in.Limit {
		items = items[:in.Limit]
	}
	jsonOK(w, map[string]any{"items": items, "total": total})
}
