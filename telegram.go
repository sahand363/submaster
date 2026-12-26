package main

// Telegram bot (v0.6.0), inside SubMaster. Two ways to reach Telegram:
//
//	direct  SubMaster calls api.telegram.org itself (optionally through a
//	        proxy, or another Bot API address such as a Cloudflare Worker)
//	relay   a small helper on a foreign server ("submaster-relay", see
//	        relay.go and relay.sh) connects OUT to SubMaster like a node,
//	        makes the Bot API calls SubMaster hands it and sends back the
//	        answers. Nothing listens on the foreign server; the traffic
//	        between the two is sealed (nodeproto.go).
//
// The bot answers only the admins listed in the settings (Telegram user
// ids). It lists and finds users, makes users on the nodes, renews them,
// adds traffic, pauses, resets, gives the link and QR, and shows the nodes.
// It also tells the admins when a node goes offline or comes back, and when
// a user runs out of traffic or time. Everyone else gets the shop when it is
// on (v0.7.0, shop.go).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
)

type TgSettings struct {
	Mode     string  `json:"mode,omitempty"` // "" off, "direct", "relay"
	Token    string  `json:"token,omitempty"`
	Admins   []int64 `json:"admins,omitempty"`
	Proxy    string  `json:"proxy,omitempty"`   // direct: socks5:// or http:// proxy
	APIBase  string  `json:"apiBase,omitempty"` // direct: another Bot API address
	Lang     string  `json:"lang,omitempty"`    // "fa" (default) or "en"
	RelayID  string  `json:"relayID,omitempty"`
	RelayKey string  `json:"relayKey,omitempty"`
	Alerts   bool    `json:"alerts"` // node offline/online, users out of traffic/time
	// backup to the admins (v0.7.0, shop.go)
	NoBackup    bool  `json:"noBackup,omitempty"`
	BackupHours int   `json:"backupHours,omitempty"` // 0 = 24
	LastBackup  int64 `json:"lastBackup,omitempty"`
}

const tgDefaultAPI = "https://api.telegram.org"

type tgStatus struct {
	OK      bool   `json:"ok"`
	Bot     string `json:"bot,omitempty"` // @username
	LastOK  int64  `json:"lastOK,omitempty"`
	LastErr string `json:"lastErr,omitempty"`
	ErrAt   int64  `json:"errAt,omitempty"`
}

type tgBot struct {
	mu     sync.Mutex
	st     tgStatus
	kick   chan struct{}
	offset int64
	alert  map[string]bool  // alerts already sent ("node:<id>:off", "user:<id>:traffic" …)
	ask    map[int64]string // chat -> what the next text message answers
	kb     map[int64]bool   // chats that got the keyboard since the start (v0.7.2)
}

func newTgBot() *tgBot {
	return &tgBot{kick: make(chan struct{}, 1), alert: map[string]bool{}, ask: map[int64]string{}}
}

func (b *tgBot) status() tgStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.st
}

func (b *tgBot) set(f func(*tgStatus)) {
	b.mu.Lock()
	f(&b.st)
	b.mu.Unlock()
}

// ---------- Bot API ----------

type tgFile struct {
	Key, Name string
	Data      []byte
}

// tgCall makes one Bot API call the configured way and returns "result".
func (a *App) tgCall(method string, params any, file *tgFile, timeout int) (json.RawMessage, error) {
	cfg := a.store.Get().Telegram
	if cfg.Token == "" {
		return nil, errors.New("no bot token")
	}
	pj, _ := json.Marshal(params)
	var raw []byte
	switch cfg.Mode {
	case "direct":
		var err error
		raw, err = tgHTTP(cfg.APIBase, cfg.Proxy, cfg.Token, &TgReq{Method: method, Params: pj, Timeout: timeout, File: fileData(file), FileKey: fileKey(file), FileName: fileName(file)})
		if err != nil {
			return nil, err
		}
	case "relay":
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+30)*time.Second)
		defer cancel()
		req := &TgReq{Token: cfg.Token, Method: method, Params: pj, Timeout: timeout, File: fileData(file), FileKey: fileKey(file), FileName: fileName(file)}
		res, err := a.relay.call(ctx, cfg.RelayID, NodeCmd{Op: "tg", Email: "", TG: req})
		if err != nil {
			if rs := a.relay.snapshot(cfg.RelayID); !rs.online(nowUnix()) {
				return nil, errors.New("the relay is not connected")
			}
			return nil, err
		}
		raw = res.Data
	default:
		return nil, errors.New("the bot is off")
	}
	var out struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, errors.New("Telegram gave a bad answer")
	}
	if !out.OK {
		return nil, errors.New("Telegram: " + out.Description)
	}
	return out.Result, nil
}

func fileData(f *tgFile) []byte {
	if f == nil {
		return nil
	}
	return f.Data
}
func fileKey(f *tgFile) string {
	if f == nil {
		return ""
	}
	return f.Key
}
func fileName(f *tgFile) string {
	if f == nil {
		return ""
	}
	return f.Name
}

// tgHTTP does the HTTP part of a Bot API call (SubMaster direct, and the
// relay). It returns Telegram's JSON answer as it came.
func tgHTTP(base, proxy, token string, req *TgReq) ([]byte, error) {
	if base == "" {
		base = tgDefaultAPI
	}
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 15 * time.Second}
	if proxy != "" {
		u, err := url.Parse(proxy)
		if err != nil {
			return nil, errors.New("bad proxy address")
		}
		tr.Proxy = http.ProxyURL(u)
	}
	c := &http.Client{Transport: tr, Timeout: time.Duration(req.Timeout+20) * time.Second}
	u := strings.TrimRight(base, "/") + "/bot" + token + "/" + req.Method
	var body io.Reader
	ctype := "application/json"
	if req.File != nil {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		var params map[string]any
		_ = json.Unmarshal(req.Params, &params)
		for k, v := range params {
			switch x := v.(type) {
			case string:
				_ = mw.WriteField(k, x)
			default:
				j, _ := json.Marshal(x)
				_ = mw.WriteField(k, string(j))
			}
		}
		fw, _ := mw.CreateFormFile(req.FileKey, req.FileName)
		_, _ = fw.Write(req.File)
		_ = mw.Close()
		body, ctype = &buf, mw.FormDataContentType()
	} else {
		p := req.Params
		if len(p) == 0 || string(p) == "null" {
			p = []byte("{}")
		}
		body = bytes.NewReader(p)
	}
	hr, err := http.NewRequest(http.MethodPost, u, body)
	if err != nil {
		return nil, err
	}
	hr.Header.Set("Content-Type", ctype)
	resp, err := c.Do(hr)
	if err != nil {
		return nil, errors.New(strings.ReplaceAll(err.Error(), token, "<token>"))
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// ---------- relay hub ----------

func (a *App) handleRelayPoll(w http.ResponseWriter, r *http.Request) {
	if !a.bot.status().OK { // the relay is (back) here: try the bot again now
		select {
		case a.bot.kick <- struct{}{}:
		default:
		}
	}
	a.servePoll(w, r, a.relay, func(id string) (string, bool) {
		t := a.store.Get().Telegram
		if t.RelayID == "" || id != t.RelayID {
			return "", false
		}
		return t.RelayKey, true
	}, false)
}

func (a *App) relayCode(st *State) string {
	t := st.Telegram
	if t.RelayID == "" {
		return ""
	}
	return NodeCode{URL: a.subBase(st) + "_tg/poll", ID: t.RelayID, Key: t.RelayKey}.String()
}

// ---------- bot loop ----------

func (a *App) tgLoop() {
	backoff := 5 * time.Second
	for {
		cfg := a.store.Get().Telegram
		if cfg.Mode == "" || cfg.Token == "" {
			a.bot.set(func(s *tgStatus) { s.OK = false })
			<-a.bot.kick
			continue
		}
		if a.bot.status().Bot == "" {
			if me, err := a.tgCall("getMe", map[string]any{}, nil, 0); err == nil {
				var u struct {
					Username string `json:"username"`
				}
				_ = json.Unmarshal(me, &u)
				a.bot.set(func(s *tgStatus) { s.Bot = "@" + u.Username })
				go a.tgSetCommands()
			}
		}
		a.bot.mu.Lock()
		off := a.bot.offset
		a.bot.mu.Unlock()
		res, err := a.tgCall("getUpdates", map[string]any{"offset": off, "timeout": 20, "allowed_updates": []string{"message", "callback_query"}}, nil, 20)
		if err != nil {
			a.bot.set(func(s *tgStatus) { s.OK, s.LastErr, s.ErrAt = false, err.Error(), nowUnix() })
			select {
			case <-a.bot.kick:
			case <-time.After(backoff):
			}
			if backoff < time.Minute {
				backoff *= 2
			}
			continue
		}
		backoff = 5 * time.Second
		a.bot.set(func(s *tgStatus) { s.OK, s.LastOK, s.LastErr = true, nowUnix(), "" })
		var ups []tgUpdate
		_ = json.Unmarshal(res, &ups)
		for _, u := range ups {
			a.bot.mu.Lock()
			if u.ID >= a.bot.offset {
				a.bot.offset = u.ID + 1
			}
			a.bot.mu.Unlock()
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("telegram: %v", r)
					}
				}()
				a.tgHandle(u)
			}()
		}
	}
}

func (a *App) tgKick() {
	a.bot.set(func(s *tgStatus) { s.Bot = "" })
	select {
	case a.bot.kick <- struct{}{}:
	default:
	}
}

type tgUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}
type tgChat struct {
	ID int64 `json:"id"`
}
type tgMessage struct {
	ID   int64  `json:"message_id"`
	From tgUser `json:"from"`
	Chat tgChat `json:"chat"`
	Text string `json:"text"`
	// a receipt (v0.7.0)
	Caption string `json:"caption"`
	Photo   []struct {
		FileID string `json:"file_id"`
	} `json:"photo"`
	Document *struct {
		FileID string `json:"file_id"`
	} `json:"document"`
}
type tgUpdate struct {
	ID       int64      `json:"update_id"`
	Message  *tgMessage `json:"message"`
	Callback *struct {
		ID      string     `json:"id"`
		From    tgUser     `json:"from"`
		Message *tgMessage `json:"message"`
		Data    string     `json:"data"`
	} `json:"callback_query"`
}

type kb [][]map[string]string

func btn(text, data string) map[string]string {
	return map[string]string{"text": text, "callback_data": data}
}

func (a *App) tgAdmin(id int64) bool {
	for _, x := range a.store.Get().Telegram.Admins {
		if x == id {
			return true
		}
	}
	return false
}

func (a *App) tgSend(chat int64, text string, k kb) {
	p := map[string]any{"chat_id": chat, "text": text, "disable_web_page_preview": true}
	if k != nil {
		p["reply_markup"] = map[string]any{"inline_keyboard": k}
	}
	if _, err := a.tgCall("sendMessage", p, nil, 0); err != nil {
		log.Printf("telegram send: %v", err)
	}
}

// tgEdit replaces a message (menus move in place); falls back to a new one.
func (a *App) tgEdit(chat, msg int64, text string, k kb) {
	p := map[string]any{"chat_id": chat, "message_id": msg, "text": text, "disable_web_page_preview": true}
	if k != nil {
		p["reply_markup"] = map[string]any{"inline_keyboard": k}
	}
	if _, err := a.tgCall("editMessageText", p, nil, 0); err != nil && !strings.Contains(err.Error(), "not modified") {
		a.tgSend(chat, text, k)
	}
}

func (a *App) tgHandle(u tgUpdate) {
	if c := u.Callback; c != nil {
		_, _ = a.tgCall("answerCallbackQuery", map[string]any{"callback_query_id": c.ID}, nil, 0)
		if c.Message == nil {
			return
		}
		if strings.HasPrefix(c.Data, "c") { // the shop
			a.shopButton(c.From, c.Message.Chat.ID, c.Message.ID, c.Data)
			return
		}
		if !a.tgAdmin(c.From.ID) {
			return
		}
		a.tgButton(c.Message.Chat.ID, c.Message.ID, c.Data, c.From.ID)
		return
	}
	m := u.Message
	if m == nil {
		return
	}
	if m.Chat.ID != m.From.ID { // groups and channels: not answered
		return
	}
	if !a.tgAdmin(m.From.ID) {
		if a.store.Get().Shop.On {
			a.shopMessage(m)
			return
		}
		a.tgSend(m.Chat.ID, a.tr("notAdmin")+"\n"+strconv.FormatInt(m.From.ID, 10), nil)
		return
	}
	if len(m.Photo) > 0 || m.Document != nil { // an admin trying the shop
		a.shopMessage(m)
		return
	}
	text := strings.TrimSpace(m.Text)
	if lc := strings.ToLower(strings.Split(strings.Fields(text + " x")[0], "@")[0]); lc != "/start" && lc != "/menu" && a.tgNeedKeys(m.Chat.ID) {
		a.tgSendKeys(m.Chat.ID, "⌨️ "+a.tr("keysReady"), a.adminKeys())
	}
	if data := map[string]string{"/users": "ul:0", "/nodes": "nl", "/buy": "cm"}[strings.ToLower(strings.Split(text, "@")[0])]; data != "" {
		a.tgDispatchKey(m, data)
		return
	}
	if data := a.tgKeyAdmin(text); data != "" { // a button of the keyboard under the chat
		a.tgDispatchKey(m, data)
		return
	}
	a.bot.mu.Lock()
	ask := a.bot.ask[m.Chat.ID]
	delete(a.bot.ask, m.Chat.ID)
	a.bot.mu.Unlock()
	cmd, arg, _ := strings.Cut(text, " ")
	cmd = strings.ToLower(strings.Split(cmd, "@")[0])
	switch {
	case cmd == "/start" || cmd == "/menu":
		a.tgSendKeys(m.Chat.ID, "👋 SubMaster", a.adminKeys())
		a.tgSend(m.Chat.ID, a.tgMenuText(), a.tgMenuKB())
	case cmd == "/new":
		a.tgNewUser(m.Chat.ID, arg)
	case cmd == "/shop":
		a.shopMessage(m)
	case cmd == "/orders":
		a.tgOrders(m.Chat.ID, 0)
	case cmd == "/backup":
		if err := a.tgSendBackup([]int64{m.Chat.ID}); err != nil {
			a.tgSend(m.Chat.ID, "⚠️ "+err.Error(), nil)
		}
	case cmd == "/find":
		a.tgUserList(m.Chat.ID, 0, 0, strings.TrimSpace(arg))
	case ask == "new" && !strings.HasPrefix(text, "/"):
		a.tgNewUser(m.Chat.ID, text)
	case ask == "find" && !strings.HasPrefix(text, "/"):
		a.tgUserList(m.Chat.ID, 0, 0, text)
	default:
		a.tgSend(m.Chat.ID, a.tgMenuText(), a.tgMenuKB())
	}
}

func (a *App) tgMenuText() string {
	st := a.store.Get()
	on := 0
	now := nowUnix()
	for _, n := range st.Nodes {
		if snap := a.nodes.snapshot(n.ID); snap.online(now) {
			on++
		}
	}
	active := 0
	for _, u := range st.Users {
		if u.Enabled && (!u.hasNodes() || u.nodeState(now) == "") {
			active++
		}
	}
	return fmt.Sprintf("SubMaster %s\n%s: %d (%s %d)\n%s: %d/%d %s", version,
		a.tr("users"), len(st.Users), a.tr("active"), active, a.tr("nodes"), on, len(st.Nodes), a.tr("online"))
}

func (a *App) tgMenuKB() kb {
	k := kb{
		{btn("👥 "+a.tr("users"), "ul:0"), btn("🖥 "+a.tr("nodes"), "nl")},
		{btn("➕ "+a.tr("newUser"), "nu"), btn("🔎 "+a.tr("find"), "fd")},
	}
	st := a.store.Get()
	if st.Shop.On || len(st.Shop.pending()) > 0 {
		k = append(k, []map[string]string{btn(fmt.Sprintf("🧾 %s (%d)", a.tr("orders"), len(st.Shop.pending())), "ol"), btn("🛒 "+a.tr("buy"), "cm")})
	}
	k = append(k, []map[string]string{btn("💾 Backup", "bk")})
	return k
}

func (a *App) tgButton(chat, msg int64, data string, by int64) {
	kind, rest, _ := strings.Cut(data, ":")
	switch kind {
	case "m":
		a.tgEdit(chat, msg, a.tgMenuText(), a.tgMenuKB())
	case "ul":
		p, _ := strconv.Atoi(rest)
		a.tgUserList(chat, msg, p, "")
	case "nl":
		a.tgNodes(chat, msg)
	case "nu":
		a.bot.mu.Lock()
		a.bot.ask[chat] = "new"
		a.bot.mu.Unlock()
		a.tgSend(chat, a.tr("newHow"), nil)
	case "fd":
		a.bot.mu.Lock()
		a.bot.ask[chat] = "find"
		a.bot.mu.Unlock()
		a.tgSend(chat, a.tr("findHow"), nil)
	case "u":
		a.tgUserCard(chat, msg, rest, "")
	case "ua":
		act, id, _ := strings.Cut(rest, ":")
		a.tgUserAct(chat, msg, id, act)
	case "ql":
		a.tgSendLink(chat, rest)
	case "ol":
		a.tgOrders(chat, msg)
	case "o":
		a.tgOrderShow(chat, rest)
	case "oa":
		a.tgOrderAct(chat, msg, rest, by)
	case "bk":
		if err := a.tgSendBackup([]int64{chat}); err != nil {
			a.tgSend(chat, "⚠️ "+err.Error(), nil)
		}
	}
}

const tgPage = 8

func (a *App) tgUserList(chat, msg int64, page int, q string) {
	st := a.store.Get()
	users := []*User{}
	ql := strings.ToLower(q)
	for _, u := range st.Users {
		if ql == "" || strings.Contains(strings.ToLower(u.Name+" "+u.Note), ql) {
			users = append(users, u)
		}
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Created > users[j].Created })
	if page*tgPage >= len(users) {
		page = 0
	}
	k := kb{}
	now := nowUnix()
	end := page*tgPage + tgPage
	if end > len(users) {
		end = len(users)
	}
	for _, u := range users[page*tgPage : end] {
		k = append(k, []map[string]string{btn(a.stateIcon(u, now)+" "+u.Name, "u:"+u.ID)})
	}
	nav := []map[string]string{}
	if page > 0 {
		nav = append(nav, btn("«", "ul:"+strconv.Itoa(page-1)))
	}
	nav = append(nav, btn("🏠", "m"))
	if end < len(users) {
		nav = append(nav, btn("»", "ul:"+strconv.Itoa(page+1)))
	}
	k = append(k, nav)
	text := fmt.Sprintf("%s (%d)", a.tr("users"), len(users))
	if len(users) == 0 {
		text = a.tr("noUsers")
	}
	if msg == 0 {
		a.tgSend(chat, text, k)
	} else {
		a.tgEdit(chat, msg, text, k)
	}
}

func (a *App) stateIcon(u *User, now int64) string {
	switch {
	case !u.Enabled:
		return "⏸"
	case u.hasNodes() && u.nodeState(now) != "":
		return "⛔"
	}
	return "🟢"
}

func gbText(b int64) string {
	return strconv.FormatFloat(float64(b)/float64(gib), 'f', 2, 64) + " GB"
}

func (a *App) tgUserText(st *State, u *User) string {
	now := nowUnix()
	lines := []string{"👤 " + u.Name}
	if u.Note != "" {
		lines = append(lines, u.Note)
	}
	state := a.tr("active")
	switch u.nodeState(now) {
	case "off":
		state = a.tr("paused")
	case "expired":
		state = a.tr("expired")
	case "traffic":
		state = a.tr("noTraffic")
	}
	if !u.hasNodes() && !u.Enabled {
		state = a.tr("paused")
	}
	lines = append(lines, a.tr("state")+": "+state)
	if u.hasNodes() {
		up, down := u.nodeUsage()
		lim := "∞"
		if u.Limit > 0 {
			lim = gbText(u.Limit)
		}
		lines = append(lines, a.tr("used")+": "+gbText(up+down)+" / "+lim)
		exp := "∞"
		if u.Expiry > 0 {
			d := (u.Expiry - now) / 86400
			exp = time.Unix(u.Expiry, 0).Format("2006-01-02") + fmt.Sprintf(" (%d %s)", d, a.tr("days"))
		}
		lines = append(lines, a.tr("expires")+": "+exp)
	}
	cfgs, _ := a.BuildUser(st, u, nil)
	lines = append(lines, fmt.Sprintf("%s: %d", a.tr("configs"), len(cfgs)))
	if u.LastSeen > 0 {
		lines = append(lines, a.tr("lastSeen")+": "+time.Unix(u.LastSeen, 0).Format("2006-01-02 15:04"))
	}
	lines = append(lines, "", a.subBase(st)+u.Token)
	return strings.Join(lines, "\n")
}

func (a *App) tgUserCard(chat, msg int64, id, note string) {
	st := a.store.Get()
	u := st.User(id)
	if u == nil {
		a.tgEdit(chat, msg, a.tr("gone"), kb{{btn("🏠", "m")}})
		return
	}
	text := a.tgUserText(st, u)
	if note != "" {
		text = note + "\n\n" + text
	}
	pause := btn("⏸ "+a.tr("pause"), "ua:off:"+id)
	if !u.Enabled {
		pause = btn("▶️ "+a.tr("resume"), "ua:on:"+id)
	}
	k := kb{
		{btn("🔗 "+a.tr("linkQR"), "ql:"+id)},
		{btn("+30 "+a.tr("days"), "ua:d30:"+id), btn("+10 GB", "ua:g10:"+id), btn("+50 GB", "ua:g50:"+id)},
		{pause, btn("♻️ "+a.tr("resetUse"), "ua:rs:"+id)},
		{btn("🔑 "+a.tr("newLink"), "ua:tk:"+id), btn("🗑 "+a.tr("delete"), "ua:del:"+id)},
		{btn("« "+a.tr("users"), "ul:0"), btn("🏠", "m")},
	}
	if msg == 0 {
		a.tgSend(chat, text, k)
	} else {
		a.tgEdit(chat, msg, text, k)
	}
}

func (a *App) tgUserAct(chat, msg int64, id, act string) {
	if act == "del" {
		u := a.store.Get().User(id)
		if u == nil {
			return
		}
		a.tgEdit(chat, msg, a.tr("delAsk")+" "+u.Name+"?", kb{{btn("🗑 "+a.tr("delete"), "ua:delok:"+id), btn("« "+a.tr("back"), "u:"+id)}})
		return
	}
	note := "✅"
	err := a.store.Update(func(s *State) error {
		u := s.User(id)
		if u == nil {
			return errUserGone // a.tr inside Update would lock the store again
		}
		now := nowUnix()
		switch act {
		case "d30":
			base := u.Expiry
			if base < now {
				base = now
			}
			u.Expiry = base + 30*86400
		case "g10", "g50":
			add := int64(10) * gib
			if act == "g50" {
				add = 50 * gib
			}
			if u.Limit > 0 {
				u.Limit += add
			}
		case "off":
			u.Enabled = false
		case "on":
			u.Enabled = true
		case "rs":
			up, down := u.nodeUsage()
			u.AdjUp -= up
			u.AdjDown -= down
		case "tk":
			u.Token = newToken()
		case "delok":
			out := s.Users[:0]
			for _, x := range s.Users {
				if x.ID != id {
					out = append(out, x)
				}
			}
			s.Users = out
		}
		return nil
	})
	if err == errUserGone {
		err = errors.New(a.tr("gone"))
	}
	if err != nil {
		note = "⚠️ " + err.Error()
	}
	a.nodeUsersKick()
	if act == "delok" {
		a.tgEdit(chat, msg, "🗑 ✅", kb{{btn("« "+a.tr("users"), "ul:0"), btn("🏠", "m")}})
		return
	}
	a.tgUserCard(chat, msg, id, note)
}

func (a *App) tgSendLink(chat int64, id string) {
	st := a.store.Get()
	u := st.User(id)
	if u == nil {
		return
	}
	link := a.subBase(st) + u.Token
	png, err := qrcode.Encode(link, qrcode.Medium, 512)
	if err != nil {
		a.tgSend(chat, link, nil)
		return
	}
	if _, err := a.tgCall("sendPhoto", map[string]any{"chat_id": chat, "caption": u.Name + "\n" + link}, &tgFile{Key: "photo", Name: "qr.png", Data: png}, 0); err != nil {
		a.tgSend(chat, link, nil)
	}
}

// tgNewUser: "name GB days" makes a user on every inbound every node shares
// (no nodes: every selected config of the sources).
func (a *App) tgNewUser(chat int64, arg string) {
	f := strings.Fields(asciiDigits(arg))
	if len(f) < 1 {
		a.tgSend(chat, a.tr("newHow"), nil)
		return
	}
	name := f[0]
	gb, days := 0.0, 0.0
	if len(f) > 1 {
		gb, _ = strconv.ParseFloat(f[1], 64)
	}
	if len(f) > 2 {
		days, _ = strconv.ParseFloat(f[2], 64)
	}
	if gb < 0 || days < 0 {
		a.tgSend(chat, a.tr("newHow"), nil)
		return
	}
	id, err := a.makeUser(name, "", gb, days, nil, 0, false)
	if err != nil {
		a.tgSend(chat, "⚠️ "+err.Error(), nil)
		return
	}
	a.tgUserCard(chat, 0, id, "✅ "+a.tr("made"))
}

// asciiDigits turns Persian/Arabic digits into 0-9.
func asciiDigits(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '۰' && r <= '۹':
			return '0' + (r - '۰')
		case r >= '٠' && r <= '٩':
			return '0' + (r - '٠')
		}
		return r
	}, s)
}

func (a *App) tgNodes(chat, msg int64) {
	st := a.store.Get()
	now := nowUnix()
	lines := []string{"🖥 " + a.tr("nodes")}
	for _, n := range st.Nodes {
		snap := a.nodes.snapshot(n.ID)
		icon := "🔴"
		if snap.online(now) {
			icon = "🟢"
		}
		lines = append(lines, fmt.Sprintf("%s %s %s · %d %s · %d sm-", icon, flagEmoji(n.Flag), n.Name, len(snap.Inbounds), a.tr("inbounds"), len(snap.Clients)))
	}
	if len(st.Nodes) == 0 {
		lines = append(lines, a.tr("noNodes"))
	}
	k := kb{{btn("🔄", "nl"), btn("🏠", "m")}}
	if msg == 0 {
		a.tgSend(chat, strings.Join(lines, "\n"), k)
	} else {
		a.tgEdit(chat, msg, strings.Join(lines, "\n"), k)
	}
}

// ---------- alerts ----------

// tgAlertLoop: every minute, tell the admins about nodes going offline (2
// minutes without a poll) or back, and users running out of traffic or
// time. Each event is told once while SubMaster runs.
func (a *App) tgAlertLoop() {
	first := true
	for {
		time.Sleep(time.Minute)
		st := a.store.Get()
		if !st.Telegram.Alerts || st.Telegram.Mode == "" || !a.bot.status().OK {
			continue
		}
		now := nowUnix()
		msgs := []string{}
		for _, n := range st.Nodes {
			snap := a.nodes.snapshot(n.ID)
			off := snap.LastSeen > 0 && now-snap.LastSeen > 120 || snap.hung
			key := "node:" + n.ID + ":off"
			a.bot.mu.Lock()
			was := a.bot.alert[key]
			a.bot.alert[key] = off
			a.bot.mu.Unlock()
			if off && !was && !first {
				msgs = append(msgs, "🔴 "+n.Name+": "+a.tr("nodeOff"))
			} else if !off && was {
				msgs = append(msgs, "🟢 "+n.Name+": "+a.tr("nodeBack"))
			}
		}
		for _, u := range st.Users {
			if !u.hasNodes() {
				continue
			}
			s := u.nodeState(now)
			up, down := u.nodeUsage()
			ev := ""
			switch {
			case s == "traffic":
				ev = "traffic"
			case s == "expired":
				ev = "expired"
			case s == "" && u.Limit > 0 && up+down >= u.Limit*9/10:
				ev = "90"
			case s == "" && u.Expiry > 0 && u.Expiry-now < 86400:
				ev = "1d"
			}
			if ev == "" {
				continue
			}
			key := "user:" + u.ID + ":" + ev + ":" + strconv.FormatInt(u.Limit+u.Expiry, 10)
			a.bot.mu.Lock()
			seen := a.bot.alert[key]
			a.bot.alert[key] = true
			a.bot.mu.Unlock()
			if !seen && !first {
				msgs = append(msgs, "👤 "+u.Name+": "+a.tr("ev_"+ev))
			}
		}
		first = false
		if len(msgs) == 0 {
			continue
		}
		for _, admin := range st.Telegram.Admins {
			a.tgSend(admin, strings.Join(msgs, "\n"), nil)
		}
	}
}

// ---------- texts ----------

var tgTexts = map[string][2]string{ // en, fa
	"users":      {"Users", "کاربران"},
	"nodes":      {"Nodes", "نودها"},
	"online":     {"online", "آنلاین"},
	"active":     {"active", "فعال"},
	"newUser":    {"New user", "کاربر جدید"},
	"find":       {"Find", "جستجو"},
	"newHow":     {"Send: name GB days\nExample: ali 50 30\n(0 or nothing = unlimited). The user gets every inbound your nodes share.", "بفرستید: نام حجم(گیگ) روز\nمثال: ali 50 30\n(صفر یا خالی = نامحدود). کاربر همه اینباندهای اشتراکی نودها را می‌گیرد."},
	"findHow":    {"Send part of a name or note.", "بخشی از نام یا یادداشت را بفرستید."},
	"noUsers":    {"No users.", "کاربری نیست."},
	"noNodes":    {"No nodes.", "نودی نیست."},
	"gone":       {"This user no longer exists.", "این کاربر دیگر وجود ندارد."},
	"state":      {"State", "وضعیت"},
	"paused":     {"paused", "متوقف"},
	"expired":    {"expired", "منقضی"},
	"noTraffic":  {"traffic used up", "حجم تمام شده"},
	"used":       {"Used", "مصرف"},
	"expires":    {"Expires", "انقضا"},
	"days":       {"days", "روز"},
	"configs":    {"Configs", "کانفیگ"},
	"lastSeen":   {"App updated", "آخرین بروزرسانی اپ"},
	"pause":      {"Pause", "توقف"},
	"resume":     {"Resume", "فعال‌سازی"},
	"linkQR":     {"Link + QR", "لینک و QR"},
	"resetUse":   {"Reset usage", "صفر کردن مصرف"},
	"newLink":    {"New link", "لینک جدید"},
	"delete":     {"Delete", "حذف"},
	"delAsk":     {"Delete", "حذف شود:"},
	"back":       {"Back", "برگشت"},
	"made":       {"User made.", "کاربر ساخته شد."},
	"inbounds":   {"inbounds", "اینباند"},
	"notAdmin":   {"You are not an admin of this bot. Your Telegram id:", "شما مدیر این بات نیستید. آیدی عددی تلگرام شما:"},
	"nodeOff":    {"offline", "آفلاین شد"},
	"nodeBack":   {"back online", "دوباره آنلاین شد"},
	"ev_traffic": {"traffic used up", "حجمش تمام شد"},
	"ev_expired": {"expired", "منقضی شد"},
	"ev_90":      {"used 90% of the traffic", "۹۰٪ حجم را مصرف کرد"},
	"ev_1d":      {"expires within a day", "کمتر از یک روز تا انقضا"},
}

func (a *App) tr(k string) string {
	t, ok := tgTexts[k]
	if !ok {
		return k
	}
	if a.store.Get().Telegram.Lang == "en" {
		return t[0]
	}
	return t[1]
}

// ---------- panel API ----------

func (a *App) apiTelegram(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var in struct {
			Mode      string `json:"mode"`
			Token     string `json:"token"` // "" = keep
			Admins    string `json:"admins"`
			Proxy     string `json:"proxy"`
			APIBase   string `json:"apiBase"`
			Lang      string `json:"lang"`
			Alerts    bool   `json:"alerts"`
			Relay     string `json:"relay"`       // "new" = make a (new) relay code
			Backup    int    `json:"backupHours"` // 0 = off (v0.7.0)
			BackupNow bool   `json:"backupNow"`
			Test      int64  `json:"test"` // send a test message to this id
		}
		if err := readJSON(r, &in); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		if in.Mode != "" && in.Mode != "direct" && in.Mode != "relay" {
			jsonErr(w, 400, "bad mode")
			return
		}
		admins := []int64{}
		for _, f := range strings.FieldsFunc(asciiDigits(in.Admins), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '،' }) {
			n, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64)
			if err != nil {
				jsonErr(w, 400, "admin ids are numbers (Telegram user id)")
				return
			}
			admins = append(admins, n)
		}
		in.Token = strings.TrimSpace(in.Token)
		if in.Token != "" && !strings.Contains(in.Token, ":") {
			jsonErr(w, 400, "the bot token looks like 123456:ABC… (from @BotFather)")
			return
		}
		for _, x := range []string{in.Proxy, in.APIBase} {
			if x != "" {
				if u, err := url.Parse(x); err != nil || u.Host == "" {
					jsonErr(w, 400, "bad address: "+x)
					return
				}
			}
		}
		err := a.store.Update(func(s *State) error {
			t := &s.Telegram
			t.Mode, t.Admins, t.Proxy, t.APIBase, t.Alerts = in.Mode, admins, strings.TrimSpace(in.Proxy), strings.TrimSpace(in.APIBase), in.Alerts
			t.Lang = "fa"
			if in.Lang == "en" {
				t.Lang = "en"
			}
			if in.Token != "" {
				t.Token = in.Token
			}
			if in.Backup < 0 || in.Backup > 24*30 {
				return errors.New("backup: 1 to 720 hours, 0 = off")
			}
			t.NoBackup, t.BackupHours = in.Backup == 0, in.Backup
			if in.Relay == "new" || (t.Mode == "relay" && t.RelayID == "") {
				t.RelayID, t.RelayKey = randHex(6), randHex(24)
			}
			return nil
		})
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		if in.Relay == "new" {
			a.relay.forget(a.store.Get().Telegram.RelayID)
		}
		a.tgKick()
		if in.Test != 0 {
			time.Sleep(time.Second)
			if _, err := a.tgCall("sendMessage", map[string]any{"chat_id": in.Test, "text": "✅ SubMaster"}, nil, 0); err != nil {
				jsonErr(w, 400, err.Error())
				return
			}
		}
		if in.BackupNow {
			t := a.store.Get().Telegram
			if len(t.Admins) == 0 {
				jsonErr(w, 400, "no admin ids")
				return
			}
			if err := a.tgSendBackup(t.Admins); err != nil {
				jsonErr(w, 400, err.Error())
				return
			}
		}
	}
	st := a.store.Get()
	t := st.Telegram
	rs := a.relay.snapshot(t.RelayID)
	tok := ""
	if t.Token != "" {
		if i := strings.Index(t.Token, ":"); i > 0 {
			tok = t.Token[:i] + ":••••"
		}
	}
	code := a.relayCode(st)
	jsonOK(w, map[string]any{
		"mode": t.Mode, "token": tok, "admins": t.Admins, "proxy": t.Proxy, "apiBase": t.APIBase, "lang": orDefault(t.Lang, "fa"), "alerts": t.Alerts,
		"status": a.bot.status(), "relayCode": code, "relayOnline": rs.online(nowUnix()), "relaySeen": rs.LastSeen, "relayIP": rs.IP, "relayErr": rs.LastErr,
		"relayCmd": relayInstallCmd(code), "backupHours": backupHoursOut(t), "lastBackup": t.LastBackup,
	})
}

func relayInstallCmd(code string) string {
	if code == "" {
		return ""
	}
	return "bash <(curl -fsSL https://raw.githubusercontent.com/" + repo + "/main/relay.sh) " + code
}

func backupHoursOut(t TgSettings) int {
	if t.NoBackup {
		return 0
	}
	if t.BackupHours <= 0 {
		return 24
	}
	return t.BackupHours
}

// tgDispatchKey runs a keyboard button or a menu command of an admin.
func (a *App) tgDispatchKey(m *tgMessage, data string) {
	a.bot.mu.Lock()
	delete(a.bot.ask, m.Chat.ID)
	a.bot.mu.Unlock()
	if data == "m" {
		a.tgSend(m.Chat.ID, a.tgMenuText(), a.tgMenuKB())
	} else if strings.HasPrefix(data, "c") {
		a.shopButton(m.From, m.Chat.ID, 0, data)
	} else {
		a.tgButton(m.Chat.ID, 0, data, m.From.ID)
	}
}

// tgNeedKeys: true once per chat after a start, so people who never send
// /start again still get the keyboard with their next message.
func (a *App) tgNeedKeys(chat int64) bool {
	a.bot.mu.Lock()
	defer a.bot.mu.Unlock()
	if a.bot.kb == nil {
		a.bot.kb = map[int64]bool{}
	}
	if a.bot.kb[chat] {
		return false
	}
	a.bot.kb[chat] = true
	return true
}
