package main

// Share links: parse, identify and rewrite without losing anything.
//
// URL-style links (vless, trojan, hysteria2/hy2, tuic, wireguard, socks,
// http, ss SIP002, vmess in URL form, …) are edited as text: only the host,
// the port, the fragment (remark) and the sni/host query values are
// replaced, so every other parameter keeps its exact original spelling and
// order. vmess://<base64 JSON> is decoded, edited and encoded again; the
// legacy ss://<base64(method:pass@host:port)> form is rebuilt in the same
// form. Links SubMaster does not understand are passed through unchanged.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

const (
	formURL      = "url"
	formVmess    = "vmess-json"
	formSSLegacy = "ss-legacy"
	formOpaque   = "opaque"
)

// Link is one parsed share link.
type Link struct {
	Raw    string
	Scheme string // lower case, as written (hy2 stays hy2)
	Form   string

	// URL form: scheme://[userinfo@]host[:port][rest][?query][#frag]
	userinfo string // raw, without '@'
	hasUser  bool
	host     string // without brackets
	port     string // may be "443,20000-30000" (hysteria2 port hopping)
	rest     string // path between host:port and '?' (e.g. "/")
	query    []qpair
	hasQuery bool
	frag     string // raw (still percent-encoded)
	hasFrag  bool

	// vmess JSON form
	vm map[string]any

	// legacy ss form
	ssEnc *base64.Encoding
}

type qpair struct {
	k, v string // raw (encoded) key and value
	noEq bool   // "flag" without '='
}

var b64Encodings = []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding}

// decodeB64 tries every base64 alphabet, padded or not, ignoring spaces.
func decodeB64(s string) ([]byte, *base64.Encoding, bool) {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, s)
	if s == "" {
		return nil, nil, false
	}
	for _, e := range b64Encodings {
		if b, err := e.DecodeString(s); err == nil {
			return b, e, true
		}
	}
	// padded input in an unpadded alphabet and the other way round
	t := strings.TrimRight(s, "=")
	for _, e := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if b, err := e.DecodeString(t); err == nil {
			return b, e, true
		}
	}
	return nil, nil, false
}

// ParseLink parses one share link. It never fails for a string with a
// scheme: links it cannot take apart become Form "opaque".
func ParseLink(raw string) (*Link, error) {
	raw = strings.TrimSpace(raw)
	i := strings.Index(raw, "://")
	if i <= 0 {
		return nil, errors.New("not a share link")
	}
	l := &Link{Raw: raw, Scheme: strings.ToLower(raw[:i])}
	body := raw[i+3:]
	switch l.Scheme {
	case "vmess":
		if l.parseVmessJSON(body) {
			return l, nil
		}
	case "ss":
		if !strings.Contains(strings.SplitN(body, "#", 2)[0], "@") && l.parseSSLegacy(body) {
			return l, nil
		}
	case "ssr":
		l.Form = formOpaque
		return l, nil
	}
	if l.parseURL(body) {
		return l, nil
	}
	l.Form = formOpaque
	return l, nil
}

func (l *Link) parseVmessJSON(body string) bool {
	b64 := strings.SplitN(body, "#", 2)[0]
	b, _, ok := decodeB64(b64)
	if !ok {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	m := map[string]any{}
	if err := d.Decode(&m); err != nil {
		return false
	}
	l.Form, l.vm = formVmess, m
	return true
}

func (l *Link) parseSSLegacy(body string) bool {
	frag := ""
	if i := strings.Index(body, "#"); i >= 0 {
		frag, body = body[i+1:], body[:i]
		l.hasFrag = true
	}
	q := ""
	if i := strings.Index(body, "?"); i >= 0 {
		q, body = body[i+1:], body[:i]
		l.hasQuery = true
	}
	b, enc, ok := decodeB64(strings.TrimSuffix(body, "/"))
	if !ok {
		return false
	}
	dec := string(b)
	at := strings.LastIndex(dec, "@")
	if at < 0 {
		return false
	}
	host, port, ok := splitHostPort(dec[at+1:])
	if !ok {
		return false
	}
	l.Form, l.ssEnc = formSSLegacy, enc
	l.userinfo, l.hasUser = dec[:at], true
	l.host, l.port, l.frag = host, port, frag
	l.query = parseQuery(q)
	return true
}

func (l *Link) parseURL(body string) bool {
	if i := strings.Index(body, "#"); i >= 0 {
		l.frag, l.hasFrag = body[i+1:], true
		body = body[:i]
	}
	// userinfo may contain '/', '+' and '=' (base64), so find '@' before
	// the query first
	head := body
	if i := strings.Index(body, "?"); i >= 0 {
		head = body[:i]
	}
	if at := strings.LastIndex(head, "@"); at >= 0 {
		l.userinfo, l.hasUser = body[:at], true
		body = body[at+1:]
	}
	end := strings.IndexAny(body, "/?")
	auth := body
	if end >= 0 {
		auth, body = body[:end], body[end:]
	} else {
		body = ""
	}
	if q := strings.Index(body, "?"); q >= 0 {
		l.rest = body[:q]
		l.query, l.hasQuery = parseQuery(body[q+1:]), true
	} else {
		l.rest = body
	}
	host, port, ok := splitHostPort(auth)
	if !ok || host == "" {
		return false
	}
	l.host, l.port, l.Form = host, port, formURL
	return true
}

// splitHostPort splits "host:port", "[v6]:port", "host" (no port).
func splitHostPort(s string) (string, string, bool) {
	if strings.HasPrefix(s, "[") {
		e := strings.Index(s, "]")
		if e < 0 {
			return "", "", false
		}
		h, r := s[1:e], s[e+1:]
		if r == "" {
			return h, "", true
		}
		if !strings.HasPrefix(r, ":") {
			return "", "", false
		}
		return h, r[1:], true
	}
	if strings.Count(s, ":") > 1 { // bare IPv6 without brackets
		if ip := net.ParseIP(s); ip != nil {
			return s, "", true
		}
		i := strings.LastIndex(s, ":")
		return s[:i], s[i+1:], net.ParseIP(s[:i]) != nil
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		return s[:i], s[i+1:], true
	}
	return s, "", true
}

func parseQuery(q string) []qpair {
	out := []qpair{}
	if q == "" {
		return out
	}
	for _, p := range strings.Split(q, "&") {
		if p == "" {
			continue
		}
		k, v, eq := strings.Cut(p, "=")
		out = append(out, qpair{k: k, v: v, noEq: !eq})
	}
	return out
}

func unq(s string) string {
	if v, err := url.QueryUnescape(s); err == nil {
		return v
	}
	return s
}

// escFrag encodes a remark for the fragment: UTF-8 percent-encoded, space
// as %20 (never '+', which Java clients would turn into a space).
func escFrag(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }

// ---------- reading ----------

func (l *Link) param(k string) string {
	for _, p := range l.query {
		if strings.EqualFold(unq(p.k), k) {
			return unq(p.v)
		}
	}
	return ""
}

func (l *Link) setParam(k, v string) {
	for i, p := range l.query {
		if strings.EqualFold(unq(p.k), k) {
			l.query[i].v, l.query[i].noEq = url.QueryEscape(v), false
			return
		}
	}
	l.query = append(l.query, qpair{k: k, v: url.QueryEscape(v)})
	l.hasQuery = true
}

func (l *Link) vs(k string) string {
	switch v := l.vm[k].(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case nil:
		return ""
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// Protocol: the normalised protocol name.
func (l *Link) Protocol() string {
	switch l.Scheme {
	case "hy2":
		return "hysteria2"
	case "socks5", "socks4", "socks4a":
		return "socks"
	case "wg":
		return "wireguard"
	case "https":
		return "http"
	}
	return l.Scheme
}

func (l *Link) Remark() string {
	switch l.Form {
	case formVmess:
		return l.vs("ps")
	case formOpaque:
		if i := strings.LastIndex(l.Raw, "#"); i >= 0 {
			if v, err := url.PathUnescape(l.Raw[i+1:]); err == nil {
				return v
			}
			return l.Raw[i+1:]
		}
		return ""
	}
	if v, err := url.PathUnescape(l.frag); err == nil {
		return v
	}
	return l.frag
}

func (l *Link) Host() string {
	if l.Form == formVmess {
		return l.vs("add")
	}
	return l.host
}

func (l *Link) Port() string {
	if l.Form == formVmess {
		return l.vs("port")
	}
	return l.port
}

func (l *Link) CanEdit() bool { return l.Form != formOpaque }

// Cred: what identifies the account (uuid, password, method:password, key).
func (l *Link) Cred() string {
	switch l.Form {
	case formVmess:
		return l.vs("id")
	case formOpaque:
		return l.Raw
	}
	u := l.userinfo
	if dec, err := url.PathUnescape(u); err == nil {
		u = dec
	}
	if l.Scheme == "ss" || l.Scheme == "socks" || l.Scheme == "socks5" {
		if !strings.Contains(u, ":") {
			if b, _, ok := decodeB64(u); ok && strings.Contains(string(b), ":") {
				u = string(b)
			}
		}
	}
	return u
}

// Network: transport (tcp, ws, grpc, xhttp, …).
func (l *Link) Network() string {
	if l.Form == formVmess {
		return strings.ToLower(orDefault(l.vs("net"), "tcp"))
	}
	return strings.ToLower(orDefault(l.param("type"), "tcp"))
}

func (l *Link) Path() string {
	if l.Form == formVmess {
		return l.vs("path")
	}
	if p := l.param("path"); p != "" {
		return p
	}
	return l.param("serviceName")
}

func (l *Link) SNI() string {
	if l.Form == formVmess {
		return l.vs("sni")
	}
	if s := l.param("sni"); s != "" {
		return s
	}
	return l.param("peer")
}

func (l *Link) HostHeader() string {
	if l.Form == formVmess {
		return l.vs("host")
	}
	return l.param("host")
}

// Security: tls / reality / none, with each protocol's default.
func (l *Link) Security() string {
	switch l.Form {
	case formVmess:
		return strings.ToLower(orDefault(l.vs("tls"), "none"))
	case formOpaque:
		return ""
	}
	s := strings.ToLower(l.param("security"))
	switch l.Protocol() {
	case "hysteria2", "hysteria", "tuic":
		return "tls"
	case "trojan":
		if s == "" {
			return "tls"
		}
	}
	return orDefault(s, "none")
}

func (l *Link) usesHostHeader() bool {
	switch l.Network() {
	case "ws", "httpupgrade", "xhttp", "splithttp", "http", "h2":
		return true
	case "tcp", "raw":
		if l.Form == formVmess {
			return strings.EqualFold(l.vs("type"), "http")
		}
		return strings.EqualFold(l.param("headerType"), "http")
	}
	return false
}

// ---------- identity ----------

// IDKey: protocol + credential + server + port + transport path. The
// remark is left out on purpose: panels put the remaining traffic and days
// into it, so it changes on every refresh.
func (l *Link) IDKey() string {
	if l.Form == formOpaque {
		return "opaque|" + strings.SplitN(l.Raw, "#", 2)[0]
	}
	return strings.Join([]string{l.Protocol(), l.Cred(), strings.ToLower(l.Host()), l.Port(), l.Network(), l.Path()}, "|")
}

// AltKey: a looser key (protocol + credential + server) used to carry a
// config's settings over when only its port or path changed upstream.
func (l *Link) AltKey() string {
	if l.Form == formOpaque {
		return ""
	}
	return strings.Join([]string{l.Protocol(), l.Cred(), strings.ToLower(l.Host())}, "|")
}

func hashID(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:6])
}

// ---------- editing ----------

func (l *Link) Clone() *Link {
	c := *l
	c.query = append([]qpair(nil), l.query...)
	if l.vm != nil {
		c.vm = make(map[string]any, len(l.vm))
		for k, v := range l.vm {
			c.vm[k] = v
		}
	}
	return &c
}

func (l *Link) SetRemark(r string) {
	switch l.Form {
	case formVmess:
		l.vm["ps"] = r
	case formOpaque:
		base := strings.SplitN(l.Raw, "#", 2)[0]
		l.Raw = base + "#" + escFrag(r)
	default:
		l.frag, l.hasFrag = escFrag(r), true
	}
}

func isIP(h string) bool { return net.ParseIP(strings.Trim(h, "[]")) != nil }

// Override: replacement address, port, SNI and Host header ("" / 0 = keep).
type Override struct {
	Address string `json:"address,omitempty"`
	Port    int    `json:"port,omitempty"`
	SNI     string `json:"sni,omitempty"`
	Host    string `json:"host,omitempty"`
}

func (o Override) Empty() bool { return o.Address == "" && o.Port == 0 && o.SNI == "" && o.Host == "" }

// Merge: fields set in top win over base.
func (base Override) Merge(top Override) Override {
	if top.Address != "" {
		base.Address = top.Address
	}
	if top.Port != 0 {
		base.Port = top.Port
	}
	if top.SNI != "" {
		base.SNI = top.SNI
	}
	if top.Host != "" {
		base.Host = top.Host
	}
	return base
}

// Apply rewrites address/port and, when asked, SNI and Host. When only the
// address changes, the SNI and Host header the client used before are kept
// as they were: if the link had none and its old address was a domain, that
// domain is written into sni= / host= so TLS and the HTTP Host stay the same.
func (l *Link) Apply(o Override) {
	if l.Form == formOpaque || o.Empty() {
		return
	}
	addr := strings.Trim(strings.TrimSpace(o.Address), "[]")
	old := l.Host()
	if addr != "" && !strings.EqualFold(addr, old) && !isIP(old) && old != "" {
		if o.SNI == "" && l.SNI() == "" && (l.Security() == "tls" || l.Security() == "xtls") {
			o.SNI = old
		}
		if o.Host == "" && l.HostHeader() == "" && l.usesHostHeader() {
			o.Host = old
		}
	}
	switch l.Form {
	case formVmess:
		if addr != "" {
			l.vm["add"] = addr
		}
		if o.Port > 0 {
			if _, isNum := l.vm["port"].(json.Number); isNum {
				l.vm["port"] = json.Number(strconv.Itoa(o.Port))
			} else {
				l.vm["port"] = strconv.Itoa(o.Port)
			}
		}
		if o.SNI != "" {
			l.vm["sni"] = o.SNI
		}
		if o.Host != "" {
			l.vm["host"] = o.Host
		}
	default:
		if addr != "" {
			l.host = addr
		}
		if o.Port > 0 {
			l.port = strconv.Itoa(o.Port)
		}
		if o.SNI != "" {
			l.setParam("sni", o.SNI)
			if l.param("peer") != "" {
				l.setParam("peer", o.SNI)
			}
		}
		if o.Host != "" {
			l.setParam("host", o.Host)
		}
	}
}

// String writes the link back.
func (l *Link) String() string {
	switch l.Form {
	case formOpaque:
		return l.Raw
	case formVmess:
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		_ = e.Encode(l.vm)
		return "vmess://" + base64.StdEncoding.EncodeToString(bytes.TrimSpace(b.Bytes()))
	case formSSLegacy:
		hp := bracketHost(l.host)
		if l.port != "" {
			hp += ":" + l.port
		}
		s := l.Scheme + "://" + l.ssEnc.EncodeToString([]byte(l.userinfo+"@"+hp))
		if l.hasQuery {
			s += "?" + joinQuery(l.query)
		}
		if l.hasFrag {
			s += "#" + l.frag
		}
		return s
	}
	var b strings.Builder
	b.WriteString(l.Raw[:len(l.Scheme)]) // scheme as written
	b.WriteString("://")
	if l.hasUser {
		b.WriteString(l.userinfo)
		b.WriteByte('@')
	}
	b.WriteString(bracketHost(l.host))
	if l.port != "" {
		b.WriteByte(':')
		b.WriteString(l.port)
	}
	b.WriteString(l.rest)
	if l.hasQuery {
		b.WriteByte('?')
		b.WriteString(joinQuery(l.query))
	}
	if l.hasFrag {
		b.WriteByte('#')
		b.WriteString(l.frag)
	}
	return b.String()
}

func joinQuery(q []qpair) string {
	parts := make([]string, 0, len(q))
	for _, p := range q {
		if p.noEq {
			parts = append(parts, p.k)
		} else {
			parts = append(parts, p.k+"="+p.v)
		}
	}
	return strings.Join(parts, "&")
}
