package main

// SubMaster: reads subscription links from other panels (XRay One, 3x-ui,
// SixRay, Marzban, Hiddify, …), lets the admin pick and rewrite configs,
// and serves one merged subscription per SubMaster user. Upstream panels
// are only read, never changed.

import (
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/term"
)

var version = "0.7.1"

const repo = "sahand363/submaster"

func dataDir() string {
	if d := os.Getenv("SUBMASTER_DIR"); d != "" {
		return d
	}
	return "/etc/submaster"
}

const usage = "usage: submaster [menu|serve|init|info|update|uninstall|version]"

func main() {
	dir := dataDir()
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "serve":
		serve(dir)
	case "init":
		initDefaults(dir, true)
	case "info":
		printInfo(dir)
	case "", "menu":
		if cmd == "" && !term.IsTerminal(int(os.Stdin.Fd())) {
			fmt.Println(usage)
			return
		}
		runMenu(dir)
	case "tg-relay":
		relayMain(os.Args[2:])
	case "update":
		if err := selfUpdate(); err != nil {
			fmt.Println("Update failed:", err)
			os.Exit(1)
		}
	case "uninstall":
		uninstall(dir)
	case "version", "-v", "--version":
		fmt.Println("SubMaster", version)
	default:
		fmt.Println(usage)
		os.Exit(2)
	}
}

func serve(dir string) {
	app, err := NewApp(dir)
	if err != nil {
		log.Fatal(err)
	}
	c := app.cfg
	if c.User == "" || c.Port == 0 || c.SubPath == "" {
		log.Fatal("not initialised yet: run `submaster init`")
	}
	app.loadCaches()
	go app.fetchLoop()
	go app.usageLoop()
	go app.nodeUsersLoop()
	go app.tgLoop()
	go app.tgBackupLoop()
	go app.tgAlertLoop()

	var tlsCfg *tls.Config
	if app.tls {
		if _, err := os.Stat(c.CertFile); err == nil {
			r := &certReloader{certFile: c.CertFile, keyFile: c.KeyFile}
			tlsCfg = &tls.Config{GetCertificate: r.Get, MinVersion: tls.VersionTLS12}
			if c.Managed && c.Domain != "" {
				go app.renewLoop()
			}
		} else {
			log.Printf("certificate %s not found, serving plain HTTP", c.CertFile)
			app.tls = false
		}
	}
	ln, err := newReleasableListener(c.Port)
	if err != nil {
		log.Fatal(err)
	}
	listeners := []*releasableListener{ln}
	var subLn *releasableListener
	if app.subPort() != c.Port {
		if subLn, err = newReleasableListener(app.subPort()); err != nil {
			log.Fatal(err)
		}
		listeners = append(listeners, subLn)
	}
	installPanelRelease(listeners...)

	start := func(l *releasableListener, h http.Handler) error {
		srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, TLSConfig: tlsCfg}
		if tlsCfg != nil {
			return l.serve(func(x net.Listener) error { return srv.ServeTLS(x, "", "") })
		}
		return l.serve(srv.Serve)
	}
	if subLn != nil {
		go func() { log.Fatal(start(subLn, app.SubRoutes())) }()
	}
	log.Printf("SubMaster %s: panel %s, subscriptions %s<token>", version, app.panelURL(), app.subBase(app.store.Get()))
	log.Fatal(start(ln, app.Routes()))
}

// renewLoop renews a certificate SubMaster issued itself, 30 days before it
// expires (whatever holds port 80 is stopped for seconds and always started
// again); after a failure it tries again in 6 hours.
func (a *App) renewLoop() {
	for {
		time.Sleep(time.Minute)
		if exp, _, err := certExpiry(a.cfg.CertFile); err == nil && time.Until(exp) < 30*24*time.Hour {
			log.Printf("renewing the certificate of %s (expires %s)", a.cfg.Domain, exp.Format("2006-01-02"))
			if _, _, err := ObtainCert(a.dir, a.cfg.Domain, a.cfg.AcmeEmail, func(f string, x ...any) { log.Printf("acme: "+f, x...) }); err != nil {
				log.Printf("certificate renewal failed: %v", err)
				time.Sleep(6 * time.Hour)
				continue
			}
		}
		time.Sleep(12 * time.Hour)
	}
}
