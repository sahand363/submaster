package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fake Bot API: records every call, answers ok with a message id
type fakeTg struct {
	mu    sync.Mutex
	calls []string // "method chat_id text/caption"
	n     int64
}

func (f *fakeTg) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	var p map[string]any
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		_ = r.ParseMultipartForm(8 << 20)
		p = map[string]any{"chat_id": r.FormValue("chat_id"), "caption": r.FormValue("caption")}
	} else {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &p)
	}
	txt, _ := p["text"].(string)
	if txt == "" {
		txt, _ = p["caption"].(string)
	}
	kbj, _ := json.Marshal(p["reply_markup"])
	f.mu.Lock()
	f.n++
	f.calls = append(f.calls, method+" "+toStr(p["chat_id"])+" "+txt+" "+string(kbj))
	id := f.n
	f.mu.Unlock()
	switch method {
	case "getUpdates":
		w.Write([]byte(`{"ok":true,"result":[]}`))
	default:
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": map[string]any{"message_id": id}})
	}
}

func toStr(v any) string {
	switch x := v.(type) {
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	}
	return ""
}

func (f *fakeTg) find(sub string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if strings.Contains(c, sub) {
			return true
		}
	}
	return false
}

func (f *fakeTg) reset() {
	f.mu.Lock()
	f.calls = nil
	f.mu.Unlock()
}

func TestShopFlow(t *testing.T) {
	ft := &fakeTg{}
	srv := httptest.NewServer(ft)
	defer srv.Close()
	a, err := NewApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.SubPath = "/s/"
	_ = a.store.Update(func(s *State) error {
		s.Telegram = TgSettings{Mode: "direct", Token: "1:x", Admins: []int64{100}, APIBase: srv.URL}
		s.Shop.On, s.Shop.PayText, s.Shop.TrialOn = true, "6037-xxxx", true
		s.Shop.Plans = []*Plan{{ID: "p1", Name: "Gold", GB: 50, Days: 30, Price: 150000}}
		return nil
	})
	cust := tgUser{ID: 555, FirstName: "Ali", Username: "ali"}
	msg := func(m *tgMessage) { a.tgHandle(tgUpdate{Message: m}) }
	cb := func(from tgUser, data string) {
		u := tgUpdate{}
		u.Callback = &struct {
			ID      string     `json:"id"`
			From    tgUser     `json:"from"`
			Message *tgMessage `json:"message"`
			Data    string     `json:"data"`
		}{ID: "q", From: from, Message: &tgMessage{ID: 9, Chat: tgChat{ID: from.ID}}, Data: data}
		a.tgHandle(u)
	}

	// /start from a customer: the shop menu, not "not admin"
	msg(&tgMessage{From: cust, Chat: tgChat{ID: 555}, Text: "/start"})
	if !ft.find(`"cb"`) || ft.find("not an admin") || ft.find("مدیر این بات") {
		t.Fatalf("customer should get the shop menu: %v", ft.calls)
	}
	if !ft.find(`"keyboard"`) || !ft.find("is_persistent") {
		t.Fatalf("customer keyboard missing: %v", ft.calls)
	}
	// a keyboard button works like the inline one
	ft.reset()
	msg(&tgMessage{From: cust, Chat: tgChat{ID: 555}, Text: "🛒 خرید سرویس"})
	if !ft.find(`"cp:p1"`) {
		t.Fatalf("keyboard Buy should list the plans: %v", ft.calls)
	}
	ft.reset()
	msg(&tgMessage{From: tgUser{ID: 100}, Chat: tgChat{ID: 100}, Text: "/start"})
	if !ft.find(`"keyboard"`) || !ft.find(`"ul:0"`) {
		t.Fatalf("admin keyboard: %v", ft.calls)
	}
	ft.reset()
	msg(&tgMessage{From: tgUser{ID: 100}, Chat: tgChat{ID: 100}, Text: "🧾 Orders"})
	if !ft.find("ol") {
		t.Fatalf("admin keyboard Orders: %v", ft.calls)
	}
	ft.reset()
	msg(&tgMessage{From: cust, Chat: tgChat{ID: 555}, Text: "/services"})
	if !ft.find("هنوز سرویسی ندارید") {
		t.Fatalf("/services: %v", ft.calls)
	}
	ft.reset()
	a.tgSetCommands()
	if !ft.find("setMyCommands") || len(ft.calls) < 2 {
		t.Fatalf("commands: %v", ft.calls)
	}
	// pick the plan: an invoice with the payment text
	cb(cust, "cp:p1")
	if !ft.find("6037-xxxx") || !ft.find("150,000") {
		t.Fatalf("invoice: %v", ft.calls)
	}
	st := a.store.Get()
	if len(st.Shop.Orders) != 1 || st.Shop.Orders[0].State != ordWait {
		t.Fatalf("order: %+v", st.Shop.Orders)
	}
	ft.reset()
	// receipt photo: the admin gets it with buttons
	m := &tgMessage{From: cust, Chat: tgChat{ID: 555}}
	m.Photo = append(m.Photo, struct {
		FileID string `json:"file_id"`
	}{"small"}, struct {
		FileID string `json:"file_id"`
	}{"BIG"})
	msg(m)
	oid := a.store.Get().Shop.Orders[0].ID
	if !ft.find("sendPhoto 100") || !ft.find("oa:ok:"+oid) {
		t.Fatalf("admin should get the receipt: %v", ft.calls)
	}
	if o := a.store.Get().Shop.Orders[0]; o.State != ordPending || o.Receipt != "BIG" || len(o.Msgs) != 1 {
		t.Fatalf("pending order: %+v", o)
	}
	// a customer cannot approve
	cb(cust, "oa:ok:"+oid)
	if a.store.Get().Shop.Orders[0].State != ordPending {
		t.Fatal("customer approved own order")
	}
	ft.reset()
	// the admin approves: user made, customer gets the link, admin copy edited
	cb(tgUser{ID: 100}, "oa:ok:"+oid)
	st = a.store.Get()
	o := st.Shop.Orders[0]
	if o.State != ordDone || o.User == "" {
		t.Fatalf("approved order: %+v", o)
	}
	u := st.User(o.User)
	if u == nil || u.TgID != 555 || u.Limit != 50*gib || u.Expiry == 0 {
		t.Fatalf("user: %+v", u)
	}
	if !ft.find("sendMessage 555") || !ft.find("editMessageCaption 100") || !ft.find(u.Token) {
		t.Fatalf("delivery: %v", ft.calls)
	}
	// approving twice does nothing
	if _, err := a.shopDecide(oid, true, 100); err == nil {
		t.Fatal("second approve should fail")
	}
	// my services + renew
	cb(cust, "cu:"+u.ID)
	cb(cust, "cn:"+u.ID)
	cb(cust, "cp:p1:"+u.ID)
	m2 := &tgMessage{From: cust, Chat: tgChat{ID: 555}}
	m2.Document = &struct {
		FileID string `json:"file_id"`
	}{"DOC"}
	msg(m2)
	var rid string
	for _, x := range a.store.Get().Shop.Orders {
		if x.Renew == u.ID {
			rid = x.ID
		}
	}
	if rid == "" {
		t.Fatal("renew order missing")
	}
	exp0 := u.Expiry
	if _, err := a.shopDecide(rid, true, 0); err != nil {
		t.Fatal(err)
	}
	u2 := a.store.Get().User(u.ID)
	if u2.Expiry != exp0+30*86400 || len(a.store.Get().Users) != 1 {
		t.Fatalf("renew: %d -> %d, users %d", exp0, u2.Expiry, len(a.store.Get().Users))
	}
	// someone else cannot see or renew this service
	ft.reset()
	other := tgUser{ID: 777, FirstName: "X"}
	cb(other, "cu:"+u.ID)
	cb(other, "cp:p1:"+u.ID)
	if ft.find(u.Token) || len(a.store.Get().Shop.Orders) != 2 {
		t.Fatalf("foreign access: %v", ft.calls)
	}
	// trial once
	cb(other, "ct")
	cb(other, "ct")
	n := 0
	for _, x := range a.store.Get().Users {
		if x.TgID == 777 {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("trial users: %d", n)
	}
	// reject
	cb(other, "cp:p1")
	m3 := &tgMessage{From: other, Chat: tgChat{ID: 777}}
	m3.Photo = m.Photo
	msg(m3)
	var xid string
	for _, x := range a.store.Get().Shop.Orders {
		if x.Tg == 777 && x.State == ordPending {
			xid = x.ID
		}
	}
	ft.reset()
	cb(tgUser{ID: 100}, "oa:no:"+xid)
	if a.store.Get().Shop.Order(xid).State != ordRejected || !ft.find("sendMessage 777") {
		t.Fatal("reject")
	}
	// backup to the admin
	ft.reset()
	if err := a.tgSendBackup([]int64{100}); err != nil || !ft.find("sendDocument 100") {
		t.Fatalf("backup: %v %v", err, ft.calls)
	}
	// shop off: the customer gets their id as before
	_ = a.store.Update(func(s *State) error { s.Shop.On = false; return nil })
	ft.reset()
	msg(&tgMessage{From: other, Chat: tgChat{ID: 777}, Text: "hi"})
	if !ft.find("777") || ft.find(`"cb"`) {
		t.Fatalf("shop off: %v", ft.calls)
	}
}

func TestMoney(t *testing.T) {
	if money(1500000, "T") != "1,500,000 T" || money(999, "") != "999" || money(1000, "") != "1,000" {
		t.Error(money(1500000, "T"), money(999, ""))
	}
}
