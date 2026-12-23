package main

// Config names (remarks): templates such as "{flag} {country} | {proto}",
// the cleaned upstream name, numbering, and the v0.1.0 behaviour when no
// template is set.
//
// Order of precedence for one config:
//
//  1. the config's own name (manual remark) — used as written;
//  2. info-only links (address 0.0.0.0 / port 0 or 1: the panel's
//     "remaining traffic / days" lines) keep their original remark;
//  3. the source's naming mode: "original" keeps the upstream remark,
//     "own" uses the source's template, otherwise the global template;
//  4. no template at all = exactly v0.1.0 (optional flag + source prefix).

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Naming: a name template and how it is written.
type Naming struct {
	Template string `json:"template,omitempty"`
	Sep      string `json:"sep,omitempty"`     // what {sep} becomes (default " | ")
	Prefix   string `json:"prefix,omitempty"`  // before every templated name
	Suffix   string `json:"suffix,omitempty"`  // after every templated name
	Counter  string `json:"counter,omitempty"` // {n}: "country" (default) | "name"
}

const (
	nameModeDefault  = ""
	nameModeOwn      = "own"
	nameModeOriginal = "original"
)

var placeholders = []string{"flag", "country", "country_fa", "cc", "source", "name", "orig", "proto", "net", "sec", "n", "n_fa", "sep"}

func isPlaceholder(k string) bool {
	for _, p := range placeholders {
		if p == k {
			return true
		}
	}
	return false
}

func (n Naming) sep() string {
	if n.Sep == "" {
		return " | "
	}
	return n.Sep
}

func (n Naming) full() string { return n.Prefix + n.Template + n.Suffix }

func (n Naming) usesN() bool {
	f := n.full()
	return strings.Contains(f, "{n}") || strings.Contains(f, "{n_fa}")
}

// key: configs whose names come from the same template share counters.
func (n Naming) key() string { return n.full() + "\x00" + n.sep() + "\x00" + n.Counter }

func cleanNaming(n Naming) Naming {
	n.Template = strings.TrimSpace(n.Template)
	if utf8.RuneCountInString(n.Template) > 300 {
		n.Template = string([]rune(n.Template)[:300])
	}
	if utf8.RuneCountInString(n.Sep) > 12 {
		n.Sep = string([]rune(n.Sep)[:12])
	}
	if n.Counter != "name" {
		n.Counter = "country"
	}
	if n.Template == "" {
		n.Counter = ""
	}
	return n
}

// effectiveNaming: the template a source's configs use (ok = false: no
// template, v0.1.0 behaviour; mode original is handled by the caller).
func effectiveNaming(st *State, s *Source) (Naming, bool) {
	g := st.Settings.Naming
	if s.NameMode == nameModeOwn {
		o := Naming{}
		if s.Naming != nil {
			o = *s.Naming
		}
		if o.Sep == "" {
			o.Sep = g.Sep
		}
		if o.Counter == "" {
			o.Counter = g.Counter
		}
		g = o
	}
	if g.Counter != "name" {
		g.Counter = "country"
	}
	return g, strings.TrimSpace(g.Template) != ""
}

// isInfoLink: a fake config that only carries text (remaining traffic,
// expiry, a message): 0.0.0.0 / :: / empty address, or port 0 or 1.
func isInfoLink(l *Link) bool {
	if !l.CanEdit() {
		return false
	}
	h := strings.Trim(l.Host(), "[]")
	p := strings.TrimSpace(l.Port())
	return h == "" || h == "0.0.0.0" || h == "::" || p == "0" || p == "1"
}

// configCountry: config choice → source country (unless it is only a
// fallback) → found in the remark → source fallback.
func configCountry(s *Source, set *ConfigSet, remark string) string {
	if c := normCountry(set.Country); c != "" {
		return c
	}
	sc := normCountry(s.Country)
	if sc != "" && !s.CountryFallback {
		return sc
	}
	if c := DetectCountry(remark); c != "" {
		return c
	}
	return sc
}

var protoNames = map[string]string{"vless": "VLESS", "vmess": "VMess", "trojan": "Trojan", "ss": "SS", "shadowsocks": "SS",
	"hysteria2": "Hy2", "hysteria": "Hy", "tuic": "TUIC", "wireguard": "WG", "socks": "SOCKS", "http": "HTTP", "ssr": "SSR"}
var netNames = map[string]string{"tcp": "TCP", "raw": "TCP", "ws": "WS", "grpc": "gRPC", "xhttp": "XHTTP", "splithttp": "XHTTP",
	"httpupgrade": "HTTPUpgrade", "h2": "H2", "http": "H2", "kcp": "mKCP", "mkcp": "mKCP", "quic": "QUIC"}
var secNames = map[string]string{"tls": "TLS", "reality": "Reality", "xtls": "XTLS"}

func displayOr(m map[string]string, k string) string {
	if v, ok := m[k]; ok {
		return v
	}
	return strings.ToUpper(k)
}

// nameVars: every placeholder's value for one config (n filled in later).
func nameVars(s *Source, set *ConfigSet, c *Config, n Naming) map[string]string {
	l := c.Link
	orig := l.Remark()
	cc := configCountry(s, set, orig)
	v := map[string]string{"cc": cc, "source": strings.TrimSpace(s.Name), "orig": orig, "name": cleanName(orig), "sep": n.sep()}
	if ct := CountryOf(cc); ct != nil {
		v["flag"], v["country"], v["country_fa"] = ct.Flag, ct.EN, ct.FA
	}
	p := l.Protocol()
	v["proto"] = displayOr(protoNames, p)
	if l.CanEdit() && (p == "vless" || p == "vmess" || p == "trojan") {
		v["net"] = displayOr(netNames, l.Network())
		if sec := l.Security(); sec != "none" && sec != "" {
			v["sec"] = displayOr(secNames, sec)
		}
	}
	return v
}

func setN(v map[string]string, n int) {
	if n > 0 {
		v["n"] = strconv.Itoa(n)
		v["n_fa"] = faDigits(v["n"])
	} else {
		v["n"], v["n_fa"] = "", ""
	}
}

func faDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '۰' + (r - '0')
		}
		return r
	}, s)
}

// ---------- rendering ----------

type ntok struct {
	text string
	sep  bool
	open rune // '(' or '[' for an opening bracket, ')' / ']' for a closing one
}

func isSepRune(r rune) bool {
	switch r {
	case ' ', '\t', '\u00a0', '|', '•', '─', '-', '·', '/', ',', '_', ':', '~', '—', '–', '│', '⋅', '▪', '●', '❘', '،', '+':
		return true
	}
	return false
}

// splitLiteral: literal template text as separator and content tokens.
func splitLiteral(s string, out []ntok) []ntok {
	cur, curSep := []rune{}, false
	flush := func() {
		if len(cur) > 0 {
			out = append(out, ntok{text: string(cur), sep: curSep})
			cur = cur[:0]
		}
	}
	for _, r := range s {
		if r == '(' || r == ')' || r == '[' || r == ']' {
			flush()
			out = append(out, ntok{text: string(r), open: r})
			continue
		}
		sp := isSepRune(r)
		if len(cur) > 0 && sp != curSep {
			flush()
		}
		curSep = sp
		cur = append(cur, r)
	}
	flush()
	return out
}

// RenderName fills a template. Empty placeholders vanish together with the
// separators around them: adjacent separators collapse into the longest
// one, separators at the start and end go, and "()" / "[]" left empty are
// removed.
func RenderName(n Naming, v map[string]string) string {
	tpl := n.full()
	toks := []ntok{}
	lit := strings.Builder{}
	for i := 0; i < len(tpl); {
		if tpl[i] == '{' {
			if j := strings.IndexByte(tpl[i:], '}'); j > 0 && isPlaceholder(tpl[i+1:i+j]) {
				toks = splitLiteral(lit.String(), toks)
				lit.Reset()
				k := tpl[i+1 : i+j]
				if k == "sep" {
					toks = append(toks, ntok{text: n.sep(), sep: true})
				} else if val := strings.TrimSpace(v[k]); val != "" {
					toks = append(toks, ntok{text: val})
				}
				i += j + 1
				continue
			}
		}
		lit.WriteByte(tpl[i])
		i++
	}
	toks = splitLiteral(lit.String(), toks)

	// empty brackets
	for changed := true; changed; {
		changed = false
		for i, t := range toks {
			if t.open != '(' && t.open != '[' {
				continue
			}
			j := i + 1
			for j < len(toks) && toks[j].sep {
				j++
			}
			if j < len(toks) && ((t.open == '(' && toks[j].open == ')') || (t.open == '[' && toks[j].open == ']')) {
				toks = append(toks[:i], toks[j+1:]...)
				changed = true
				break
			}
		}
	}
	// collapse separators
	out := []ntok{}
	for _, t := range toks {
		if t.sep && len(out) > 0 && out[len(out)-1].sep {
			if utf8.RuneCountInString(t.text) > utf8.RuneCountInString(out[len(out)-1].text) {
				out[len(out)-1] = t
			}
			continue
		}
		out = append(out, t)
	}
	for len(out) > 0 && out[0].sep {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1].sep {
		out = out[:len(out)-1]
	}
	b := strings.Builder{}
	for _, t := range out {
		b.WriteString(t.text)
	}
	return strings.TrimSpace(b.String())
}

// ---------- {name}: the upstream remark without flags and traffic ----------

var (
	nameSplit   = regexp.MustCompile(`\s*[|•─│·/,،~]\s*|\s+[-–—_]\s+|\s{2,}`)
	sizeRe      = regexp.MustCompile(`(?i)(^|[\s_\-–])[0-9۰-۹]+(?:[.,٫][0-9۰-۹]+)?\s*(?:gib|mib|tib|gb|mb|tb|kb|g|m|گیگابایت|گیگ|مگابایت|مگ|ترابایت)(?:[^\p{L}]|$)`)
	daysRe      = regexp.MustCompile(`(?i)(^|[\s_\-–])[0-9۰-۹]+\s*(?:d|days?|روز)(?:[^\p{L}]|$)`)
	infoWords   = []string{"remaining", "expire", "expiry", "expires", "left", "traffic", "usage", "unlimited", "حجم", "مانده", "باقی", "انقضا", "روز", "نامحدود", "📊", "⏳", "⌛", "⏰", "📅", "🕒", "🔋"}
	trimPieceRe = regexp.MustCompile(`^[\s\-–—_:]+|[\s\-–—_:]+$`)
)

func cleanName(remark string) string {
	rs := []rune(remark)
	b := strings.Builder{}
	for _, r := range rs {
		if !isRegional(r) {
			b.WriteRune(r)
		}
	}
	keep := []string{}
	for _, p := range nameSplit.Split(b.String(), -1) {
		for i := 0; i < 3; i++ { // overlapping matches ("10GB-20D")
			p = sizeRe.ReplaceAllString(p, "$1")
			p = daysRe.ReplaceAllString(p, "$1")
		}
		lp := strings.ToLower(normText(p))
		drop := false
		for _, w := range infoWords {
			if strings.Contains(lp, w) {
				drop = true
				break
			}
		}
		p = trimPieceRe.ReplaceAllString(strings.TrimSpace(p), "")
		if !drop && p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(strings.Fields(strings.Join(keep, " ")), " ")
}

// ---------- the final name ----------

// Numbers: {n} of each config, by "sourceID/configID" (missing = none).
type Numbers map[string]int

func numKey(srcID, cfgID string) string { return srcID + "/" + cfgID }

// templated: whether a config's name comes from a template (and which).
func templated(st *State, s *Source, set *ConfigSet, c *Config) (Naming, bool) {
	if set.Remark != "" || isInfoLink(c.Link) || s.NameMode == nameModeOriginal {
		return Naming{}, false
	}
	return effectiveNaming(st, s)
}

// computeNumbers numbers every templated config whose template has {n}:
// included configs of enabled sources first (so users' links get 1, 2, 3…),
// then the rest. "country": every config is numbered per country (shared by
// all sources with the same template). "name": only names that would
// otherwise repeat get numbers.
func computeNumbers(st *State, configs func(srcID string) []*Config) Numbers {
	type item struct {
		key string
		s   *Source
		set *ConfigSet
		c   *Config
		n   Naming
	}
	first, rest := []item{}, []item{}
	for _, s := range st.Sources {
		for _, c := range configs(s.ID) {
			set := s.Configs[c.ID]
			if set == nil {
				set = &ConfigSet{}
			}
			if s.HideInfo && isInfoLink(c.Link) {
				continue
			}
			n, ok := templated(st, s, set, c)
			if !ok || !n.usesN() {
				continue
			}
			it := item{numKey(s.ID, c.ID), s, set, c, n}
			if s.Enabled && set.Include {
				first = append(first, it)
			} else {
				rest = append(rest, it)
			}
		}
	}
	nums := Numbers{}
	count := map[string]int{}
	groups := map[string][]string{}
	order := []string{}
	for _, it := range append(first, rest...) {
		v := nameVars(it.s, it.set, it.c, it.n)
		if it.n.Counter == "name" {
			setN(v, 0)
			g := it.n.key() + "\x00" + RenderName(it.n, v)
			if _, ok := groups[g]; !ok {
				order = append(order, g)
			}
			groups[g] = append(groups[g], it.key)
			continue
		}
		g := it.n.key() + "\x00" + v["cc"]
		count[g]++
		nums[it.key] = count[g]
	}
	for _, g := range order {
		if ids := groups[g]; len(ids) > 1 {
			for i, id := range ids {
				nums[id] = i + 1
			}
		}
	}
	return nums
}

// ConfigName: the name a config gets. legacy = no template applies (v0.1.0
// rules, prefix included).
func ConfigName(st *State, s *Source, set *ConfigSet, c *Config, nums Numbers) (name string, legacy bool) {
	orig := c.Link.Remark()
	n, ok := effectiveNaming(st, s)
	if ok || s.NameMode == nameModeOriginal {
		switch {
		case set.Remark != "":
			return set.Remark, false
		case isInfoLink(c.Link) || s.NameMode == nameModeOriginal:
			return orig, false
		}
	}
	if !ok {
		remark := orig
		if set.Remark != "" {
			remark = set.Remark
		}
		if s.Prefix {
			p := strings.TrimSpace(s.PrefixText)
			if p == "" {
				p = strings.TrimSpace(flagEmoji(s.Flag) + " " + s.Name)
			}
			if remark == "" {
				remark = p
			} else {
				remark = p + st.Settings.Separator + remark
			}
		}
		return remark, true
	}
	v := nameVars(s, set, c, n)
	setN(v, nums[numKey(s.ID, c.ID)])
	if r := RenderName(n, v); r != "" {
		return r, false
	}
	return orig, false
}
