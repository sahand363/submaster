package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNodeLimitTolerance(t *testing.T) {
	c := NodeClient{Inbounds: []string{"b", "a"}, Limit: 10 * gib, Expiry: 5}
	cmd := NodeCmd{Inbounds: []string{"a", "b"}, Limit: 10*gib + 200<<20, Expiry: 5}
	if !sameNodeClient(c, cmd, 10*gib) { // 200 MB off a 10 GB plan: under 5%
		t.Error("small limit move should not need a change")
	}
	cmd.Limit = 9 * gib
	if sameNodeClient(c, cmd, 10*gib) {
		t.Error("1 GB less must be sent")
	}
	cmd.Limit, cmd.Disabled = 10*gib, true
	if sameNodeClient(c, cmd, 10*gib) {
		t.Error("pause must be sent")
	}
	if reNodeUserEmail.MatchString("sm-test") || !reNodeUserEmail.MatchString(newNodeEmail("Ali Rezâ 2")) {
		t.Error("node email pattern")
	}
}

// a user over their limit is paused on the node, and usage survives a
// counter reset on the node
func TestNodeUserReconcile(t *testing.T) {
	a, err := NewApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.SubPath = "/s/"
	n := &Node{ID: "n1", Name: "DE", Country: "DE", Key: randHex(24)}
	u := &User{ID: "u1", Name: "ali", Token: newToken(), Enabled: true, InfoMode: "sum", Limit: gib,
		NodePick: map[string][]string{"n1": {"de"}}, NodeEmail: "sm-abcdef-ali"}
	_ = a.store.Update(func(s *State) error { s.Nodes, s.Users = []*Node{n}, []*User{u}; return nil })
	srv := httptest.NewServer(http.HandlerFunc(a.subOrNode))
	defer srv.Close()
	f := &fakeNode{t: t, url: srv.URL + "/s/_node/poll", code: NodeCode{URL: srv.URL + "/s/_node/poll", ID: "n1", Key: n.Key}}

	// node has the client and 600 MB on it; an old client of a deleted user too
	clients := []NodeClient{
		{Email: "sm-abcdef-ali", Inbounds: []string{"de"}, Up: 100 << 20, Down: 500 << 20, Limit: gib},
		{Email: "sm-000000-gone", Inbounds: []string{"de"}},
		{Email: "sm-test", Inbounds: []string{"de"}},
	}
	f.poll(NodePoll{Clients: clients}, n.Key)
	go a.reconcileNodes()
	ops := map[string]NodeCmd{}
	deadline := time.Now().Add(5 * time.Second)
	results := []NodeResult{}
	for time.Now().Before(deadline) && len(ops) < 2 {
		_, r := f.poll(NodePoll{Clients: clients, Results: results}, n.Key)
		results = nil
		for _, c := range r.Cmds {
			ops[c.Op+" "+c.Email] = c
			res := NodeResult{ID: c.ID, OK: true}
			if c.Op == "links" {
				res.Links = []string{"vless://11111111-2222-3333-4444-555555555555@1.2.3.4:443?type=tcp#sm-abcdef-ali-de"}
			}
			results = append(results, res)
		}
	}
	if _, ok := ops["remove sm-000000-gone"]; !ok {
		t.Errorf("orphan not removed: %v", ops)
	}
	if _, ok := ops["remove sm-test"]; ok {
		t.Error("sm-test must be left alone")
	}
	if _, ok := ops["links sm-abcdef-ali"]; !ok {
		t.Errorf("links not fetched: %v", ops)
	}
	f.poll(NodePoll{Clients: clients, Results: results}, n.Key) // hand in the last results
	time.Sleep(200 * time.Millisecond)

	st := a.store.Get()
	cfgs, _ := a.BuildUser(st, st.User("u1"), nil)
	if len(cfgs) != 1 || !strings.Contains(cfgs[0].Link.Remark(), "DE") {
		t.Fatalf("node config not in the subscription: %+v", cfgs)
	}
	if info := a.userInfoFor(st.User("u1"), nil); info == nil || info.Total != gib || info.Upload+info.Download != 600<<20 {
		t.Fatalf("info: %+v", info)
	}

	// the node made the client again (counter back to 0) and then 450 MB more
	a.collectNodeUsage(a.store.Get())
	clients[0].Up, clients[0].Down = 0, 450<<20
	f.poll(NodePoll{Clients: clients}, n.Key)
	a.collectNodeUsage(a.store.Get())
	uu := a.store.Get().User("u1")
	if up, down := uu.nodeUsage(); up+down != 1050<<20 {
		t.Fatalf("usage after reset on node: %d MB", (up+down)>>20)
	}
	if uu.nodeState(nowUnix()) != "traffic" {
		t.Fatalf("state %q", uu.nodeState(nowUnix()))
	}
	if cfgs, _ := a.BuildUser(a.store.Get(), uu, nil); len(cfgs) != 0 {
		t.Error("a paused user gets no node configs")
	}
}
