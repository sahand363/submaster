package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// a fake node speaking nodeproto.go
type fakeNode struct {
	t    *testing.T
	url  string
	code NodeCode
}

func (f *fakeNode) poll(p NodePoll, key string) (*http.Response, NodeReply) {
	f.t.Helper()
	if p.Nonce == "" {
		p.Nonce = randHex(8)
	}
	p.Proto, p.App, p.Ver = nodeProto, "xray-one", "test"
	if p.Inbounds == nil {
		p.Inbounds = []NodeInbound{{ID: "de", Tag: "de", Protocol: "vless", Port: "443"}}
	}
	b, _ := json.Marshal(p)
	b = nodeSeal(key, b)
	req, _ := http.NewRequest("POST", f.url, bytes.NewReader(b))
	ts := nodeNow()
	req.Header.Set(nodeHdrID, f.code.ID)
	req.Header.Set(nodeHdrTs, ts)
	req.Header.Set(nodeHdrSig, nodeSign(key, ts, b))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	var r NodeReply
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode == 200 {
		if err := nodeVerify(f.code.Key, resp.Header.Get(nodeHdrTs), resp.Header.Get(nodeHdrSig), buf.Bytes()); err != nil {
			f.t.Fatalf("reply signature: %v", err)
		}
		plain, err := nodeOpen(f.code.Key, buf.Bytes())
		if err != nil {
			f.t.Fatal(err)
		}
		_ = json.Unmarshal(plain, &r)
		if r.Nonce != p.Nonce {
			f.t.Fatal("nonce not echoed")
		}
	}
	return resp, r
}

func TestNodeProtocol(t *testing.T) {
	a, err := NewApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.SubPath = "/s/"
	n := &Node{ID: "n1", Name: "DE", Key: randHex(24)}
	_ = a.store.Update(func(s *State) error { s.Nodes = append(s.Nodes, n); return nil })
	srv := httptest.NewServer(http.HandlerFunc(a.subOrNode))
	defer srv.Close()

	code, err := ParseNodeCode(NodeCode{URL: srv.URL + "/s/_node/poll", ID: n.ID, Key: n.Key}.String())
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeNode{t: t, url: code.URL, code: code}

	// wrong key and replay are refused
	if resp, _ := f.poll(NodePoll{}, randHex(24)); resp.StatusCode != 401 {
		t.Fatalf("bad key: %d", resp.StatusCode)
	}
	if resp, _ := f.poll(NodePoll{Nonce: "same"}, n.Key); resp.StatusCode != 200 {
		t.Fatalf("first poll: %d", resp.StatusCode)
	}
	if resp, _ := f.poll(NodePoll{Nonce: "same"}, n.Key); resp.StatusCode != 401 {
		t.Fatalf("replay: %d", resp.StatusCode)
	}
	if got := a.nodes.snapshot("n1"); len(got.Inbounds) != 1 || got.App != "xray-one" {
		t.Fatalf("inbounds not kept: %+v", got)
	}

	// a command reaches a held poll, and its result comes back to the caller
	done := make(chan NodeResult, 1)
	go func() {
		res, err := a.nodes.call(context.Background(), "n1", NodeCmd{Op: "links", Email: "sm-x"})
		if err != nil {
			t.Error(err)
		}
		done <- res
	}()
	start := time.Now()
	_, r := f.poll(NodePoll{}, n.Key)
	if len(r.Cmds) != 1 || r.Cmds[0].Op != "links" || time.Since(start) > 5*time.Second {
		t.Fatalf("command not delivered: %+v", r)
	}
	f.poll(NodePoll{Results: []NodeResult{{ID: r.Cmds[0].ID, OK: true, Links: []string{"vless://x"}}}}, n.Key)
	if res := <-done; len(res.Links) != 1 {
		t.Fatalf("result: %+v", res)
	}

	// goodbye: the node is offline at once and calls fail fast
	f.poll(NodePoll{Bye: true}, n.Key)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := a.nodes.call(ctx, "n1", NodeCmd{Op: "links", Email: "sm-x"}); err == nil || err.Error() != "the node is offline" {
		t.Fatalf("after bye: %v", err)
	}

	// removed node: 410
	_ = a.store.Update(func(s *State) error { s.Nodes = nil; return nil })
	if resp, _ := f.poll(NodePoll{}, n.Key); resp.StatusCode != http.StatusGone {
		t.Fatalf("removed node: %d", resp.StatusCode)
	}
}

func TestNodeNames(t *testing.T) {
	for e, ok := range map[string]bool{"sm-a1": true, "sm-": false, "alice": false, "sm-a b": false, "sm-é": false, "tunnel-1": false} {
		if validNodeEmail(e) != ok {
			t.Errorf("%q", e)
		}
	}
	if _, err := ParseNodeCode("smn1.???"); err == nil {
		t.Error("bad code accepted")
	}
}
