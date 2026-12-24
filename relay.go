package main

// Telegram relay (v0.6.0): "submaster tg-relay run" on a foreign server
// that can reach Telegram. It connects OUT to SubMaster's subscription port
// with the relay code from the panel (Settings → Telegram bot), makes the
// Bot API calls SubMaster hands it and sends back Telegram's answers. It
// opens no port, so it never clashes with anything on that server.
// Installed by relay.sh as /usr/local/bin/submaster-relay with the unit
// submaster-relay.service; the code is in /etc/submaster-relay/code.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func relayDir() string {
	if d := os.Getenv("SUBMASTER_RELAY_DIR"); d != "" {
		return d
	}
	return "/etc/submaster-relay"
}

func relayMain(args []string) {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "run":
		relayRun()
	case "set":
		if len(args) < 2 {
			fmt.Println("usage: submaster tg-relay set <code>")
			os.Exit(2)
		}
		if _, err := ParseNodeCode(args[1]); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		_ = os.MkdirAll(relayDir(), 0o700)
		if err := writeAtomic(filepath.Join(relayDir(), "code"), []byte(strings.TrimSpace(args[1])+"\n"), 0o600); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("saved")
	default:
		fmt.Println("usage: submaster tg-relay run | set <code>")
		os.Exit(2)
	}
}

type relayPollOut struct {
	cmds []NodeCmd
	err  error
}

func relayRun() {
	b, err := os.ReadFile(filepath.Join(relayDir(), "code"))
	if err != nil {
		log.Fatal("no relay code: run `submaster tg-relay set <code>`")
	}
	code, err := ParseNodeCode(string(b))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("SubMaster Telegram relay %s → %s", version, hostOfURL(code.URL))
	var mu sync.Mutex
	results := []NodeResult{}
	ready := make(chan struct{}, 1)
	replies := make(chan relayPollOut, 4)
	poll := func(res []NodeResult) {
		go func() {
			cmds, err := relayPoll(code, res)
			replies <- relayPollOut{cmds, err}
		}()
	}
	take := func() []NodeResult {
		mu.Lock()
		defer mu.Unlock()
		r := results
		results = []NodeResult{}
		return r
	}
	outstanding := 0
	backoff := 3 * time.Second
	connected := false
	for {
		if outstanding == 0 {
			poll(take())
			outstanding++
		}
		select {
		case rep := <-replies:
			outstanding--
			if rep.err != nil {
				if connected {
					log.Printf("lost SubMaster: %v", rep.err)
				}
				connected = false
				if strings.Contains(rep.err.Error(), " 410 ") {
					log.Printf("this relay was removed in SubMaster: set a new code")
				}
				time.Sleep(backoff)
				if backoff < time.Minute {
					backoff *= 2
				}
				continue
			}
			if !connected {
				log.Printf("connected to SubMaster")
				connected = true
			}
			backoff = 3 * time.Second
			for _, c := range rep.cmds {
				go func(c NodeCmd) { // a getUpdates must not hold up a sendMessage
					r := NodeResult{ID: c.ID}
					if c.Op != "tg" || c.TG == nil {
						r.Error = "a relay only makes Telegram calls"
					} else if data, err := tgHTTP(os.Getenv("SUBMASTER_TG_API"), "", c.TG.Token, c.TG); err != nil {
						r.Error = err.Error()
					} else {
						r.OK, r.Data = true, json.RawMessage(data)
					}
					mu.Lock()
					results = append(results, r)
					mu.Unlock()
					select {
					case ready <- struct{}{}:
					default:
					}
				}(c)
			}
		case <-ready:
			// answers are ready while a poll waits: send them now (SubMaster
			// ends the waiting poll and answers this one at once)
			if r := take(); len(r) > 0 {
				poll(r)
				outstanding++
			}
		}
	}
}

func relayPoll(code NodeCode, results []NodeResult) ([]NodeCmd, error) {
	p := NodePoll{Proto: nodeProto, Nonce: randHex(12), App: "tg-relay", Ver: version, Results: results}
	body, _ := json.Marshal(p)
	sealed := nodeSeal(code.Key, body)
	ctx, cancel := context.WithTimeout(context.Background(), (nodeHoldSecs+20)*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, code.URL, bytes.NewReader(sealed))
	if err != nil {
		return nil, err
	}
	ts := nodeNow()
	req.Header.Set("Content-Type", nodeCType)
	req.Header.Set(nodeHdrID, code.ID)
	req.Header.Set(nodeHdrTs, ts)
	req.Header.Set(nodeHdrSig, nodeSign(code.Key, ts, sealed))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, nodeMaxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("SubMaster answered %d %s", resp.StatusCode, strings.TrimSpace(string(out)))
	}
	if err := nodeVerify(code.Key, resp.Header.Get(nodeHdrTs), resp.Header.Get(nodeHdrSig), out); err != nil {
		return nil, errors.New("SubMaster's answer failed the check: " + err.Error())
	}
	plain, err := nodeOpen(code.Key, out)
	var r NodeReply
	if err != nil || json.Unmarshal(plain, &r) != nil || r.Nonce != p.Nonce {
		return nil, errors.New("SubMaster's answer failed the check")
	}
	return r.Cmds, nil
}

func hostOfURL(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.Index(u, "/"); i >= 0 {
		u = u[:i]
	}
	return u
}
