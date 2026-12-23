package main

// Config identity across fetches (v0.3.1).
//
// A config's ID is the key of its ConfigSet in data.json and stays the same
// for as long as SubMaster can tell it is "the same config", even when the
// upstream link changes. Free / public feeds (Cloudflare-worker style) change
// their links on every fetch: rotating clean IPs, random paths, remarks with
// traffic counters, a new order. Before v0.3.1 the ID was a hash of the
// link's protocol + credential + address + port + path, so each fetch of such
// a feed made "new" configs that took the source's default (included) and the
// admin's choices stayed behind on IDs that no longer existed.
//
// Each fetch is now matched to the stored ConfigSets in passes, from strict
// to loose; a pass only uses sets no earlier pass took:
//
//  0. strict key: the v0.3.0 ID (protocol, credential, address, port,
//     transport, path), the same server exactly
//  1. fingerprint: protocol, credential, address, port, transport (path,
//     query and remark ignored)
//  2. protocol, credential, address (port or transport changed)
//  3. protocol, credential, port, transport, SNI, Host (address rotated)
//  4. position in the feed + protocol, credential, SNI/Host
//  5. the remark without numbers and punctuation, when it is unique on
//     both sides
//
// Sets matched in a pass keep their ID, include flag, overrides, own name
// and country. Configs that match nothing are new and get the source's
// "new configs" choice. IDs stored by v0.3.0 are kept as they are: they are
// the strict key of the link they were made for, so pass 0 finds them.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Select modes of a source.
const (
	selectAll  = "all"  // every config except the ones turned off; new ones are added
	selectOnly = "only" // only the configs picked; new ones are not added
)

type cfgKeys struct {
	strict, fp, alt, ep, slot, rm string
	pos                           int
}

func lowerT(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func keysOf(c *Config, pos int) cfgKeys {
	l := c.Link
	k := cfgKeys{strict: c.ID, pos: pos, rm: remarkKey(l)}
	if l.Form == formOpaque {
		k.fp = hashID(l.IDKey())
		return k
	}
	proto, cred, host, port, nw := l.Protocol(), l.Cred(), lowerT(l.Host()), l.Port(), l.Network()
	name := lowerT(orDefault(l.SNI(), l.HostHeader()))
	k.fp = hashID(strings.Join([]string{"fp", proto, cred, host, port, nw}, "|"))
	k.alt = hashID(l.AltKey())
	k.ep = hashID(strings.Join([]string{"ep", proto, cred, port, nw, lowerT(l.SNI()), lowerT(l.HostHeader())}, "|"))
	k.slot = hashID(strings.Join([]string{"slot", strconv.Itoa(pos), proto, cred, name}, "|"))
	return k
}

// remarkKey: the remark without digits, spaces and punctuation, so traffic
// counters and pings do not change it ("" when too little is left).
func remarkKey(l *Link) string {
	b := strings.Builder{}
	for _, r := range strings.ToLower(l.Remark()) {
		if unicode.IsLetter(r) || unicode.Is(unicode.So, r) {
			b.WriteRune(r)
		}
	}
	if len([]rune(b.String())) < 3 {
		return ""
	}
	return hashID("rm|" + l.Protocol() + "|" + b.String())
}

// storedKey: what a stored set remembers for each pass.
func storedKey(id string, set *ConfigSet, pass int) string {
	switch pass {
	case 0:
		return orDefault(set.Key, id)
	case 1:
		return set.FP
	case 2:
		return set.Alt
	case 3:
		return set.Ep
	case 4:
		return set.Slot
	case 5:
		return set.Rm
	}
	return ""
}

func (k cfgKeys) pass(p int) string {
	switch p {
	case 0:
		return k.strict
	case 1:
		return k.fp
	case 2:
		return k.alt
	case 3:
		return k.ep
	case 4:
		return k.slot
	case 5:
		return k.rm
	}
	return ""
}

// assignIDs matches a fetch to a source's stored sets, gives every config
// its stable ID (written into cfgs) and records what the next fetch needs
// to find them again. fetched: a real fetch (updates "seen" and forgets
// configs gone for 30 days); false when loading the cache at start.
func assignIDs(s *Source, cfgs []*Config, now int64, fetched bool) {
	if s.Configs == nil {
		s.Configs = map[string]*ConfigSet{}
	}
	keys := make([]cfgKeys, len(cfgs))
	for i, c := range cfgs {
		keys[i] = keysOf(c, i+1)
	}
	got := make([]string, len(cfgs)) // stable ID per config
	taken := map[string]bool{}
	// candidates in a fixed order: the most recently seen first, then by
	// their place in that fetch, then by ID (map order is random)
	ids := make([]string, 0, len(s.Configs))
	for id := range s.Configs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := s.Configs[ids[i]], s.Configs[ids[j]]
		if a.Seen != b.Seen {
			return a.Seen > b.Seen
		}
		if pa, pb := posOrder(a.Pos), posOrder(b.Pos); pa != pb {
			return pa < pb
		}
		return ids[i] < ids[j]
	})
	for p := 0; p <= 5; p++ {
		cand := map[string][]string{}
		for _, id := range ids {
			if taken[id] {
				continue
			}
			if k := storedKey(id, s.Configs[id], p); k != "" {
				cand[k] = append(cand[k], id)
			}
		}
		want := map[string][]int{}
		for i := range cfgs {
			if got[i] == "" {
				if k := keys[i].pass(p); k != "" {
					want[k] = append(want[k], i)
				}
			}
		}
		for k, idx := range want {
			c := cand[k]
			if p == 5 && (len(c) != 1 || len(idx) != 1) {
				continue // a name alone is only trusted when it is unique
			}
			for j := 0; j < len(idx) && j < len(c); j++ {
				got[idx[j]], taken[c[j]] = c[j], true
			}
		}
	}
	def := s.SelectMode != selectOnly
	for i, c := range cfgs {
		id := got[i]
		if id == "" {
			id = c.ID
			for n := 2; s.Configs[id] != nil; n++ { // that ID belongs to another config
				id = fmt.Sprintf("%s~%d", c.ID, n)
			}
			s.Configs[id] = &ConfigSet{Include: def}
			taken[id] = true
		}
		set, k := s.Configs[id], keys[i]
		set.Key, set.FP, set.Alt, set.Ep, set.Slot, set.Rm, set.Pos = k.strict, k.fp, k.alt, k.ep, k.slot, k.rm, k.pos
		if set.Key == id {
			set.Key = "" // the ID says it already
		}
		if fetched || set.Seen == 0 {
			set.Seen = now
		}
		c.ID = id
	}
	if !fetched {
		return
	}
	for id, set := range s.Configs {
		if !taken[id] {
			set.Pos = 0 // not in this fetch: no place in it
			if set.Seen > 0 && now-set.Seen > 30*86400 {
				delete(s.Configs, id)
			}
		}
	}
}

// posOrder: sets that were in the last fetch first, in its order.
func posOrder(p int) int {
	if p <= 0 {
		return 1 << 30
	}
	return p
}
