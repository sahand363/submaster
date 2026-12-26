package main

// Data on disk, all JSON in the data directory (/etc/submaster), written
// atomically (temp file + fsync + rename):
//
//	panel.json        login, ports, secret paths, SSL (changed from the SSH menu)
//	data.json         sources, config choices, users, settings (the web panel)
//	cache/<id>.json   last good copy of each source's subscription
//	usage.json        daily traffic per user for the dashboard (v0.3.0)
//
// data.json also lists the nodes (v0.4.0): id, name and the pairing key.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type PanelConfig struct {
	User       string `json:"user"`
	PassHash   string `json:"passHash"`
	InitPass   string `json:"initPass,omitempty"` // installer password until the admin sets their own
	Port       int    `json:"port"`
	BasePath   string `json:"basePath"`
	SubPort    int    `json:"subPort"`
	SubPath    string `json:"subPath"`
	PublicHost string `json:"publicHost,omitempty"`
	Domain     string `json:"domain,omitempty"`
	CertFile   string `json:"certFile,omitempty"`
	KeyFile    string `json:"keyFile,omitempty"`
	Managed    bool   `json:"managed,omitempty"`
	AcmeEmail  string `json:"acmeEmail,omitempty"`
	AcmeMethod string `json:"acmeMethod,omitempty"`
}

func LoadPanelConfig(dir string) PanelConfig {
	var c PanelConfig
	b, err := os.ReadFile(filepath.Join(dir, "panel.json"))
	if err == nil {
		_ = json.Unmarshal(b, &c)
	}
	c.BasePath = normBase(orDefault(c.BasePath, "/"))
	if c.SubPath != "" {
		c.SubPath = normBase(c.SubPath)
	}
	return c
}

func SavePanelConfig(dir string, c PanelConfig) error {
	b, _ := json.MarshalIndent(c, "", "  ")
	return writeAtomic(filepath.Join(dir, "panel.json"), b, 0o600)
}

// normBase: "/x/y/" form.
func normBase(p string) string {
	p = "/" + strings.Trim(strings.TrimSpace(p), "/") + "/"
	if p == "//" {
		return "/"
	}
	return p
}

// ConfigSet: the admin's choices for one upstream config.
type ConfigSet struct {
	Include  bool     `json:"include"`
	Override Override `json:"override,omitempty"`
	Remark   string   `json:"remark,omitempty"`  // replaces the upstream remark
	Alt      string   `json:"alt,omitempty"`     // AltKey hash, to follow a moved port/path
	Seen     int64    `json:"seen,omitempty"`    // last time it was in the source
	Country  string   `json:"country,omitempty"` // country code set by hand (wins over detection)
	// how the next fetch finds this config again when its link changed
	// (v0.3.1, see identity.go); Key "" = the config's ID is its strict key
	Key  string `json:"key,omitempty"`
	FP   string `json:"fp,omitempty"`
	Ep   string `json:"ep,omitempty"`
	Slot string `json:"slot,omitempty"`
	Rm   string `json:"rm,omitempty"`
	Pos  int    `json:"pos,omitempty"` // place in the last fetch (1-based)
}

type Source struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Flag       string `json:"flag,omitempty"` // emoji or 2-letter country code
	URL        string `json:"url"`
	Enabled    bool   `json:"enabled"`
	UserAgent  string `json:"userAgent,omitempty"`
	Interval   int    `json:"interval"` // minutes
	Proxy      string `json:"proxy,omitempty"`
	Insecure   bool   `json:"insecure,omitempty"` // accept any TLS certificate from the source
	IncludeNew bool   `json:"includeNew"`         // kept in step with SelectMode for older panels and backups
	// SelectMode (v0.3.1): "all" = every config except the ones turned off,
	// new ones are added; "only" = only the configs picked, new ones are not
	SelectMode string   `json:"selectMode,omitempty"`
	Prefix     bool     `json:"prefix"`               // put "flag name" before every remark
	PrefixText string   `json:"prefixText,omitempty"` // own prefix instead of "flag name"
	Override   Override `json:"override,omitempty"`
	// naming (v0.2.0)
	NameMode        string                `json:"nameMode,omitempty"`        // "" = global template, "own", "original"
	Naming          *Naming               `json:"naming,omitempty"`          // own template (nameMode "own")
	Country         string                `json:"country,omitempty"`         // country code of this source's configs
	CountryFallback bool                  `json:"countryFallback,omitempty"` // use Country only when a remark names none
	HideInfo        bool                  `json:"hideInfo,omitempty"`        // leave info-only links out of users' subscriptions
	Configs         map[string]*ConfigSet `json:"configs"`
	Created         int64                 `json:"created"`
}

// UserPick: what a user gets from one source ("*" = every included config).
type User struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Token    string              `json:"token"`
	Enabled  bool                `json:"enabled"`
	Note     string              `json:"note,omitempty"`
	All      bool                `json:"all"`            // every included config of every source
	Pick     map[string][]string `json:"pick,omitempty"` // source id -> config ids or ["*"]
	InfoMode string              `json:"infoMode"`       // "sum" | "none" | "src:<source id>"
	Title    string              `json:"title,omitempty"`
	Theme    string              `json:"theme,omitempty"` // dashboard theme ("" = default, v0.3.0)
	Created  int64               `json:"created"`
	LastSeen int64               `json:"lastSeen,omitempty"`
	// nodes (v0.5.0, nodeusers.go)
	Limit       int64               `json:"limit,omitempty"`     // bytes on all nodes together, 0 = unlimited
	Expiry      int64               `json:"expiry,omitempty"`    // unix, 0 = never
	NodePick    map[string][]string `json:"nodePick,omitempty"`  // node id -> inbound ids
	NodeEmail   string              `json:"nodeEmail,omitempty"` // client name on every node
	NodeLinks   map[string][]string `json:"nodeLinks,omitempty"` // node id -> share links (kept for offline nodes)
	NodeLinksAt map[string]int64    `json:"nodeLinksAt,omitempty"`
	NodeUp      map[string]int64    `json:"nodeUp,omitempty"` // node id -> last counter seen there
	NodeDown    map[string]int64    `json:"nodeDown,omitempty"`
	AdjUp       int64               `json:"adjUp,omitempty"` // carried over (counter resets) and reset by the admin
	AdjDown     int64               `json:"adjDown,omitempty"`
	TgID        int64               `json:"tgID,omitempty"` // Telegram customer who owns it (v0.7.0, shop.go)
}

type Settings struct {
	Title       string       `json:"title"`       // profile-title (default; users may have their own)
	UpdateHours int          `json:"updateHours"` // profile-update-interval
	SubHost     string       `json:"subHost,omitempty"`
	Separator   string       `json:"separator,omitempty"` // between prefix and remark (no template)
	Naming      Naming       `json:"naming"`              // empty template = v0.1.0 names
	Dash        DashSettings `json:"dash"`                // user dashboard (v0.3.0)
}

type State struct {
	Sources  []*Source  `json:"sources"`
	Users    []*User    `json:"users"`
	Settings Settings   `json:"settings"`
	Nodes    []*Node    `json:"nodes,omitempty"` // v0.4.0 (nodes.go)
	Telegram TgSettings `json:"telegram"`        // v0.6.0 (telegram.go)
	Shop     Shop       `json:"shop"`            // v0.7.0 (shop.go)
}

func (s *State) Node(id string) *Node {
	for _, x := range s.Nodes {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (s *State) Source(id string) *Source {
	for _, x := range s.Sources {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (s *State) User(id string) *User {
	for _, x := range s.Users {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (s *State) normalize() {
	if s.Sources == nil {
		s.Sources = []*Source{}
	}
	if s.Users == nil {
		s.Users = []*User{}
	}
	if s.Settings.Title == "" {
		s.Settings.Title = "SubMaster"
	}
	if s.Settings.UpdateHours <= 0 {
		s.Settings.UpdateHours = 1
	}
	if s.Settings.Separator == "" {
		s.Settings.Separator = " | "
	}
	for _, x := range s.Sources {
		if x.Configs == nil {
			x.Configs = map[string]*ConfigSet{}
		}
		if x.Interval <= 0 {
			x.Interval = 10
		}
		if x.SelectMode != selectAll && x.SelectMode != selectOnly { // data from v0.3.0 and older
			x.SelectMode = selectOnly
			if x.IncludeNew {
				x.SelectMode = selectAll
			}
		}
		x.IncludeNew = x.SelectMode == selectAll
		if x.NameMode != nameModeOwn && x.NameMode != nameModeOriginal {
			x.NameMode = nameModeDefault
		}
	}
	s.Shop.normalize()
	for _, u := range s.Users {
		if u.InfoMode == "" {
			u.InfoMode = "sum"
		}
	}
}

// Store keeps data.json in memory and writes every change atomically.
type Store struct {
	mu   sync.Mutex
	path string
	st   *State
}

func OpenStore(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "data.json"), st: &State{}}
	b, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, s.st); err != nil {
			return nil, err
		}
	}
	s.st.normalize()
	return s, nil
}

// Get returns a deep copy.
func (s *Store) Get() *State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneState(s.st)
}

func cloneState(st *State) *State {
	b, _ := json.Marshal(st)
	c := &State{}
	_ = json.Unmarshal(b, c)
	c.normalize()
	return c
}

// Update changes the state and saves it; nothing changes when f fails.
func (s *Store) Update(f func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := cloneState(s.st)
	if err := f(c); err != nil {
		return err
	}
	c.normalize()
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(s.path, b, 0o600); err != nil {
		return err
	}
	s.st = c
	return nil
}

// Replace swaps in a whole state (restore from backup).
func (s *Store) Replace(st *State) error {
	return s.Update(func(c *State) error { *c = *st; return nil })
}

func nowUnix() int64 { return time.Now().Unix() }
