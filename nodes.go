package main

// Nodes (v0.4.0): XRay One panels (later SixRay) that connect to SubMaster
// and let it make clients on the inbounds their admin shared. See
// nodeproto.go for the protocol. Sources stay as they were: read only.
//
// The node list (id, name, key) is in data.json; what a node reports
// (inbounds, clients, version, last poll) lives in memory and comes back
// with the node's next poll, a few seconds after SubMaster starts.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type Node struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Flag    string `json:"flag,omitempty"`    // emoji or 2-letter code, for config names (v0.5.0)
	Country string `json:"country,omitempty"` // country code of its configs (v0.5.0)
	Key     string `json:"key"`
	Created int64  `json:"created"`
}

type nodeRT struct {
	LastSeen int64         `json:"lastSeen"`
	App      string        `json:"app"`
	Ver      string        `json:"ver"`
	Host     string        `json:"host"`
	IP       string        `json:"ip"`
	Inbounds []NodeInbound `json:"inbounds"`
	Clients  []NodeClient  `json:"clients"`
	LastErr  string        `json:"lastErr,omitempty"` // last refused poll (bad signature, clock)
	ErrAt    int64         `json:"errAt,omitempty"`

	queue     []NodeCmd
	wake      chan struct{}
	waiters   map[string]chan NodeResult
	nonces    map[string]int64
	polling   int
	hung      bool          // the node closed its held poll and has not come back
	haveLists bool          // got the node's inbounds since SubMaster started
	cut       chan struct{} // closed when a newer poll replaces the held one
}

func (r *nodeRT) online(now int64) bool {
	return r.LastSeen > 0 && !r.hung && now-r.LastSeen <= nodeOnlineFor
}

type nodeHub struct {
	mu sync.Mutex
	rt map[string]*nodeRT
}

func newNodeHub() *nodeHub { return &nodeHub{rt: map[string]*nodeRT{}} }

// get returns the node's runtime record (made on first use); hub lock held.
func (h *nodeHub) get(id string) *nodeRT {
	r := h.rt[id]
	if r == nil {
		r = &nodeRT{wake: make(chan struct{}, 1), waiters: map[string]chan NodeResult{}, nonces: map[string]int64{}}
		h.rt[id] = r
	}
	return r
}

func (h *nodeHub) forget(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r := h.rt[id]; r != nil {
		for _, c := range r.waiters {
			close(c)
		}
	}
	delete(h.rt, id)
}

// snapshot copies what the panel shows of a node.
func (h *nodeHub) snapshot(id string) nodeRT {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.rt[id]
	if r == nil {
		return nodeRT{Inbounds: []NodeInbound{}, Clients: []NodeClient{}}
	}
	c := nodeRT{hung: r.hung, LastSeen: r.LastSeen, App: r.App, Ver: r.Ver, Host: r.Host, IP: r.IP, LastErr: r.LastErr, ErrAt: r.ErrAt,
		Inbounds: append([]NodeInbound{}, r.Inbounds...), Clients: append([]NodeClient{}, r.Clients...)}
	return c
}

func (h *nodeHub) refuse(id, msg string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if strings.TrimSpace(id) == "" {
		return
	}
	if _, ok := h.rt[id]; !ok {
		return
	}
	r := h.get(id)
	r.LastErr, r.ErrAt = msg, nowUnix()
}

// call sends one command to a node and waits for its result.
func (h *nodeHub) call(ctx context.Context, id string, cmd NodeCmd) (NodeResult, error) {
	cmd.ID = randHex(8)
	ch := make(chan NodeResult, 1)
	h.mu.Lock()
	r := h.get(id)
	if !r.online(nowUnix()) {
		h.mu.Unlock()
		return NodeResult{}, errors.New("the node is offline")
	}
	r.queue = append(r.queue, cmd)
	r.waiters[cmd.ID] = ch
	select {
	case r.wake <- struct{}{}:
	default:
	}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		if r := h.rt[id]; r != nil {
			delete(r.waiters, cmd.ID)
			for i, q := range r.queue { // not picked up yet: never send it late
				if q.ID == cmd.ID {
					r.queue = append(r.queue[:i], r.queue[i+1:]...)
					break
				}
			}
		}
		h.mu.Unlock()
	}()
	select {
	case res, ok := <-ch:
		if !ok {
			return NodeResult{}, errors.New("the node was removed")
		}
		if !res.OK {
			return res, errors.New(orDefault(res.Error, "the node refused"))
		}
		return res, nil
	case <-ctx.Done():
		return NodeResult{}, errors.New("the node did not answer in time")
	}
}

// handleNodePoll: POST <sub path>_node/poll, the only door a node uses.
func (a *App) handleNodePoll(w http.ResponseWriter, r *http.Request) {
	a.servePoll(w, r, a.nodes, func(id string) (string, bool) {
		for _, n := range a.store.Get().Nodes {
			if n.ID == id {
				return n.Key, true
			}
		}
		return "", false
	}, true)
}

// servePoll answers one long poll of a node (or of the Telegram relay,
// which speaks the same protocol with its own hub and key).
func (a *App) servePoll(w http.ResponseWriter, r *http.Request, h *nodeHub, keyOf func(string) (string, bool), lists bool) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	id := r.Header.Get(nodeHdrID)
	key, ok := keyOf(id)
	if !ok {
		http.Error(w, "unknown: it was removed from SubMaster, pair again", http.StatusGone)
		return
	}
	box, err := io.ReadAll(io.LimitReader(r.Body, nodeMaxBody))
	if err != nil {
		http.Error(w, "read error", 400)
		return
	}
	if err := nodeVerify(key, r.Header.Get(nodeHdrTs), r.Header.Get(nodeHdrSig), box); err != nil {
		h.refuse(id, err.Error())
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	body, err := nodeOpen(key, box)
	var p NodePoll
	if err != nil || json.Unmarshal(body, &p) != nil || p.Nonce == "" {
		http.Error(w, "bad request", 400)
		return
	}
	now := nowUnix()
	h.mu.Lock()
	rt := h.get(id)
	if _, dup := rt.nonces[p.Nonce]; dup {
		h.mu.Unlock()
		http.Error(w, "replayed", http.StatusUnauthorized)
		return
	}
	for k, t := range rt.nonces {
		if now-t > 2*nodeMaxSkew {
			delete(rt.nonces, k)
		}
	}
	rt.nonces[p.Nonce] = now
	fresh := !rt.online(now) // first poll (or back after a break): answer at once
	rt.LastSeen, rt.App, rt.Ver, rt.Host, rt.IP = now, p.App, p.Ver, p.Host, clientIP(r)
	rt.LastErr, rt.ErrAt, rt.hung = "", 0, false
	if p.Inbounds != nil {
		rt.Inbounds, rt.haveLists = p.Inbounds, true
	}
	if p.Clients != nil && p.Partial {
		pos := map[string]int{}
		for i, c := range rt.Clients {
			pos[c.Email] = i
		}
		for _, c := range p.Clients {
			if i, ok := pos[c.Email]; ok {
				rt.Clients[i] = c
			} else {
				rt.Clients = append(rt.Clients, c)
			}
		}
	} else if p.Clients != nil {
		rt.Clients = p.Clients
	}
	want := lists && !rt.haveLists
	for _, res := range p.Results {
		if c, ok := rt.waiters[res.ID]; ok {
			c <- res
			delete(rt.waiters, res.ID)
		}
	}
	if p.Bye {
		rt.hung = true
		for _, q := range rt.queue {
			if c, ok := rt.waiters[q.ID]; ok {
				c <- NodeResult{ID: q.ID, Error: "the link was turned off on the other side"}
				delete(rt.waiters, q.ID)
			}
		}
		rt.queue = nil
	}
	// a newer poll from the same node ends an older one still held
	rt.polling++
	mine := rt.polling
	wake := rt.wake
	if rt.cut != nil {
		close(rt.cut)
	}
	rt.cut = make(chan struct{})
	cut := rt.cut
	hold := len(rt.queue) == 0 && len(p.Results) == 0 && !fresh && !p.Bye && !want
	h.mu.Unlock()

	if hold {
		t := time.NewTimer(nodeHoldSecs * time.Second)
		select {
		case <-wake:
		case <-cut:
		case <-t.C:
		case <-r.Context().Done():
			// the node hung up (turned off, restarted, network): offline now,
			// so commands fail at once instead of waiting for a timeout
			h.mu.Lock()
			if x := h.rt[id]; x != nil && x.polling == mine {
				x.hung = true
			}
			h.mu.Unlock()
		}
		t.Stop()
	}
	h.mu.Lock()
	rt = h.rt[id]
	var cmds []NodeCmd
	if rt != nil && rt.polling == mine {
		cmds, rt.queue = rt.queue, nil
		rt.LastSeen = nowUnix()
	} else if rt != nil && len(rt.queue) > 0 {
		select { // this poll took the wake-up meant for the newer one
		case rt.wake <- struct{}{}:
		default:
		}
	}
	h.mu.Unlock()
	out, _ := json.Marshal(NodeReply{Proto: nodeProto, Nonce: p.Nonce, Cmds: cmds, Want: want})
	sealed := nodeSeal(key, out)
	ts := nodeNow()
	w.Header().Set("Content-Type", nodeCType)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set(nodeHdrTs, ts)
	w.Header().Set(nodeHdrSig, nodeSign(key, ts, sealed))
	_, _ = io.Copy(w, bytes.NewReader(sealed))
}

// isNodePath: the poll address under the subscription path.
func (a *App) isNodePath(p string) bool {
	return p == a.cfg.SubPath+"_node/poll"
}

// isRelayPath: the Telegram relay's poll address.
func (a *App) isRelayPath(p string) bool {
	return p == a.cfg.SubPath+"_tg/poll"
}

func (a *App) nodeCode(st *State, n *Node) string {
	return NodeCode{URL: a.subBase(st) + "_node/poll", ID: n.ID, Key: n.Key}.String()
}

// ---------- panel API ----------

type nodeOut struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Flag    string `json:"flag,omitempty"`
	Country string `json:"country,omitempty"`
	Created int64  `json:"created"`
	Online  bool   `json:"online"`
	nodeRT
}

func (a *App) apiNodes(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"nodes": a.nodeList(a.store.Get()), "now": nowUnix()})
}

func (a *App) nodeList(st *State) []nodeOut {
	out := []nodeOut{}
	now := nowUnix()
	for _, n := range st.Nodes {
		rt := a.nodes.snapshot(n.ID)
		sort.Slice(rt.Clients, func(i, j int) bool { return rt.Clients[i].Email < rt.Clients[j].Email })
		out = append(out, nodeOut{ID: n.ID, Name: n.Name, Flag: n.Flag, Country: n.Country, Created: n.Created, Online: rt.online(now), nodeRT: rt})
	}
	return out
}

func (a *App) apiNodeAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 60 {
		jsonErr(w, 400, "name is required (60 characters at most)")
		return
	}
	n := &Node{ID: randHex(6), Name: req.Name, Key: randHex(24), Created: nowUnix()}
	if err := a.store.Update(func(s *State) error { s.Nodes = append(s.Nodes, n); return nil }); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]any{"id": n.ID, "code": a.nodeCode(a.store.Get(), n)})
}

func (a *App) apiNodeSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Flag    string `json:"flag"`
		Country string `json:"country"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 60 {
		jsonErr(w, 400, "name is required (60 characters at most)")
		return
	}
	req.Country = strings.ToUpper(strings.TrimSpace(req.Country))
	if req.Country != "" && CountryOf(req.Country) == nil {
		jsonErr(w, 400, "unknown country code")
		return
	}
	err := a.store.Update(func(s *State) error {
		n := s.Node(req.ID)
		if n == nil {
			return errors.New("node not found")
		}
		n.Name, n.Flag, n.Country = req.Name, strings.TrimSpace(req.Flag), req.Country
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}

// apiNodeCode shows the pairing code; renew makes a new key, so the old
// code (and the node paired with it) stops working.
func (a *App) apiNodeCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Renew bool   `json:"renew"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	err := a.store.Update(func(s *State) error {
		n := s.Node(req.ID)
		if n == nil {
			return errors.New("node not found")
		}
		if req.Renew {
			n.Key = randHex(24)
		}
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	st := a.store.Get()
	jsonOK(w, map[string]string{"code": a.nodeCode(st, st.Node(req.ID))})
}

// apiNodeDelete removes a node from SubMaster (and from every user). The
// clients it made there stay on the node until the node's admin removes
// them: SubMaster never changes a node it no longer knows. To clean up
// first, take the node's inbounds away from the users and wait a moment.
func (a *App) apiNodeDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	err := a.store.Update(func(s *State) error {
		for i, n := range s.Nodes {
			if n.ID == req.ID {
				s.Nodes = append(s.Nodes[:i], s.Nodes[i+1:]...)
				for _, u := range s.Users { // keep what was used there in the total
					u.AdjUp += u.NodeUp[req.ID]
					u.AdjDown += u.NodeDown[req.ID]
					delete(u.NodePick, req.ID)
					delete(u.NodeLinks, req.ID)
					delete(u.NodeLinksAt, req.ID)
					delete(u.NodeUp, req.ID)
					delete(u.NodeDown, req.ID)
				}
				return nil
			}
		}
		return errors.New("node not found")
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	a.nodes.forget(req.ID)
	jsonOK(w, map[string]bool{"ok": true})
}

const nodeTestEmail = "sm-test"

// apiNodeTest makes (or replaces) the test client "sm-test" on the chosen
// inbounds: valid 1 hour, 1 GB, then the node pauses it by itself.
func (a *App) apiNodeTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string   `json:"id"`
		Inbounds []string `json:"inbounds"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if a.store.Get().Node(req.ID) == nil {
		jsonErr(w, 400, "node not found")
		return
	}
	if len(req.Inbounds) == 0 {
		jsonErr(w, 400, "pick at least one inbound")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	cmd := NodeCmd{Op: "ensure", Email: nodeTestEmail, Inbounds: req.Inbounds, Limit: 1 << 30, Expiry: time.Now().Add(time.Hour).Unix()}
	if _, err := a.nodes.call(ctx, req.ID, cmd); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	res, err := a.nodes.call(ctx, req.ID, NodeCmd{Op: "links", Email: nodeTestEmail})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if res.Links == nil {
		res.Links = []string{}
	}
	jsonOK(w, map[string]any{"ok": true, "email": nodeTestEmail, "links": res.Links})
}

// apiNodeRemoveClient deletes one "sm-" client from a node.
func (a *App) apiNodeRemoveClient(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if err := readJSON(r, &req); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if !validNodeEmail(req.Email) {
		jsonErr(w, 400, "only sm- clients can be removed from here")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	if _, err := a.nodes.call(ctx, req.ID, NodeCmd{Op: "remove", Email: req.Email}); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}
