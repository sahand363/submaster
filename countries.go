package main

// Countries: the built-in table (countries.txt) and finding a config's
// country in its remark.
//
// countries.txt, one country per line:
//
//	CODE|English name|Persian name|English aliases;…|Persian aliases;…
//
// A Persian name starting with '!' is only shown, never searched for in
// remarks (it is also an everyday word, e.g. مالی "financial").

import (
	_ "embed"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed countries.txt
var countriesTxt string

type Country struct {
	Code string `json:"code"`
	EN   string `json:"en"`
	FA   string `json:"fa"`
	Flag string `json:"flag"`
}

type countryNeedle struct {
	text string // normalised
	code string
	en   bool // ASCII/Latin needle (case-insensitive)
}

var (
	countryList    []Country
	countryByCode  = map[string]*Country{}
	countryNeedles []countryNeedle
)

func init() {
	for _, ln := range strings.Split(countriesTxt, "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		for len(f) < 5 {
			f = append(f, "")
		}
		code := strings.ToUpper(strings.TrimSpace(f[0]))
		fa := strings.TrimSpace(f[2])
		hiddenFA := strings.HasPrefix(fa, "!")
		fa = strings.TrimPrefix(fa, "!")
		countryList = append(countryList, Country{Code: code, EN: strings.TrimSpace(f[1]), FA: fa, Flag: flagEmoji(code)})
		add := func(s string, en bool) {
			if s = normText(strings.TrimSpace(s)); s != "" {
				countryNeedles = append(countryNeedles, countryNeedle{s, code, en})
			}
		}
		add(f[1], true)
		if !hiddenFA {
			add(fa, false)
		}
		for _, a := range strings.Split(f[3], ";") {
			add(a, true)
		}
		for _, a := range strings.Split(f[4], ";") {
			add(strings.TrimPrefix(a, "!"), false)
		}
	}
	for i := range countryList {
		countryByCode[countryList[i].Code] = &countryList[i]
	}
	// longest first, so "United States of America" beats "America" at the
	// same position
	sort.SliceStable(countryNeedles, func(i, j int) bool {
		return utf8.RuneCountInString(countryNeedles[i].text) > utf8.RuneCountInString(countryNeedles[j].text)
	})
}

// CountryOf returns the table entry for a code ("" / unknown = nil). UK is
// accepted for GB.
func CountryOf(code string) *Country {
	code = strings.ToUpper(strings.TrimSpace(code))
	if a, ok := codeAliases[code]; ok {
		code = a
	}
	return countryByCode[code]
}

// normCountry: a valid stored code, or "" (a flag emoji is accepted too).
func normCountry(s string) string {
	s = strings.TrimSpace(s)
	if c := flagCode(s); c != "" {
		s = c
	}
	if c := CountryOf(s); c != nil {
		return c.Code
	}
	return ""
}

// normText: lower case, Arabic ي/ك → Persian ی/ک, no ZWNJ / tatweel /
// diacritics, so "ايران", "ایران" and "ای‌ران" compare equal.
func normText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == 'ي' || r == 'ى':
			r = 'ی'
		case r == 'ك':
			r = 'ک'
		case r == 'ة':
			r = 'ه'
		case r == '\u200c' || r == '\u200d' || r == '\u0640' || r == '\u200f' || r == '\u200e':
			continue
		case r >= '\u064B' && r <= '\u0652':
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// isRegional: a flag letter (regional indicator symbol).
func isRegional(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// flagCode: "🇩🇪" → "DE".
func flagCode(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 2 && isRegional(r[0]) && isRegional(r[1]) {
		return string(rune('A'+r[0]-0x1F1E6)) + string(rune('A'+r[1]-0x1F1E6))
	}
	return ""
}

var codeAliases = map[string]string{"UK": "GB", "USA": "US", "UAE": "AE", "KSA": "SA"}

// Two-letter codes that are also everyday words, abbreviations or protocol
// names in remarks: never taken as a country code (their flags and names
// still are).
var ambiguousCodes = map[string]bool{
	"SS": true, "WS": true, "TV": true, "CC": true, "ID": true, "AI": true, "IO": true, "PS": true, "AS": true,
	"BY": true, "TO": true, "SO": true, "NA": true, "TM": true, "PM": true, "IN": true, "IS": true, "ME": true,
	"NO": true, "DO": true, "BE": true, "AT": true, "CF": true, "MS": true, "RE": true, "ST": true, "GG": true,
	"BS": true, "TC": true, "AD": true, "VA": true, "LA": true, "FM": true, "MP": true, "UM": true, "AQ": true,
	"BV": true, "HM": true, "TF": true, "IM": true, "GP": true, "MO": true, "AX": true, "BL": true, "MF": true,
	"BQ": true, "NU": true, "PN": true, "SH": true, "CX": true, "YT": true, "EH": true, "GS": true, "SJ": true,
	"KY": true, "VI": true, "VG": true, "PR": true, "MQ": true, "GU": true, "MH": true, "NF": true, "CK": true,
}

// isWordRune: a rune that would make a name match only part of a word
// (digits are fine: "Germany2" is Germany).
func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) }

// DetectCountry finds the country a remark talks about: its first flag
// emoji, else the earliest country / city name (English or Persian, whole
// words), else the earliest upper-case country code. "" = none.
func DetectCountry(remark string) string {
	rs := []rune(remark)
	for i := 0; i+1 < len(rs); i++ {
		if isRegional(rs[i]) && isRegional(rs[i+1]) {
			if c := countryByCode[flagCode(string(rs[i:i+2]))]; c != nil {
				return c.Code
			}
			i++
		}
	}
	if c := detectByName(remark); c != "" {
		return c
	}
	return detectByCode(rs)
}

func detectByName(remark string) string {
	hay := []rune(normText(remark))
	best, bestPos, bestLen := "", len(hay)+1, 0
	h := string(hay)
	for _, n := range countryNeedles {
		nr := []rune(n.text)
		from := 0
		for from <= len(h) {
			k := strings.Index(h[from:], n.text)
			if k < 0 {
				break
			}
			bpos := from + k
			pos := utf8.RuneCountInString(h[:bpos])
			end := pos + len(nr)
			okL := pos == 0 || !isWordRune(hay[pos-1])
			okR := end >= len(hay) || !isWordRune(hay[end])
			if okL && okR {
				if pos < bestPos || (pos == bestPos && len(nr) > bestLen) {
					best, bestPos, bestLen = n.code, pos, len(nr)
				}
				break
			}
			from = bpos + len(n.text)
		}
	}
	return best
}

func detectByCode(rs []rune) string {
	isUp := func(r rune) bool { return r >= 'A' && r <= 'Z' }
	for i := 0; i < len(rs); i++ {
		if !isUp(rs[i]) || (i > 0 && unicode.IsLetter(rs[i-1])) {
			continue
		}
		j := i
		for j < len(rs) && isUp(rs[j]) {
			j++
		}
		if j < len(rs) && unicode.IsLetter(rs[j]) { // "Germany", "DEx"
			i = j
			continue
		}
		w := string(rs[i:j])
		if a, ok := codeAliases[w]; ok {
			return a
		}
		if len(w) == 2 && !ambiguousCodes[w] && countryByCode[w] != nil {
			afterDigit := i > 0 && unicode.IsDigit(rs[i-1])
			if !(afterDigit && (w == "GB" || w == "AM")) {
				return w
			}
		}
		i = j
	}
	return ""
}
