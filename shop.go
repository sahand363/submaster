package main

// Sales in the Telegram bot (v0.7.0).
//
// Anyone who is not an admin gets the shop when it is on: buy a plan, send
// the bank receipt (card to card), and wait for an admin. Every admin gets
// the receipt with Approve / Reject buttons; the first answer counts and
// the other admins' copies are updated. Approving makes the user on the
// plan's nodes (or renews the user the order was for) and sends the
// customer the link and QR. Customers see their own services, renew them
// and can take a free trial once.
//
// Also here: the backup the bot sends the admins every few hours.

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Plan struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	GB    float64  `json:"gb"`              // 0 = unlimited
	Days  int      `json:"days"`            // 0 = never expires
	Price int64    `json:"price"`           // in the shop's currency
	Nodes []string `json:"nodes,omitempty"` // node ids; empty = every node
	Off   bool     `json:"off,omitempty"`
}

type Order struct {
	ID       string     `json:"id"`
	Tg       int64      `json:"tg"`
	TgName   string     `json:"tgName,omitempty"`
	Plan     string     `json:"plan"`
	PlanName string     `json:"planName"`
	GB       float64    `json:"gb"`
	Days     int        `json:"days"`
	Price    int64      `json:"price"`
	Nodes    []string   `json:"nodes,omitempty"`
	Renew    string     `json:"renew,omitempty"` // user id this order renews
	User     string     `json:"user,omitempty"`  // user made / renewed
	State    string     `json:"state"`           // wait (no receipt yet), pending, done, rejected, cancelled
	Receipt  string     `json:"receipt,omitempty"`
	RcptDoc  bool       `json:"rcptDoc,omitempty"` // the receipt is a file, not a photo
	By       int64      `json:"by,omitempty"`      // admin who answered
	Msgs     [][2]int64 `json:"msgs,omitempty"`    // admins' copies (chat, message)
	Created  int64      `json:"created"`
	Done     int64      `json:"done,omitempty"`
}

type Customer struct {
	ID       int64  `json:"id"`
	Name     string `json:"name,omitempty"`
	Username string `json:"username,omitempty"`
	Trial    bool   `json:"trial,omitempty"` // took the free trial
	Joined   int64  `json:"joined"`
	Seen     int64  `json:"seen,omitempty"`
}

type Shop struct {
	On         bool        `json:"on"`
	Welcome    string      `json:"welcome,omitempty"`
	PayText    string      `json:"payText,omitempty"` // card number, owner … shown with every invoice
	Support    string      `json:"support,omitempty"` // @username or text
	Currency   string      `json:"currency,omitempty"`
	TrialOn    bool        `json:"trialOn,omitempty"`
	TrialGB    float64     `json:"trialGB,omitempty"`
	TrialHours int         `json:"trialHours,omitempty"`
	TrialNodes []string    `json:"trialNodes,omitempty"`
	Plans      []*Plan     `json:"plans"`
	Orders     []*Order    `json:"orders"`
	Customers  []*Customer `json:"customers"`
}

const (
	ordWait      = "wait"
	ordPending   = "pending"
	ordDone      = "done"
	ordRejected  = "rejected"
	ordCancelled = "cancelled"
	shopKeep     = 500 // orders kept
)

func (s *Shop) normalize() {
	if s.Plans == nil {
		s.Plans = []*Plan{}
	}
	if s.Orders == nil {
		s.Orders = []*Order{}
	}
	if s.Customers == nil {
		s.Customers = []*Customer{}
	}
	if s.Currency == "" {
		s.Currency = "تومان"
	}
	if s.TrialGB <= 0 {
		s.TrialGB = 1
	}
	if s.TrialHours <= 0 {
		s.TrialHours = 24
	}
	// old finished orders go, waiting ones older than two days too
	now := nowUnix()
	keep := s.Orders[:0]
	for _, o := range s.Orders {
		if o.State == ordWait && now-o.Created > 2*86400 {
			continue
		}
		if o.State == ordPending+"-busy" && now-o.Done > 600 { // SubMaster stopped while approving
			o.State, o.By, o.Done = ordPending, 0, 0
		}
		keep = append(keep, o)
	}
	s.Orders = keep
	if len(s.Orders) > shopKeep {
		s.Orders = s.Orders[len(s.Orders)-shopKeep:]
	}
}

func (s *Shop) Plan(id string) *Plan {
	for _, p := range s.Plans {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (s *Shop) Order(id string) *Order {
	for _, o := range s.Orders {
		if o.ID == id {
			return o
		}
	}
	return nil
}

func (s *Shop) Customer(id int64) *Customer {
	for _, c := range s.Customers {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func (s *Shop) pending() []*Order {
	out := []*Order{}
	for _, o := range s.Orders {
		if o.State == ordPending {
			out = append(out, o)
		}
	}
	return out
}

// money: 150000 -> "150,000 تومان".
func money(n int64, cur string) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	out := b.String()
	if neg {
		out = "-" + out
	}
	if cur != "" {
		out += " " + cur
	}
	return out
}

func (a *App) gbLabel(gb float64) string {
	if gb <= 0 {
		return a.tr("unlimited")
	}
	return strconv.FormatFloat(gb, 'f', -1, 64) + " GB"
}

func (a *App) daysLabel(d int) string {
	if d <= 0 {
		return a.tr("noExpiry")
	}
	return strconv.Itoa(d) + " " + a.tr("days")
}

func (a *App) planLine(p *Plan, cur string) string {
	return fmt.Sprintf("%s · %s · %s · %s", p.Name, a.gbLabel(p.GB), a.daysLabel(p.Days), money(p.Price, cur))
}

// ---------- making users ----------

// nodePickFor: the inbounds of the given nodes (empty = every node) as the
// nodes report them now.
func (a *App) nodePickFor(st *State, nodes []string) map[string][]string {
	want := map[string]bool{}
	for _, id := range nodes {
		want[id] = true
	}
	pick := map[string][]string{}
	for _, n := range st.Nodes {
		if len(want) > 0 && !want[n.ID] {
			continue
		}
		for _, ib := range a.nodes.snapshot(n.ID).Inbounds {
			pick[n.ID] = append(pick[n.ID], ib.ID)
		}
	}
	return pick
}

var (
	errNoServer  = errors.New("no node inbound is available right now")
	errTooMany   = errors.New("tooMany")
	errOrderGone = errors.New("orderGone") // tgTexts keys, translated outside store.Update
	errOrderDone = errors.New("orderDone")
	errUserGone  = errors.New("gone")
)

// makeUser adds a user with a quota on the given nodes (empty = all). With
// no nodes at all (none paired) it gets every source config, as before.
func (a *App) makeUser(name, note string, gb, days float64, nodes []string, tg int64, needNodes bool) (string, error) {
	id := randHex(5)
	err := a.store.Update(func(s *State) error {
		u := &User{ID: id, Name: name, Note: note, Token: newToken(), Enabled: true, InfoMode: "sum", Created: nowUnix(),
			Limit: int64(gb * float64(gib)), TgID: tg}
		if days > 0 {
			u.Expiry = nowUnix() + int64(days*86400)
		}
		u.NodePick = a.nodePickFor(s, nodes)
		if u.hasNodes() {
			u.NodeEmail = newNodeEmail(name)
		} else if needNodes && len(s.Nodes) > 0 || len(nodes) > 0 {
			return errNoServer
		} else {
			u.All, u.NodePick = true, nil
		}
		s.Users = append(s.Users, u)
		return nil
	})
	if err != nil {
		return "", err
	}
	a.nodeUsersKick()
	a.waitLinks(id)
	return id, nil
}

// waitLinks gives the online nodes a few seconds to make the client.
func (a *App) waitLinks(id string) {
	for i := 0; i < 12; i++ {
		time.Sleep(500 * time.Millisecond)
		u := a.store.Get().User(id)
		if u == nil || !u.hasNodes() || len(u.NodeLinks) > 0 {
			return
		}
	}
}

// renewUser puts a plan on an existing user: days are added to what is
// left, the traffic starts again from zero with the plan's limit.
func renewUser(u *User, gb float64, days int) {
	now := nowUnix()
	if days > 0 {
		base := u.Expiry
		if base < now {
			base = now
		}
		u.Expiry = base + int64(days)*86400
	} else {
		u.Expiry = 0
	}
	up, down := u.nodeUsage()
	u.AdjUp -= up
	u.AdjDown -= down
	u.Limit = int64(gb * float64(gib))
	u.Enabled = true
}

// ---------- customer side ----------

func tgDisplayName(u tgUser) string {
	n := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if u.Username != "" {
		if n != "" {
			return n + " (@" + u.Username + ")"
		}
		return "@" + u.Username
	}
	if n == "" {
		n = strconv.FormatInt(u.ID, 10)
	}
	return n
}

// userNameFor: the name a customer's service gets in SubMaster.
func userNameFor(u tgUser) string {
	base := u.Username
	if base == "" {
		base = strings.TrimSpace(u.FirstName)
	}
	base = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' {
			return '-'
		}
		return r
	}, base)
	if base == "" {
		base = "tg"
	}
	if len([]rune(base)) > 20 {
		base = string([]rune(base)[:20])
	}
	return base + "-" + randHex(2)
}

func (a *App) shopSeen(u tgUser) {
	_ = a.store.Update(func(s *State) error {
		c := s.Shop.Customer(u.ID)
		if c == nil {
			c = &Customer{ID: u.ID, Joined: nowUnix()}
			s.Shop.Customers = append(s.Shop.Customers, c)
		}
		c.Name = strings.TrimSpace(u.FirstName + " " + u.LastName)
		c.Username = u.Username
		c.Seen = nowUnix()
		return nil
	})
}

func (a *App) shopMenuKB(st *State, tg int64) kb {
	k := kb{{btn("🛒 "+a.tr("buy"), "cb")}}
	mine := 0
	for _, u := range st.Users {
		if u.TgID == tg {
			mine++
		}
	}
	row := []map[string]string{}
	if mine > 0 {
		row = append(row, btn(fmt.Sprintf("📦 %s (%d)", a.tr("myServices"), mine), "cs"))
	}
	c := st.Shop.Customer(tg)
	if st.Shop.TrialOn && (c == nil || !c.Trial) {
		row = append(row, btn("🎁 "+a.tr("trial"), "ct"))
	}
	if len(row) > 0 {
		k = append(k, row)
	}
	if st.Shop.Support != "" {
		k = append(k, []map[string]string{btn("💬 "+a.tr("support"), "ch")})
	}
	return k
}

func (a *App) shopMenuText(st *State) string {
	if w := strings.TrimSpace(st.Shop.Welcome); w != "" {
		return w
	}
	return a.tr("shopHello")
}

func (a *App) shopShow(chat, msg int64, text string, k kb) {
	if msg == 0 {
		a.tgSend(chat, text, k)
	} else {
		a.tgEdit(chat, msg, text, k)
	}
}

// shopMessage: a message from someone who is not an admin (or an admin
// trying the shop with /shop).
func (a *App) shopMessage(m *tgMessage) {
	st := a.store.Get()
	a.shopSeen(m.From)
	chat := m.Chat.ID
	// a receipt: a photo, or an image / PDF file
	fileID, doc := "", false
	if len(m.Photo) > 0 {
		fileID = m.Photo[len(m.Photo)-1].FileID
	} else if m.Document != nil {
		fileID, doc = m.Document.FileID, true
	}
	if fileID != "" {
		a.shopReceipt(m.From, chat, fileID, doc, m.Caption)
		return
	}
	cmd := strings.ToLower(strings.Split(strings.Fields(m.Text + " x")[0], "@")[0])
	if cmd != "/start" && cmd != "/menu" && cmd != "/shop" && a.tgNeedKeys(chat) {
		a.tgSendKeys(chat, "⌨️ "+a.tr("keysReady"), a.shopKeys(st, m.From.ID))
	}
	data := a.tgKeyShop(strings.TrimSpace(m.Text))
	if data == "" {
		data = map[string]string{"/buy": "cb", "/services": "cs", "/trial": "ct", "/support": "ch"}[cmd]
	}
	if data != "" {
		a.shopButton(m.From, chat, 0, data)
		return
	}
	// /start and /menu: the keyboard under the chat + the menu; anything
	// else: the menu
	if cmd == "/start" || cmd == "/menu" || cmd == "/shop" {
		a.tgSendKeys(chat, a.shopMenuText(st), a.shopKeys(st, m.From.ID))
		a.shopShow(chat, 0, "👇", a.shopMenuKB(st, m.From.ID))
		return
	}
	a.shopShow(chat, 0, a.shopMenuText(st), a.shopMenuKB(st, m.From.ID))
}

func (a *App) shopButton(from tgUser, chat, msg int64, data string) {
	st := a.store.Get()
	if !st.Shop.On && !a.tgAdmin(from.ID) {
		a.tgSend(chat, a.tr("shopOff"), nil)
		return
	}
	kind, rest, _ := strings.Cut(data, ":")
	back := kb{{btn("🏠 "+a.tr("menu"), "cm")}}
	switch kind {
	case "cm":
		a.shopShow(chat, msg, a.shopMenuText(st), a.shopMenuKB(st, from.ID))
	case "cb", "cn": // buy / renew <user>: the plans
		renew := ""
		if kind == "cn" {
			u := st.User(rest)
			if u == nil || u.TgID != from.ID {
				return
			}
			renew = u.ID
		}
		k := kb{}
		for _, p := range st.Shop.Plans {
			if p.Off {
				continue
			}
			d := "cp:" + p.ID
			if renew != "" {
				d += ":" + renew
			}
			k = append(k, []map[string]string{btn(a.planLine(p, st.Shop.Currency), d)})
		}
		text := a.tr("pickPlan")
		if len(k) == 0 {
			text = a.tr("noPlans")
		}
		if renew != "" {
			text = a.tr("renewFor") + " " + st.User(renew).Name + "\n" + text
		}
		a.shopShow(chat, msg, text, append(k, back[0]))
	case "cp": // plan picked: the invoice
		pid, renew, _ := strings.Cut(rest, ":")
		p := st.Shop.Plan(pid)
		if p == nil || p.Off {
			a.shopShow(chat, msg, a.tr("noPlans"), back)
			return
		}
		if renew != "" {
			if u := st.User(renew); u == nil || u.TgID != from.ID {
				return
			}
		} else if len(a.nodePickFor(st, p.Nodes)) == 0 && len(st.Nodes) > 0 {
			a.shopShow(chat, msg, a.tr("noServer"), back)
			return
		}
		o := &Order{ID: randHex(5), Tg: from.ID, TgName: tgDisplayName(from), Plan: p.ID, PlanName: p.Name, GB: p.GB, Days: p.Days,
			Price: p.Price, Nodes: append([]string{}, p.Nodes...), Renew: renew, State: ordWait, Created: nowUnix()}
		err := a.store.Update(func(s *State) error {
			for _, x := range s.Shop.Orders { // one unpaid order at a time
				if x.Tg == from.ID && x.State == ordWait {
					x.State, x.Done = ordCancelled, nowUnix()
				}
			}
			n := 0
			for _, x := range s.Shop.Orders {
				if x.Tg == from.ID && x.State == ordPending {
					n++
				}
			}
			if n >= 3 {
				return errTooMany
			}
			s.Shop.Orders = append(s.Shop.Orders, o)
			return nil
		})
		if err != nil {
			a.shopShow(chat, msg, "⚠️ "+a.tr("tooMany"), back)
			return
		}
		lines := []string{"🧾 " + a.tr("invoice"), "", a.tr("plan") + ": " + p.Name, a.tr("traffic") + ": " + a.gbLabel(p.GB),
			a.tr("duration") + ": " + a.daysLabel(p.Days), a.tr("price") + ": " + money(p.Price, st.Shop.Currency)}
		if renew != "" {
			lines = append(lines, a.tr("renewFor")+" "+st.User(renew).Name)
		}
		if t := strings.TrimSpace(st.Shop.PayText); t != "" {
			lines = append(lines, "", t)
		}
		lines = append(lines, "", a.tr("sendReceipt"))
		a.shopShow(chat, msg, strings.Join(lines, "\n"), kb{{btn("✖️ "+a.tr("cancel"), "cx:"+o.ID)}})
	case "cx":
		_ = a.store.Update(func(s *State) error {
			if o := s.Shop.Order(rest); o != nil && o.Tg == from.ID && o.State == ordWait {
				o.State, o.Done = ordCancelled, nowUnix()
			}
			return nil
		})
		a.shopShow(chat, msg, a.tr("cancelled"), a.shopMenuKB(a.store.Get(), from.ID))
	case "cs": // my services
		k := kb{}
		now := nowUnix()
		for _, u := range st.Users {
			if u.TgID == from.ID {
				k = append(k, []map[string]string{btn(a.stateIcon(u, now)+" "+u.Name, "cu:"+u.ID)})
			}
		}
		text := a.tr("myServices")
		if len(k) == 0 {
			text = a.tr("noServices")
		}
		a.shopShow(chat, msg, text, append(k, back[0]))
	case "cu":
		u := st.User(rest)
		if u == nil || u.TgID != from.ID {
			return
		}
		a.shopShow(chat, msg, a.shopServiceText(st, u), kb{
			{btn("🔗 "+a.tr("linkQR"), "cq:"+u.ID), btn("🔄 "+a.tr("renew"), "cn:"+u.ID)},
			{btn("« "+a.tr("myServices"), "cs"), btn("🏠", "cm")},
		})
	case "cq":
		u := st.User(rest)
		if u == nil || u.TgID != from.ID {
			return
		}
		a.tgSendLink(chat, u.ID)
	case "ct":
		if !st.Shop.TrialOn {
			a.shopShow(chat, msg, a.tr("trialOff"), back)
			return
		}
		a.shopTrial(from, chat, msg)
	case "ch":
		sup := st.Shop.Support
		if sup == "" {
			sup = "—"
		}
		a.shopShow(chat, msg, "💬 "+a.tr("support")+"\n"+sup, back)
	}
}

func (a *App) shopServiceText(st *State, u *User) string {
	now := nowUnix()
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
	lines := []string{"📦 " + u.Name, a.tr("state") + ": " + state}
	up, down := u.nodeUsage()
	lim := a.tr("unlimited")
	if u.Limit > 0 {
		lim = gbText(u.Limit)
	}
	lines = append(lines, a.tr("used")+": "+gbText(up+down)+" / "+lim)
	exp := a.tr("noExpiry")
	if u.Expiry > 0 {
		d := (u.Expiry - now) / 86400
		if d < 0 {
			d = 0
		}
		exp = time.Unix(u.Expiry, 0).Format("2006-01-02") + fmt.Sprintf(" (%d %s)", d, a.tr("days"))
	}
	lines = append(lines, a.tr("expires")+": "+exp, "", a.subBase(st)+u.Token)
	return strings.Join(lines, "\n")
}

func (a *App) shopTrial(from tgUser, chat, msg int64) {
	st := a.store.Get()
	back := kb{{btn("🏠 "+a.tr("menu"), "cm")}}
	if !st.Shop.TrialOn {
		return
	}
	if c := st.Shop.Customer(from.ID); c != nil && c.Trial {
		a.shopShow(chat, msg, a.tr("trialUsed"), back)
		return
	}
	// mark first, so two quick taps make one trial
	taken := false
	_ = a.store.Update(func(s *State) error {
		c := s.Shop.Customer(from.ID)
		if c == nil {
			c = &Customer{ID: from.ID, Joined: nowUnix()}
			s.Shop.Customers = append(s.Shop.Customers, c)
		}
		if c.Trial {
			taken = true
			return nil
		}
		c.Trial = true
		return nil
	})
	if taken {
		a.shopShow(chat, msg, a.tr("trialUsed"), back)
		return
	}
	id, err := a.makeUser(userNameFor(from), "trial · "+tgDisplayName(from), st.Shop.TrialGB, float64(st.Shop.TrialHours)/24, st.Shop.TrialNodes, from.ID, len(st.Nodes) > 0)
	if err != nil {
		_ = a.store.Update(func(s *State) error {
			if c := s.Shop.Customer(from.ID); c != nil {
				c.Trial = false
			}
			return nil
		})
		a.shopShow(chat, msg, a.tr("noServer"), back)
		return
	}
	a.shopDeliver(chat, id, "🎁 "+a.tr("trialMade"))
	a.tgToAdmins("🎁 "+a.tr("trialAdmin")+": "+tgDisplayName(from), nil)
}

// shopDeliver sends the customer the service card and its QR.
func (a *App) shopDeliver(chat int64, userID, note string) {
	st := a.store.Get()
	u := st.User(userID)
	if u == nil {
		return
	}
	a.tgSend(chat, note+"\n\n"+a.shopServiceText(st, u), kb{{btn("📦 "+a.tr("myServices"), "cs"), btn("🏠", "cm")}})
	a.tgSendLink(chat, userID)
}

func (a *App) shopReceipt(from tgUser, chat int64, fileID string, doc bool, caption string) {
	var o *Order
	_ = a.store.Update(func(s *State) error {
		var last *Order
		for _, x := range s.Shop.Orders {
			if x.Tg == from.ID && x.State == ordWait {
				last = x
			}
		}
		if last == nil {
			return errors.New("none")
		}
		last.State, last.Receipt, last.RcptDoc = ordPending, fileID, doc
		c := *last
		o = &c
		return nil
	})
	if o == nil {
		st := a.store.Get()
		a.tgSend(chat, a.tr("noOrder"), a.shopMenuKB(st, from.ID))
		return
	}
	a.tgSend(chat, "✅ "+a.tr("receiptGot"), kb{{btn("🏠 "+a.tr("menu"), "cm")}})
	a.shopToAdmins(o, caption)
}

func (a *App) orderText(st *State, o *Order) string {
	lines := []string{"🧾 " + a.tr("order") + " " + o.ID, "👤 " + o.TgName + " · " + strconv.FormatInt(o.Tg, 10),
		a.tr("plan") + ": " + o.PlanName + " · " + a.gbLabel(o.GB) + " · " + a.daysLabel(o.Days),
		a.tr("price") + ": " + money(o.Price, st.Shop.Currency)}
	if o.Renew != "" {
		name := o.Renew
		if u := st.User(o.Renew); u != nil {
			name = u.Name
		}
		lines = append(lines, a.tr("renewFor")+" "+name)
	}
	lines = append(lines, time.Unix(o.Created, 0).Format("2006-01-02 15:04"))
	switch o.State {
	case ordDone:
		lines = append(lines, "", "✅ "+a.tr("approved"))
	case ordRejected:
		lines = append(lines, "", "❌ "+a.tr("rejected"))
	case ordCancelled:
		lines = append(lines, "", "✖️ "+a.tr("cancelled"))
	}
	return strings.Join(lines, "\n")
}

func orderKB(a *App, o *Order) kb {
	if o.State != ordPending {
		return nil
	}
	return kb{{btn("✅ "+a.tr("approve"), "oa:ok:"+o.ID), btn("❌ "+a.tr("reject"), "oa:no:"+o.ID)}}
}

// shopToAdmins sends every admin the receipt with the buttons.
func (a *App) shopToAdmins(o *Order, caption string) {
	st := a.store.Get()
	text := a.orderText(st, o)
	if c := strings.TrimSpace(caption); c != "" {
		text += "\n💬 " + c
	}
	msgs := [][2]int64{}
	for _, admin := range st.Telegram.Admins {
		if id := a.tgSendFile(admin, o.Receipt, o.RcptDoc, text, orderKB(a, o)); id != 0 {
			msgs = append(msgs, [2]int64{admin, id})
		}
	}
	_ = a.store.Update(func(s *State) error {
		if x := s.Shop.Order(o.ID); x != nil {
			x.Msgs = append(x.Msgs, msgs...)
		}
		return nil
	})
}

// tgSendFile re-sends a photo or file the bot got (by its file id) and
// returns the new message id.
func (a *App) tgSendFile(chat int64, fileID string, doc bool, caption string, k kb) int64 {
	method, key := "sendPhoto", "photo"
	if doc {
		method, key = "sendDocument", "document"
	}
	if len([]rune(caption)) > 1000 {
		caption = string([]rune(caption)[:1000])
	}
	p := map[string]any{"chat_id": chat, key: fileID, "caption": caption}
	if k != nil {
		p["reply_markup"] = map[string]any{"inline_keyboard": k}
	}
	res, err := a.tgCall(method, p, nil, 0)
	if err != nil {
		log.Printf("telegram %s: %v", method, err)
		a.tgSend(chat, caption, k)
		return 0
	}
	var m struct {
		ID int64 `json:"message_id"`
	}
	_ = json.Unmarshal(res, &m)
	return m.ID
}

func (a *App) tgToAdmins(text string, k kb) {
	for _, admin := range a.store.Get().Telegram.Admins {
		a.tgSend(admin, text, k)
	}
}

// shopDecide: an admin (by, 0 = the panel) approves or rejects an order.
func (a *App) shopDecide(id string, ok bool, by int64) (string, error) {
	var o Order
	err := a.store.Update(func(s *State) error {
		x := s.Shop.Order(id)
		if x == nil {
			return errOrderGone
		}
		if x.State != ordPending {
			return errOrderDone
		}
		x.State, x.By, x.Done = ordPending+"-busy", by, nowUnix()
		o = *x
		return nil
	})
	if err != nil {
		return "", errors.New(a.tr(err.Error()))
	}
	final := ordRejected
	note := ""
	if ok {
		if o.Renew != "" {
			err = a.store.Update(func(s *State) error {
				u := s.User(o.Renew)
				if u == nil {
					return errUserGone
				}
				renewUser(u, o.GB, o.Days)
				return nil
			})
			o.User = o.Renew
			a.nodeUsersKick()
		} else {
			o.User, err = a.makeUser(userNameFor(tgUser{ID: o.Tg, FirstName: shortName(o.TgName)}), "shop · "+o.TgName, o.GB, float64(o.Days), o.Nodes, o.Tg, true)
		}
		if err != nil {
			_ = a.store.Update(func(s *State) error {
				if x := s.Shop.Order(id); x != nil {
					x.State, x.By, x.Done = ordPending, 0, 0
				}
				return nil
			})
			if err == errUserGone {
				err = errors.New(a.tr("gone"))
			}
			return "", err
		}
		final = ordDone
	}
	_ = a.store.Update(func(s *State) error {
		if x := s.Shop.Order(id); x != nil {
			x.State, x.User = final, o.User
		}
		return nil
	})
	o.State = final
	st := a.store.Get()
	// the customer
	if ok {
		head := "✅ " + a.tr("paidOK")
		if o.Renew != "" {
			head = "✅ " + a.tr("renewedOK")
		}
		a.shopDeliver(o.Tg, o.User, head)
	} else {
		msg := "❌ " + a.tr("paidNo")
		if st.Shop.Support != "" {
			msg += "\n" + a.tr("support") + ": " + st.Shop.Support
		}
		a.tgSend(o.Tg, msg, nil)
	}
	// every admin's copy
	text := a.orderText(st, &o)
	if by != 0 {
		text += " · " + strconv.FormatInt(by, 10)
	}
	for _, m := range o.Msgs {
		_, _ = a.tgCall("editMessageCaption", map[string]any{"chat_id": m[0], "message_id": m[1], "caption": text}, nil, 0)
	}
	if ok {
		note = "✅"
	} else {
		note = "❌"
	}
	return note, nil
}

// shortName: "Ali (@ali)" -> "ali", for the service name.
func shortName(s string) string {
	if i := strings.Index(s, "(@"); i >= 0 {
		return strings.TrimSuffix(s[i+2:], ")")
	}
	if strings.HasPrefix(s, "@") {
		return s[1:]
	}
	return s
}

// ---------- admin side ----------

func (a *App) tgOrders(chat, msg int64) {
	st := a.store.Get()
	ps := st.Shop.pending()
	k := kb{}
	for _, o := range ps {
		k = append(k, []map[string]string{btn(fmt.Sprintf("🧾 %s · %s · %s", o.TgName, o.PlanName, money(o.Price, "")), "o:"+o.ID)})
	}
	k = append(k, []map[string]string{btn("🔄", "ol"), btn("🏠", "m")})
	text := fmt.Sprintf("🧾 %s (%d)", a.tr("pendingOrders"), len(ps))
	if len(ps) == 0 {
		text = a.tr("noPending")
	}
	if msg == 0 {
		a.tgSend(chat, text, k)
	} else {
		a.tgEdit(chat, msg, text, k)
	}
}

func (a *App) tgOrderShow(chat int64, id string) {
	st := a.store.Get()
	o := st.Shop.Order(id)
	if o == nil {
		a.tgSend(chat, a.tr("orderGone"), nil)
		return
	}
	if o.Receipt == "" {
		a.tgSend(chat, a.orderText(st, o), orderKB(a, o))
		return
	}
	if mid := a.tgSendFile(chat, o.Receipt, o.RcptDoc, a.orderText(st, o), orderKB(a, o)); mid != 0 {
		_ = a.store.Update(func(s *State) error {
			if x := s.Shop.Order(id); x != nil {
				x.Msgs = append(x.Msgs, [2]int64{chat, mid})
			}
			return nil
		})
	}
}

func (a *App) tgOrderAct(chat, msg int64, rest string, by int64) {
	act, id, _ := strings.Cut(rest, ":")
	note, err := a.shopDecide(id, act == "ok", by)
	if err != nil {
		a.tgSend(chat, "⚠️ "+err.Error(), nil)
		return
	}
	_ = note
}

// ---------- backup ----------

func (a *App) backupJSON() ([]byte, string) {
	st := a.store.Get()
	b, _ := json.MarshalIndent(map[string]any{"submaster": version, "time": nowUnix(), "data": st}, "", "  ")
	return b, "submaster-backup-" + time.Now().Format("20060102-1504") + ".json"
}

func (a *App) tgSendBackup(chats []int64) error {
	b, name := a.backupJSON()
	st := a.store.Get()
	caption := fmt.Sprintf("💾 SubMaster %s · %s: %d · %s", version, a.tr("users"), len(st.Users), time.Now().Format("2006-01-02 15:04"))
	var last error
	for _, c := range chats {
		if _, err := a.tgCall("sendDocument", map[string]any{"chat_id": c, "caption": caption}, &tgFile{Key: "document", Name: name, Data: b}, 60); err != nil {
			last = err
		}
	}
	return last
}

// tgBackupLoop sends the admins a backup every BackupHours (default 24).
func (a *App) tgBackupLoop() {
	for {
		time.Sleep(5 * time.Minute)
		st := a.store.Get()
		t := st.Telegram
		if t.NoBackup || t.Mode == "" || len(t.Admins) == 0 || !a.bot.status().OK {
			continue
		}
		h := t.BackupHours
		if h <= 0 {
			h = 24
		}
		if nowUnix()-t.LastBackup < int64(h)*3600 {
			continue
		}
		if err := a.tgSendBackup(t.Admins); err != nil {
			log.Printf("telegram backup: %v", err)
			continue
		}
		_ = a.store.Update(func(s *State) error { s.Telegram.LastBackup = nowUnix(); return nil })
	}
}

// ---------- panel API ----------

func (a *App) apiShop(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var in struct {
			On         bool     `json:"on"`
			Welcome    string   `json:"welcome"`
			PayText    string   `json:"payText"`
			Support    string   `json:"support"`
			Currency   string   `json:"currency"`
			TrialOn    bool     `json:"trialOn"`
			TrialGB    float64  `json:"trialGB"`
			TrialHours int      `json:"trialHours"`
			TrialNodes []string `json:"trialNodes"`
		}
		if err := readJSON(r, &in); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		if in.TrialGB < 0 || in.TrialGB > 1000 || in.TrialHours < 0 || in.TrialHours > 24*30 {
			jsonErr(w, 400, "bad trial values")
			return
		}
		err := a.store.Update(func(s *State) error {
			sh := &s.Shop
			sh.On, sh.Welcome, sh.PayText, sh.Support = in.On, strings.TrimSpace(in.Welcome), strings.TrimSpace(in.PayText), strings.TrimSpace(in.Support)
			sh.Currency = strings.TrimSpace(in.Currency)
			sh.TrialOn, sh.TrialGB, sh.TrialHours, sh.TrialNodes = in.TrialOn, in.TrialGB, in.TrialHours, cleanNodeIDs(s, in.TrialNodes)
			return nil
		})
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		if a.bot.status().Bot != "" { // the Menu button follows the shop settings
			go a.tgSetCommands()
		}
	}
	st := a.store.Get()
	sh := st.Shop
	orders := append([]*Order{}, sh.Orders...)
	sort.SliceStable(orders, func(i, j int) bool { return orders[i].Created > orders[j].Created })
	if len(orders) > 100 {
		orders = orders[:100]
	}
	sh.Orders = orders
	sh.Customers = nil
	jsonOK(w, map[string]any{"shop": sh, "pending": len(st.Shop.pending()), "customers": len(st.Shop.Customers),
		"botOK": a.bot.status().OK, "bot": a.bot.status().Bot})
}

func cleanNodeIDs(s *State, ids []string) []string {
	out := []string{}
	for _, id := range ids {
		if s.Node(id) != nil {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) apiShopPlan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Plan   Plan `json:"plan"`
		Delete bool `json:"delete"`
		Move   int  `json:"move"` // -1 up, 1 down
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	p := in.Plan
	p.Name = strings.TrimSpace(p.Name)
	if !in.Delete && in.Move == 0 {
		if p.Name == "" || len([]rune(p.Name)) > 40 {
			jsonErr(w, 400, "plan name is required (40 characters at most)")
			return
		}
		if p.GB < 0 || p.Days < 0 || p.Price < 0 || p.Days > 3650 {
			jsonErr(w, 400, "bad plan values")
			return
		}
	}
	err := a.store.Update(func(s *State) error {
		sh := &s.Shop
		idx := -1
		for i, x := range sh.Plans {
			if x.ID == p.ID && p.ID != "" {
				idx = i
			}
		}
		switch {
		case in.Delete:
			if idx >= 0 {
				sh.Plans = append(sh.Plans[:idx], sh.Plans[idx+1:]...)
			}
		case in.Move != 0:
			j := idx + in.Move
			if idx >= 0 && j >= 0 && j < len(sh.Plans) {
				sh.Plans[idx], sh.Plans[j] = sh.Plans[j], sh.Plans[idx]
			}
		default:
			p.Nodes = cleanNodeIDs(s, p.Nodes)
			if idx >= 0 {
				*sh.Plans[idx] = p
			} else {
				p.ID = randHex(4)
				sh.Plans = append(sh.Plans, &p)
			}
		}
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}

func (a *App) apiShopOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
		OK bool   `json:"ok"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if _, err := a.shopDecide(in.ID, in.OK, 0); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}

func init() {
	for k, v := range map[string][2]string{
		"buy":           {"Buy", "خرید سرویس"},
		"myServices":    {"My services", "سرویس‌های من"},
		"trial":         {"Free trial", "تست رایگان"},
		"support":       {"Support", "پشتیبانی"},
		"menu":          {"Menu", "منو"},
		"shopHello":     {"Welcome! Pick an option.", "خوش آمدید! یکی از گزینه‌ها را انتخاب کنید."},
		"shopOff":       {"Sales are closed right now.", "فروش فعلاً بسته است."},
		"pickPlan":      {"Pick a plan:", "یک پلن انتخاب کنید:"},
		"noPlans":       {"No plans for sale right now.", "فعلاً پلنی برای فروش نیست."},
		"noServer":      {"No server is available right now. Please try again later.", "فعلاً سروری در دسترس نیست. کمی بعد دوباره امتحان کنید."},
		"renewFor":      {"Renew:", "تمدید:"},
		"renew":         {"Renew", "تمدید"},
		"invoice":       {"Invoice", "فاکتور"},
		"plan":          {"Plan", "پلن"},
		"traffic":       {"Traffic", "حجم"},
		"duration":      {"Duration", "مدت"},
		"price":         {"Price", "مبلغ"},
		"unlimited":     {"unlimited", "نامحدود"},
		"noExpiry":      {"no expiry", "بدون انقضا"},
		"sendReceipt":   {"After paying, send the receipt photo here.", "بعد از پرداخت، عکس رسید را همین‌جا بفرستید."},
		"cancel":        {"Cancel", "لغو"},
		"cancelled":     {"Cancelled.", "لغو شد."},
		"tooMany":       {"You have 3 receipts waiting for approval. Please wait.", "۳ رسید شما در انتظار تأیید است. لطفاً صبر کنید."},
		"noServices":    {"You have no services yet.", "هنوز سرویسی ندارید."},
		"trialUsed":     {"You have already used the free trial.", "قبلاً از تست رایگان استفاده کرده‌اید."},
		"trialMade":     {"Your free trial is ready.", "سرویس تست شما آماده است."},
		"trialAdmin":    {"Free trial taken", "تست رایگان گرفت"},
		"noOrder":       {"Pick a plan first, then send the receipt.", "اول یک پلن انتخاب کنید، بعد رسید را بفرستید."},
		"receiptGot":    {"Receipt received. You will get your service as soon as an admin approves it.", "رسید دریافت شد. بعد از تأیید مدیر، سرویس برایتان ارسال می‌شود."},
		"order":         {"Order", "سفارش"},
		"approve":       {"Approve", "تأیید"},
		"reject":        {"Reject", "رد"},
		"approved":      {"Approved", "تأیید شد"},
		"rejected":      {"Rejected", "رد شد"},
		"orderGone":     {"This order no longer exists.", "این سفارش دیگر وجود ندارد."},
		"orderDone":     {"This order was already answered.", "به این سفارش قبلاً جواب داده شده."},
		"paidOK":        {"Payment approved. Your service:", "پرداخت تأیید شد. سرویس شما:"},
		"renewedOK":     {"Payment approved. Your service is renewed:", "پرداخت تأیید شد. سرویس شما تمدید شد:"},
		"paidNo":        {"Your receipt was not approved.", "رسید شما تأیید نشد."},
		"pendingOrders": {"Waiting for approval", "در انتظار تأیید"},
		"noPending":     {"No orders waiting.", "سفارشی در انتظار نیست."},
		"orders":        {"Orders", "سفارش‌ها"},
		"newOrder":      {"New receipt", "رسید جدید"},
		"backupSent":    {"Backup sent.", "بکاپ ارسال شد."},
		"trialOff":      {"There is no free trial right now.", "فعلاً تست رایگان نداریم."},
		"keysReady":     {"The buttons are under the message box now.", "دکمه‌ها از این به بعد پایین صفحه، زیر جای تایپ هستند."},
		"cmdBuy":        {"Buy a plan", "خرید سرویس"},
		"cmdServices":   {"My services", "سرویس‌های من"},
		"cmdTrial":      {"Free trial", "تست رایگان"},
		"cmdSupport":    {"Support", "پشتیبانی"},
		"cmdUsers":      {"Users", "کاربران"},
		"cmdNodes":      {"Nodes", "نودها"},
		"cmdStart":      {"Main menu", "منوی اصلی"},
		"cmdOrders":     {"Orders waiting for approval", "سفارش‌های در انتظار تأیید"},
		"cmdNew":        {"New user: name GB days", "کاربر جدید: نام حجم روز"},
		"cmdFind":       {"Find a user", "جستجوی کاربر"},
		"cmdShop":       {"Try the shop", "دیدن فروشگاه"},
		"cmdBackup":     {"Get a backup now", "گرفتن بکاپ"},
	} {
		tgTexts[k] = v
	}
}

// ---------- the keyboard under the chat (v0.7.1) ----------
//
// Telegram keeps a "reply keyboard" under the message box, so nobody has to
// type /start again: its buttons send their own text, which tgKeyShop and
// tgKeyAdmin turn back into the same actions as the inline buttons. Both
// languages are accepted, so a keyboard sent before a language change still
// works. The bot's "Menu" button lists the commands (tgSetCommands).

type keyBtn struct{ k, data string }

var shopKeyBtns = []keyBtn{{"buy", "cb"}, {"myServices", "cs"}, {"trial", "ct"}, {"support", "ch"}}
var adminKeyBtns = []keyBtn{{"users", "ul:0"}, {"newUser", "nu"}, {"orders", "ol"}, {"nodes", "nl"}, {"find", "fd"}, {"menu", "m"}}

var keyIcons = map[string]string{"buy": "🛒", "myServices": "📦", "trial": "🎁", "support": "💬", "users": "👥", "newUser": "➕", "orders": "🧾", "nodes": "🖥", "find": "🔎", "menu": "🏠"}

func (a *App) keyLabel(k string) string { return keyIcons[k] + " " + a.tr(k) }

func keyMatch(text string, list []keyBtn) string {
	if text == "" {
		return ""
	}
	for _, b := range list {
		t := tgTexts[b.k]
		for _, l := range t {
			if text == keyIcons[b.k]+" "+l || text == l {
				return b.data
			}
		}
	}
	return ""
}

func (a *App) tgKeyShop(text string) string { return keyMatch(text, shopKeyBtns) }

func (a *App) tgKeyAdmin(text string) string {
	if d := keyMatch(text, adminKeyBtns); d != "" {
		return d
	}
	if d := keyMatch(text, shopKeyBtns); d == "cb" { // the admin keyboard has a Buy button only with the shop on
		return "cm"
	}
	return ""
}

func (a *App) shopKeys(st *State, tg int64) [][]string {
	row2 := []string{a.keyLabel("myServices")}
	c := st.Shop.Customer(tg)
	if st.Shop.TrialOn && (c == nil || !c.Trial) {
		row2 = append(row2, a.keyLabel("trial"))
	}
	rows := [][]string{{a.keyLabel("buy")}, row2}
	if st.Shop.Support != "" {
		rows = append(rows, []string{a.keyLabel("support")})
	}
	return rows
}

func (a *App) adminKeys() [][]string {
	rows := [][]string{
		{a.keyLabel("users"), a.keyLabel("newUser")},
		{a.keyLabel("orders"), a.keyLabel("nodes")},
		{a.keyLabel("find"), a.keyLabel("menu")},
	}
	if a.store.Get().Shop.On {
		rows = append(rows, []string{a.keyLabel("buy")})
	}
	return rows
}

// tgSendKeys sends a message that puts the keyboard under the chat.
func (a *App) tgSendKeys(chat int64, text string, rows [][]string) {
	a.tgNeedKeys(chat) // mark as sent
	keys := [][]map[string]string{}
	for _, r := range rows {
		row := []map[string]string{}
		for _, t := range r {
			row = append(row, map[string]string{"text": t})
		}
		keys = append(keys, row)
	}
	p := map[string]any{"chat_id": chat, "text": text, "disable_web_page_preview": true,
		"reply_markup": map[string]any{"keyboard": keys, "resize_keyboard": true, "is_persistent": true}}
	if _, err := a.tgCall("sendMessage", p, nil, 0); err != nil {
		log.Printf("telegram send: %v", err)
	}
}

// tgSetCommands fills the bot's Menu button: /start for everyone, the
// admin commands in the admins' own chats.
func (a *App) tgSetCommands() {
	cmd := func(c, k string) map[string]string { return map[string]string{"command": c, "description": a.tr(k)} }
	st := a.store.Get()
	all := []map[string]string{cmd("start", "cmdStart")}
	if st.Shop.On {
		all = append(all, cmd("buy", "cmdBuy"), cmd("services", "cmdServices"))
		if st.Shop.TrialOn {
			all = append(all, cmd("trial", "cmdTrial"))
		}
		if st.Shop.Support != "" {
			all = append(all, cmd("support", "cmdSupport"))
		}
	}
	if _, err := a.tgCall("setMyCommands", map[string]any{"commands": all}, nil, 0); err != nil {
		log.Printf("telegram commands: %v", err)
		return
	}
	admin := []map[string]string{cmd("menu", "cmdStart"), cmd("users", "cmdUsers"), cmd("nodes", "cmdNodes"), cmd("orders", "cmdOrders"), cmd("new", "cmdNew"), cmd("find", "cmdFind"), cmd("shop", "cmdShop"), cmd("backup", "cmdBackup")}
	for _, id := range st.Telegram.Admins {
		_, _ = a.tgCall("setMyCommands", map[string]any{"commands": admin, "scope": map[string]any{"type": "chat", "chat_id": id}}, nil, 0)
	}
}
