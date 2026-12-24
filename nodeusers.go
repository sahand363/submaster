package main

// Users on nodes (v0.5.0). A SubMaster user can take inbounds from any
// node. SubMaster then keeps one client for that user on each of those
// nodes (name sm-<6 hex>-<name>, the same on every node) and:
//
//   - adds up the traffic of all of them; when the user's GB limit is used
//     up, or the user expires or is turned off, pauses them everywhere
//   - gives every node the user's expiry, and a traffic limit of what that
//     node has counted plus what is left of the total, so a node stops the
//     user by itself even while SubMaster is down
//   - keeps each node's share links (in data.json), so the subscription
//     still has them while a node is offline
//   - removes the client from a node when the user no longer has its
//     inbounds or is deleted
//
// Configs from ordinary sources still work as before and come after the
// node configs (e.g. as spare configs). Sources stay read only.
//
// The reconcile loop runs every 20 s and right after a user or node change.
// It sends a node a command only when something differs from what the node
// reported, so an unchanged user costs the node nothing.

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	nodeLinksEvery = 30 * 60 // seconds between link refreshes per user and node
	gib            = int64(1) << 30
)

var reNodeUserEmail = regexp.MustCompile(`^sm-[0-9a-f]{6}(-[a-z0-9]{1,20})?$`)

// newNodeEmail: the client name a user gets on every node.
func newNodeEmail(name string) string {
	slug := strings.Builder{}
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z' || r >= '0' && r <= '9') && slug.Len() < 20 {
			slug.WriteRune(r)
		}
	}
	e := "sm-" + randHex(3)
	if slug.Len() > 0 {
		e += "-" + slug.String()
	}
	return e
}

// hasNodes: the user takes inbounds from at least one node.
func (u *User) hasNodes() bool {
	for _, ibs := range u.NodePick {
		if len(ibs) > 0 {
			return true
		}
	}
	return false
}

// nodeUsage: what the user used on all nodes (reset taken into account).
func (u *User) nodeUsage() (up, down int64) {
	up, down = u.AdjUp, u.AdjDown
	for _, v := range u.NodeUp {
		up += v
	}
	for _, v := range u.NodeDown {
		down += v
	}
	if up < 0 {
		up = 0
	}
	if down < 0 {
		down = 0
	}
	return
}

// nodeState: why a node user is paused ("" = active).
func (u *User) nodeState(now int64) string {
	up, down := u.nodeUsage()
	switch {
	case !u.Enabled:
		return "off"
	case u.Expiry > 0 && now >= u.Expiry:
		return "expired"
	case u.Limit > 0 && up+down >= u.Limit:
		return "traffic"
	}
	return ""
}

// nodeInfo: the user's own subscription-userinfo when they use nodes.
func (u *User) nodeInfo() *UserInfo {
	up, down := u.nodeUsage()
	return &UserInfo{Upload: up, Download: down, Total: u.Limit, Expire: u.Expiry}
}

// ---------- reconcile ----------

type nodeSync struct {
	kick chan struct{}
	mu   sync.Mutex
	busy map[string]bool // node ids being worked on
}

func (a *App) nodeUsersKick() {
	select {
	case a.nsync.kick <- struct{}{}:
	default:
	}
}

func (a *App) nodeUsersLoop() {
	time.Sleep(5 * time.Second) // nodes come back a few seconds after a start
	for {
		a.reconcileNodes()
		select {
		case <-a.nsync.kick:
			time.Sleep(time.Second) // a burst of saves becomes one pass
		case <-time.After(20 * time.Second):
		}
	}
}

// reconcileNodes does one pass over every online node, in parallel.
func (a *App) reconcileNodes() {
	st := a.store.Get()
	a.collectNodeUsage(st)
	st = a.store.Get()
	now := nowUnix()
	var wg sync.WaitGroup
	for _, n := range st.Nodes {
		a.nodes.mu.Lock()
		rt := a.nodes.rt[n.ID]
		online := rt != nil && rt.online(now)
		a.nodes.mu.Unlock()
		if !online {
			continue
		}
		a.nsync.mu.Lock()
		if a.nsync.busy[n.ID] {
			a.nsync.mu.Unlock()
			continue
		}
		a.nsync.busy[n.ID] = true
		a.nsync.mu.Unlock()
		wg.Add(1)
		go func(id string) {
			defer func() {
				a.nsync.mu.Lock()
				delete(a.nsync.busy, id)
				a.nsync.mu.Unlock()
				wg.Done()
			}()
			a.reconcileNode(st, id)
		}(n.ID)
	}
	wg.Wait()
}

// collectNodeUsage copies each node's counters into the users. A counter
// that went down (client made again on the node, node reset) keeps what was
// counted before, so the user's total never goes back.
func (a *App) collectNodeUsage(st *State) {
	type cnt struct{ up, down int64 }
	seen := map[string]map[string]cnt{} // email -> node -> counters
	for _, n := range st.Nodes {
		snap := a.nodes.snapshot(n.ID)
		if snap.LastSeen == 0 {
			continue
		}
		for _, c := range snap.Clients {
			if seen[c.Email] == nil {
				seen[c.Email] = map[string]cnt{}
			}
			seen[c.Email][n.ID] = cnt{c.Up, c.Down}
		}
	}
	changed := false
	for _, u := range st.Users {
		for node, c := range seen[u.NodeEmail] {
			if u.NodeEmail == "" || (u.NodeUp[node] == c.up && u.NodeDown[node] == c.down) {
				continue
			}
			changed = true
		}
	}
	if !changed {
		return
	}
	_ = a.store.Update(func(s *State) error {
		for _, u := range s.Users {
			if u.NodeEmail == "" {
				continue
			}
			for node, c := range seen[u.NodeEmail] {
				if u.NodeUp == nil {
					u.NodeUp, u.NodeDown = map[string]int64{}, map[string]int64{}
				}
				if c.up < u.NodeUp[node] {
					u.AdjUp += u.NodeUp[node]
				}
				if c.down < u.NodeDown[node] {
					u.AdjDown += u.NodeDown[node]
				}
				u.NodeUp[node], u.NodeDown[node] = c.up, c.down
			}
		}
		return nil
	})
}

// reconcileNode brings one node in line with the users.
func (a *App) reconcileNode(st *State, nodeID string) {
	snap := a.nodes.snapshot(nodeID)
	shared := map[string]bool{}
	for _, ib := range snap.Inbounds {
		shared[ib.ID] = true
	}
	have := map[string]NodeClient{}
	for _, c := range snap.Clients {
		have[c.Email] = c
	}
	now := nowUnix()
	want := map[string]bool{}
	call := func(cmd NodeCmd) (NodeResult, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		return a.nodes.call(ctx, nodeID, cmd)
	}
	for _, u := range st.Users {
		if u.NodeEmail == "" {
			continue
		}
		ibs := []string{}
		for _, id := range u.NodePick[nodeID] {
			if shared[id] {
				ibs = append(ibs, id)
			}
		}
		if len(ibs) == 0 {
			continue
		}
		sort.Strings(ibs)
		want[u.NodeEmail] = true
		cmd := NodeCmd{Op: "ensure", Email: u.NodeEmail, Inbounds: ibs, Expiry: u.Expiry, Disabled: u.nodeState(now) != ""}
		if u.Limit > 0 {
			up, down := u.nodeUsage()
			left := u.Limit - up - down
			if left < 0 {
				left = 0
			}
			cmd.Limit = u.NodeUp[nodeID] + u.NodeDown[nodeID] + left
			if cmd.Limit <= 0 {
				cmd.Limit = 1 // 0 would mean unlimited on the node
			}
		}
		c, ok := have[u.NodeEmail]
		if !ok || !sameNodeClient(c, cmd, u.Limit) {
			if _, err := call(cmd); err != nil {
				a.noteNodeErr(u.ID, nodeID, err.Error())
				continue
			}
			a.noteNodeErr(u.ID, nodeID, "")
			if !ok || !sameStrings(c.Inbounds, ibs) {
				a.refreshNodeLinks(u.ID, nodeID, call)
				continue
			}
		}
		if now-u.NodeLinksAt[nodeID] > nodeLinksEvery || len(u.NodeLinks[nodeID]) == 0 {
			a.refreshNodeLinks(u.ID, nodeID, call)
		}
	}
	// clients SubMaster made for users that are gone or no longer use this node
	for email := range have {
		if !want[email] && reNodeUserEmail.MatchString(email) {
			if _, err := call(NodeCmd{Op: "remove", Email: email}); err == nil {
				a.dropNodeLinks(email, nodeID)
			}
		}
	}
}

// sameNodeClient: does the node already have what the command asks? The
// traffic limit moves as the user uses other nodes, so a small difference
// (5% of the total, at least 100 MB) is not worth a change on the node.
func sameNodeClient(c NodeClient, cmd NodeCmd, total int64) bool {
	ibs := append([]string{}, c.Inbounds...)
	sort.Strings(ibs)
	if !sameStrings(ibs, cmd.Inbounds) || c.Expiry != cmd.Expiry {
		return false
	}
	if cmd.Disabled != c.Disabled {
		// a node may pause by itself at its own limit; that is fine while
		// SubMaster also wants it paused, and fixed by a new limit otherwise
		return false
	}
	if (cmd.Limit == 0) != (c.Limit == 0) {
		return false
	}
	tol := total / 20
	if tol < 100<<20 {
		tol = 100 << 20
	}
	d := c.Limit - cmd.Limit
	return d <= tol && d >= -tol
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (a *App) refreshNodeLinks(userID, nodeID string, call func(NodeCmd) (NodeResult, error)) {
	st := a.store.Get()
	u := st.User(userID)
	if u == nil {
		return
	}
	res, err := call(NodeCmd{Op: "links", Email: u.NodeEmail})
	if err != nil {
		a.noteNodeErr(userID, nodeID, err.Error())
		return
	}
	_ = a.store.Update(func(s *State) error {
		u := s.User(userID)
		if u == nil {
			return nil
		}
		if u.NodeLinks == nil {
			u.NodeLinks, u.NodeLinksAt = map[string][]string{}, map[string]int64{}
		}
		u.NodeLinks[nodeID] = res.Links
		u.NodeLinksAt[nodeID] = nowUnix()
		return nil
	})
}

func (a *App) dropNodeLinks(email, nodeID string) {
	_ = a.store.Update(func(s *State) error {
		for _, u := range s.Users {
			if u.NodeEmail == email {
				delete(u.NodeLinks, nodeID)
				delete(u.NodeLinksAt, nodeID)
			}
		}
		return nil
	})
}

// node errors per user, shown in the panel (memory only)
func (a *App) noteNodeErr(userID, nodeID, msg string) {
	a.nsync.mu.Lock()
	defer a.nsync.mu.Unlock()
	if a.nodeErrs == nil {
		a.nodeErrs = map[string]string{}
	}
	k := userID + "/" + nodeID
	if msg == "" {
		delete(a.nodeErrs, k)
	} else {
		a.nodeErrs[k] = msg
	}
}

func (a *App) userNodeErrs(userID string) map[string]string {
	a.nsync.mu.Lock()
	defer a.nsync.mu.Unlock()
	out := map[string]string{}
	for k, v := range a.nodeErrs {
		if u, n, ok := strings.Cut(k, "/"); ok && u == userID {
			out[n] = v
		}
	}
	return out
}

// ---------- subscription ----------

// nodeConfigs: the user's node configs, named like source configs (the
// node is a source with its own name, flag and country).
func (a *App) nodeConfigs(st *State, u *User) ([]OutConfig, []string) {
	out := []OutConfig{}
	used := []string{}
	if u.nodeState(nowUnix()) != "" {
		return out, used
	}
	srcs := []*Source{}
	byID := map[string][]*Config{}
	for _, n := range st.Nodes {
		links := u.NodeLinks[n.ID]
		if len(u.NodePick[n.ID]) == 0 || len(links) == 0 {
			continue
		}
		s := &Source{ID: "node:" + n.ID, Name: n.Name, Flag: n.Flag, Country: n.Country, Enabled: true,
			Prefix: true, SelectMode: selectAll, NameMode: nameModeDefault, Configs: map[string]*ConfigSet{}}
		cfgs := []*Config{}
		for i, raw := range links {
			l, err := ParseLink(raw)
			if err != nil {
				continue
			}
			// XRay One names a link "<client>-<inbound tag>": keep the tag
			if r := l.Remark(); strings.HasPrefix(r, u.NodeEmail+"-") {
				l.SetRemark(strings.TrimPrefix(r, u.NodeEmail+"-"))
			}
			id := "n" + strconv.Itoa(i)
			cfgs = append(cfgs, &Config{ID: id, Link: l})
			s.Configs[id] = &ConfigSet{Include: true}
		}
		if len(cfgs) > 0 {
			srcs = append(srcs, s)
			byID[s.ID] = cfgs
		}
	}
	// {n} counts over all of this user's node configs (two German nodes
	// give Germany 1, 2, 3 …, not two "Germany 1")
	nums := computeNumbers(&State{Sources: srcs, Settings: st.Settings}, func(id string) []*Config { return byID[id] })
	for _, s := range srcs {
		for _, c := range byID[s.ID] {
			out = append(out, OutConfig{s.ID, c.ID, finalLink(st, s, s.Configs[c.ID], c, nums)})
		}
		used = append(used, s.ID)
	}
	return out, used
}
