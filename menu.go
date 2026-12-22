package main

// SSH (terminal) menu. The installer asks nothing; every panel setting is
// changed here, and each action returns to the menu.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

var stdin = bufio.NewReader(os.Stdin)

func prompt(q, def string) string {
	if def != "" {
		fmt.Printf("  %s [%s]: ", q, def)
	} else {
		fmt.Printf("  %s: ", q)
	}
	s, _ := stdin.ReadString('\n')
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	return s
}

func yes(q string) bool {
	a := strings.ToLower(prompt(q+" (y/N)", ""))
	return a == "y" || a == "yes"
}

func readSecret(q string) string {
	fmt.Print("  " + q + ": ")
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, _ := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		return string(b)
	}
	s, _ := stdin.ReadString('\n')
	return strings.TrimSpace(s)
}

func setPassword(c *PanelConfig, pass string) {
	h, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	c.PassHash = string(h)
}

// initDefaults gives a fresh install working settings without questions:
// two random free ports (panel, subscriptions), two secret paths and a
// random login.
func initDefaults(dir string, verbose bool) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	c := LoadPanelConfig(dir)
	if c.User != "" && c.PassHash != "" && c.Port != 0 && c.SubPath != "" {
		if verbose {
			fmt.Println("  Existing settings kept.")
			printInfo(dir)
		}
		return
	}
	if c.Port == 0 {
		c.Port = freePort(20000, 60000, nil)
	}
	if c.SubPort == 0 {
		c.SubPort = freePort(20000, 60000, map[int]bool{c.Port: true})
	}
	if c.BasePath == "" || c.BasePath == "/" {
		c.BasePath = "/" + randHex(8) + "/"
	}
	if c.SubPath == "" {
		c.SubPath = "/" + randHex(5) + "/"
	}
	pass := ""
	if c.User == "" || c.PassHash == "" {
		pass = randWord(14)
		c.User = "u" + strings.ToLower(randWord(6))
		setPassword(&c, pass)
		c.InitPass = pass
	}
	if c.PublicHost == "" {
		c.PublicHost = lookupOwnIP()
	}
	if err := SavePanelConfig(dir, c); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if verbose {
		printInfo(dir)
	}
}

func printInfo(dir string) {
	a, err := NewApp(dir)
	if err != nil {
		fmt.Println(err)
		return
	}
	c := a.cfg
	fmt.Println()
	fmt.Println("  SubMaster " + version)
	fmt.Println("  ─────────────────────────────────────────")
	fmt.Println("  Panel:          " + a.panelURL())
	fmt.Println("  Username:       " + c.User)
	if c.InitPass != "" {
		fmt.Println("  Password:       " + c.InitPass)
	} else {
		fmt.Println("  Password:       (your own; change it in the menu)")
	}
	fmt.Println("  Subscriptions:  " + a.subBase(a.store.Get()) + "<token>")
	fmt.Println("  ─────────────────────────────────────────")
}

const (
	cReset = "\033[0m"
	cBold  = "\033[1m"
	cDim   = "\033[2m"
	cCyan  = "\033[36m"
	cGreen = "\033[32m"
	cRed   = "\033[31m"
	cYel   = "\033[33m"
)

func bold(s string) string { return cBold + s + cReset }
func dim(s string) string  { return cDim + s + cReset }
func clearScreen()         { fmt.Print("\033[H\033[2J") }

func dot(ok bool, label string) string {
	if ok {
		return cGreen + "● " + label + cReset
	}
	return cRed + "● " + label + cReset
}

func restartPanel() {
	if _, err := exec.LookPath("systemctl"); err == nil {
		svc("restart", "submaster")
		fmt.Println("  SubMaster restarted.")
	}
}

func saveAndRestart(dir string, c PanelConfig) {
	if err := SavePanelConfig(dir, c); err != nil {
		fmt.Println("  Save failed:", err)
		return
	}
	fmt.Println("  Saved.")
	restartPanel()
}

var menuItems = []string{
	"Show panel URL / login",
	"Change username / password",
	"Change panel port",
	"Change panel secret path",
	"Change subscription port / path",
	"SSL certificate",
	"Server address used in links",
	"Update SubMaster",
	"Restart SubMaster",
	"Status / logs",
	"Uninstall SubMaster",
}

func drawMenu(dir string) {
	clearScreen()
	a, _ := NewApp(dir)
	c := a.cfg
	st := a.store.Get()
	panel := svc("is-active", "submaster")
	ssl := cYel + "off" + cReset
	if c.CertFile != "" {
		ssl = c.Domain
		if exp, _, err := certExpiry(c.CertFile); err == nil {
			ssl += dim("  until " + exp.Format("2006-01-02"))
		}
	}
	line := dim("  ─────────────────────────────────────────────────")
	fmt.Println()
	fmt.Println("  " + cCyan + cBold + "✦ SubMaster" + cReset + dim("  v"+version+"   many subscriptions → one link"))
	fmt.Println(line)
	row := func(k, v string) { fmt.Printf("  %s%-8s%s %s\n", cDim, k, cReset, v) }
	row("Panel", a.panelURL()+"  "+dot(panel == "active", orDefault(panel, "?")))
	row("Subs", a.subBase(st)+"…")
	row("User", c.User)
	row("SSL", ssl)
	row("Data", fmt.Sprintf("%d sources, %d users", len(st.Sources), len(st.Users)))
	fmt.Println(line)
	for i, it := range menuItems {
		fmt.Printf("  %2d  %s\n", i+1, it)
	}
	fmt.Printf("  %2d  %s\n", 0, "Exit")
	fmt.Println()
}

func validPort(p, other int) error {
	if p < 1 || p > 65535 {
		return errors.New("invalid port")
	}
	if p == other {
		return nil
	}
	if !portFree(p) {
		return fmt.Errorf("port %d is in use", p)
	}
	return nil
}

func runMenu(dir string) {
	if os.Geteuid() != 0 && os.Getenv("SUBMASTER_DIR") == "" {
		fmt.Println("Run as root.")
		return
	}
	initDefaults(dir, false)
	for {
		drawMenu(dir)
		choice := prompt(bold("›")+" Choose", "")
		fmt.Println()
		c := LoadPanelConfig(dir)
		switch choice {
		case "1":
			printInfo(dir)
		case "2":
			c.User = prompt("Username", c.User)
			p := readSecret("New password (empty = keep, min 8 chars)")
			if p != "" {
				if len(p) < 8 || readSecret("Repeat password") != p {
					fmt.Println("  Too short or not matching. Password not changed.")
				} else {
					setPassword(&c, p)
					c.InitPass = ""
				}
			}
			saveAndRestart(dir, c)
		case "3":
			sug := freePort(20000, 60000, map[int]bool{c.SubPort: true})
			p := atoi(prompt(fmt.Sprintf("New panel port (current %d)", c.Port), strconv.Itoa(sug)))
			if err := validPort(p, c.Port); err != nil {
				fmt.Println("  " + err.Error() + ". Nothing changed.")
				break
			}
			if p == c.SubPort {
				fmt.Println("  Panel and subscriptions now share one port (different paths).")
			}
			c.Port = p
			saveAndRestart(dir, c)
		case "4":
			np := normBase(prompt("Panel secret path", "/"+randHex(8)+"/"))
			if np == "/" || np == c.SubPath {
				fmt.Println("  The panel path must be secret and differ from the subscription path. Nothing changed.")
				break
			}
			c.BasePath = np
			saveAndRestart(dir, c)
		case "5":
			fmt.Println("  Subscription links look like  " + "http(s)://host:PORT/PATH/<token>")
			fmt.Println("  " + dim("Changing them breaks the links your users already have."))
			p := atoi(prompt(fmt.Sprintf("Subscription port (current %d; same as the panel = shared)", c.SubPort), strconv.Itoa(c.SubPort)))
			if p != c.Port {
				if err := validPort(p, c.SubPort); err != nil {
					fmt.Println("  " + err.Error() + ". Nothing changed.")
					break
				}
			}
			sp := normBase(prompt("Subscription path", c.SubPath))
			if sp == "/" || sp == c.BasePath || strings.HasPrefix(c.BasePath, sp) || strings.HasPrefix(sp, c.BasePath) {
				fmt.Println("  The subscription path must not be / and must not overlap the panel path. Nothing changed.")
				break
			}
			c.SubPort, c.SubPath = p, sp
			saveAndRestart(dir, c)
		case "6":
			sslMenu(dir, c)
		case "7":
			fmt.Println("  Address in the panel and subscription links when SSL is off (IPv4 or a domain).")
			fmt.Println("  " + dim("Per-link address for subscriptions can also be set in the web panel → Settings."))
			c.PublicHost = prompt("Address", orDefault(c.PublicHost, lookupOwnIP()))
			saveAndRestart(dir, c)
		case "8":
			if err := selfUpdate(); err != nil {
				fmt.Println("  Update failed:", err)
			} else {
				fmt.Println("  Updated. Run `submaster` again to open the new menu.")
				return
			}
		case "9":
			restartPanel()
		case "10":
			fmt.Println("  submaster: " + svc("is-active", "submaster"))
			cmd := exec.Command("journalctl", "-u", "submaster", "-n", "30", "--no-pager")
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			_ = cmd.Run()
		case "11":
			uninstall(dir)
			return
		case "0", "q", "exit":
			clearScreen()
			return
		default:
			continue
		}
		fmt.Print("\n  " + dim("Press Enter to go back…"))
		_, _ = stdin.ReadString('\n')
	}
}

func sslMenu(dir string, c PanelConfig) {
	found := FindCerts(dir)
	fmt.Println("  SSL for the panel and the subscription links (never self-signed)")
	fmt.Println("   1) New Let's Encrypt certificate (domain must point here; whatever holds port 80 is stopped for seconds and always started again; SSH is never stopped)")
	fmt.Println("   2) Use a certificate already on this server (certbot, acme.sh, …)")
	fmt.Println("   3) Enter certificate and key paths")
	fmt.Println("   4) Turn SSL off")
	fmt.Println("   0) Back")
	switch prompt("Choose", "") {
	case "1":
		dom := strings.ToLower(prompt("Domain", c.Domain))
		if dom == "" {
			return
		}
		email := prompt("Email for Let's Encrypt notices (optional)", c.AcmeEmail)
		cf, kf, method, err := ObtainCertMethod(dir, dom, email, func(f string, a ...any) { fmt.Printf("  "+f+"\n", a...) })
		if err != nil {
			fmt.Println("  Could not get a certificate:", err)
			return
		}
		c.Domain, c.AcmeEmail, c.CertFile, c.KeyFile, c.Managed, c.AcmeMethod = dom, email, cf, kf, true, method
		fmt.Println("  Done. SubMaster renews it automatically.")
	case "2":
		if len(found) == 0 {
			fmt.Println("  No certificates found (certbot, acme.sh, " + dir + "/certs).")
			return
		}
		for i, f := range found {
			fmt.Printf("   %2d) %-30s %s, expires %s\n", i+1, f.Domain, f.Source, f.Expires.Format("2006-01-02"))
		}
		i := atoi(prompt("Which one", "1")) - 1
		if i < 0 || i >= len(found) {
			fmt.Println("  Invalid choice.")
			return
		}
		f := found[i]
		c.Domain, c.CertFile, c.KeyFile, c.Managed = f.Domain, f.CertFile, f.KeyFile, f.Source == "submaster"
	case "3":
		cf := prompt("Certificate (fullchain) path", "")
		kf := prompt("Private key path", "")
		exp, names, err := certExpiry(cf)
		if err != nil {
			fmt.Println("  Not a valid certificate:", err)
			return
		}
		if _, err := os.Stat(kf); err != nil {
			fmt.Println("  Key not found:", err)
			return
		}
		dom := ""
		if len(names) > 0 {
			dom = names[0]
		}
		c.Domain = strings.ToLower(prompt("Domain", dom))
		c.CertFile, c.KeyFile, c.Managed = cf, kf, false
		fmt.Println("  Expires", exp.Format("2006-01-02"))
	case "4":
		c.CertFile, c.KeyFile, c.Managed = "", "", false
	default:
		return
	}
	saveAndRestart(dir, c)
}

// selfUpdate downloads the latest release, checks its SHA256 and swaps the binary.
func selfUpdate() error {
	name := "submaster-linux-" + runtime.GOARCH
	base := "https://github.com/" + repo + "/releases/latest/download/"
	get := func(u string) ([]byte, error) {
		c := &http.Client{Timeout: 3 * time.Minute}
		resp, err := c.Get(u)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("%s: %s", u, resp.Status)
		}
		return io.ReadAll(resp.Body)
	}
	fmt.Println("  Downloading", name, "…")
	bin, err := get(base + name)
	if err != nil {
		return err
	}
	sums, err := get(base + "SHA256SUMS")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(bin)
	if !strings.Contains(string(sums), hex.EncodeToString(sum[:])+"  "+name) {
		return errors.New("checksum mismatch, update cancelled")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	if err := writeAtomic(exe, bin, 0o755); err != nil {
		return err
	}
	out, _ := run(5*time.Second, exe, "version")
	fmt.Println("  Installed:", out)
	restartPanel()
	return nil
}

func uninstall(dir string) {
	fmt.Println("  This removes SubMaster (submaster.service and /usr/local/bin/submaster).")
	fmt.Println("  Upstream panels are not touched.")
	if !yes("Uninstall SubMaster?") {
		return
	}
	svc("disable", "--now", "submaster")
	os.Remove("/etc/systemd/system/submaster.service")
	svc("daemon-reload")
	if yes("Also delete all data (" + dir + ": login, sources, users, certificates)?") {
		os.RemoveAll(dir)
	}
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe)
	}
	fmt.Println("  SubMaster removed.")
}
