package main

// Subscription bodies and the subscription-userinfo header.

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var linkLine = regexp.MustCompile(`(?m)^\s*[A-Za-z][A-Za-z0-9+.-]*://\S`)

// DecodeSub turns a subscription body into its share links. It accepts
// base64 (standard or URL alphabet, padded or not, wrapped or not) and plain
// text with one link per line.
func DecodeSub(body []byte) ([]string, error) {
	s := strings.TrimSpace(strings.TrimPrefix(string(body), "\ufeff"))
	if s == "" {
		return nil, errors.New("empty subscription")
	}
	if !linkLine.MatchString(s) {
		b, _, ok := decodeB64(s)
		if !ok {
			return nil, notLinks(s)
		}
		s = strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
		if !linkLine.MatchString(s) {
			return nil, notLinks(s)
		}
	}
	out := []string{}
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "//") || !strings.Contains(l, "://") {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return nil, errors.New("no share links in the subscription")
	}
	return out, nil
}

func notLinks(s string) error {
	t := strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(t, "{") || strings.HasPrefix(t, "["):
		return errors.New("the source answered with JSON (sing-box / Xray JSON), not share links: set a User-Agent such as v2rayNG for this source, or use the panel's normal (base64) subscription link")
	case strings.Contains(t, "proxies:") || strings.HasPrefix(t, "port:") || strings.HasPrefix(t, "mixed-port:"):
		return errors.New("the source answered with a Clash/Mihomo YAML config, not share links: set a User-Agent such as v2rayNG for this source")
	case strings.HasPrefix(strings.ToLower(t), "<!doctype") || strings.HasPrefix(strings.ToLower(t), "<html"):
		return errors.New("the source answered with a web page, not a subscription (wrong link, or the panel's sub page needs ?format / a User-Agent)")
	}
	return errors.New("not a subscription: neither base64 nor share links")
}

// UserInfo is the subscription-userinfo header.
type UserInfo struct {
	Upload   int64 `json:"upload"`
	Download int64 `json:"download"`
	Total    int64 `json:"total"`
	Expire   int64 `json:"expire"`
}

// ParseUserInfo reads "upload=1; download=2; total=3; expire=4".
func ParseUserInfo(h string) (UserInfo, bool) {
	var u UserInfo
	any := false
	for _, part := range strings.FieldsFunc(h, func(r rune) bool { return r == ';' || r == ',' }) {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			continue
		}
		n := int64(f)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upload":
			u.Upload, any = n, true
		case "download":
			u.Download, any = n, true
		case "total":
			u.Total, any = n, true
		case "expire":
			u.Expire, any = n, true
		}
	}
	return u, any
}

func (u UserInfo) String() string {
	return fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d", u.Upload, u.Download, u.Total, u.Expire)
}

// MergeUserInfo sums upload, download and total; a source with total 0
// (unlimited) makes the sum unlimited too. Expire is the earliest one that
// is set (0 = never).
func MergeUserInfo(list []UserInfo) UserInfo {
	var m UserInfo
	unlimited := false
	for _, u := range list {
		m.Upload += u.Upload
		m.Download += u.Download
		if u.Total <= 0 {
			unlimited = true
		}
		m.Total += u.Total
		if u.Expire > 0 && (m.Expire == 0 || u.Expire < m.Expire) {
			m.Expire = u.Expire
		}
	}
	if unlimited {
		m.Total = 0
	}
	return m
}
