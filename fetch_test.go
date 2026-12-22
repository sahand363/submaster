package main

import (
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A source fetched through an HTTP proxy, over TLS with a self-signed
// certificate (Insecure), with a custom User-Agent.
func TestFetchProxyInsecureUA(t *testing.T) {
	body := base64.StdEncoding.EncodeToString([]byte("trojan://pw@1.2.3.4:443#a\nvless://id@5.6.7.8:443?security=none#b"))
	var ua atomic.Value
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua.Store(r.UserAgent())
		w.Header().Set("subscription-userinfo", "upload=1; download=2; total=3; expire=4")
		_, _ = io.WriteString(w, body)
	}))
	defer up.Close()
	var proxied atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "connect only", 400)
			return
		}
		proxied.Add(1)
		conn, err := net.Dial("tcp", r.Host)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		hj, _ := w.(http.Hijacker)
		w.WriteHeader(200)
		cl, _, _ := hj.Hijack()
		go func() { _, _ = io.Copy(conn, cl) }()
		_, _ = io.Copy(cl, conn)
		cl.Close()
		conn.Close()
	}))
	defer proxy.Close()

	s := &Source{URL: up.URL + "/sub", UserAgent: "Hiddify/2.0", Proxy: proxy.URL}
	if _, err := fetchURL(s); err == nil {
		t.Fatal("self-signed certificate must fail without Insecure")
	}
	s.Insecure = true
	r, err := fetchURL(s)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := DecodeSub(r.body)
	if err != nil || len(lines) != 2 || r.userInfo == "" {
		t.Fatalf("lines %v userinfo %q err %v", lines, r.userInfo, err)
	}
	if ua.Load() != "Hiddify/2.0" || proxied.Load() == 0 {
		t.Fatalf("ua %v proxied %d", ua.Load(), proxied.Load())
	}
	for _, bad := range []string{"ftp://x:1", "nonsense"} {
		if _, err := sourceClient(&Source{Proxy: bad}); err == nil || !strings.Contains(err.Error(), "proxy") {
			t.Errorf("proxy %q must be refused: %v", bad, err)
		}
	}
	if _, err := sourceClient(&Source{Proxy: "socks5h://u:p@127.0.0.1:1080"}); err != nil {
		t.Errorf("socks5h: %v", err)
	}
}
