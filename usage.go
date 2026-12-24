package main

// Daily traffic history for the user dashboard (v0.3.0).
//
// Upstream panels only report a running total (upload+download). SubMaster
// takes a snapshot of each user's total at most once an hour (when the
// subscription is fetched or the dashboard opened, and by an hourly ticker),
// adds the growth since the previous snapshot to the day of the new one, and
// keeps the per-day sums in usage.json (separate from data.json, written
// atomically). A total that goes down (upstream reset, a source left the
// user's set) is a new baseline: nothing is added for it.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	usageEvery    = time.Hour // at most one snapshot per user per hour
	usageKeepDays = 100       // days of history kept (chart shows up to 90)
)

type userUsage struct {
	Last  int64            `json:"last"`          // cumulative bytes at the last snapshot
	LastT int64            `json:"lastT"`         // unix time of the last snapshot
	Sig   string           `json:"sig,omitempty"` // sources the total came from
	Days  map[string]int64 `json:"days"`          // "2006-01-02" (server local) -> bytes
}

type UsageStore struct {
	mu    sync.Mutex
	path  string
	users map[string]*userUsage
	dirty bool
	loc   *time.Location
}

func OpenUsage(dir string) *UsageStore {
	u := &UsageStore{path: filepath.Join(dir, "usage.json"), users: map[string]*userUsage{}, loc: time.Local}
	if b, err := os.ReadFile(u.path); err == nil {
		_ = json.Unmarshal(b, &u.users)
	}
	for _, x := range u.users {
		if x.Days == nil {
			x.Days = map[string]int64{}
		}
	}
	return u
}

func (u *UsageStore) day(t time.Time) string { return t.In(u.loc).Format("2006-01-02") }

// Record notes a user's cumulative traffic (upload+download) at time now.
// sig names the sources the total came from; when it changes the total is
// a new baseline. It reports whether a snapshot was taken.
func (u *UsageStore) Record(userID string, total int64, sig string, now time.Time) bool {
	if u == nil || userID == "" || total < 0 {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	x := u.users[userID]
	if x == nil {
		x = &userUsage{Days: map[string]int64{}}
		u.users[userID] = x
	} else if x.LastT > 0 && now.Unix()-x.LastT < int64(usageEvery/time.Second) {
		return false
	}
	if x.LastT > 0 && x.Sig == sig && total >= x.Last {
		if d := total - x.Last; d > 0 {
			x.Days[u.day(now)] += d
		}
	}
	x.Last, x.LastT, x.Sig = total, now.Unix(), sig
	u.prune(x, now)
	u.dirty = true
	return true
}

func (u *UsageStore) prune(x *userUsage, now time.Time) {
	cut := u.day(now.AddDate(0, 0, -usageKeepDays))
	for k := range x.Days {
		if k < cut {
			delete(x.Days, k)
		}
	}
}

// Daily returns n per-day sums ending today (oldest first) and their dates.
// Days before the history began are 0.
func (u *UsageStore) Daily(userID string, n int, now time.Time) ([]int64, []time.Time) {
	vals, days := make([]int64, n), make([]time.Time, n)
	if u == nil {
		return vals, days
	}
	now = now.In(u.loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, u.loc)
	u.mu.Lock()
	x := u.users[userID]
	for i := 0; i < n; i++ {
		d := today.AddDate(0, 0, i-n+1)
		days[i] = d
		if x != nil {
			vals[i] = x.Days[d.Format("2006-01-02")]
		}
	}
	u.mu.Unlock()
	return vals, days
}

// Forget drops users that no longer exist.
func (u *UsageStore) Forget(keep map[string]bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for id := range u.users {
		if !keep[id] {
			delete(u.users, id)
			u.dirty = true
		}
	}
}

// Flush writes usage.json when something changed.
func (u *UsageStore) Flush() error {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	if !u.dirty {
		u.mu.Unlock()
		return nil
	}
	b, err := json.Marshal(u.users)
	u.dirty = false
	u.mu.Unlock()
	if err != nil {
		return err
	}
	return writeAtomic(u.path, b, 0o600)
}

func usageSig(used []string) string {
	s := append([]string(nil), used...)
	sort.Strings(s)
	return strings.Join(s, ",")
}

// recordUsage snapshots one user's total (called whenever userinfo is
// computed for them).
func (a *App) recordUsage(u *User, used []string, info *UserInfo) {
	if a.usage == nil || info == nil {
		return
	}
	sig := u.InfoMode
	if u.hasNodes() && !strings.HasPrefix(u.InfoMode, "src:") {
		sig = "nodes"
	} else if u.InfoMode == "sum" {
		sig += ":" + usageSig(used)
	}
	a.usage.Record(u.ID, info.Upload+info.Download, sig, time.Now())
}

// usageLoop: an hourly snapshot of every enabled user, and a flush of
// usage.json every minute when it changed.
func (a *App) usageLoop() {
	time.Sleep(2 * time.Minute) // let the sources load first
	last := time.Time{}
	for {
		if time.Since(last) >= usageEvery {
			last = time.Now()
			st := a.store.Get()
			keep := map[string]bool{}
			nums := a.numbers(st)
			for _, u := range st.Users {
				keep[u.ID] = true
				if !u.Enabled {
					continue
				}
				_, used := a.BuildUser(st, u, nums)
				a.recordUsage(u, used, a.userInfoFor(u, used))
			}
			a.usage.Forget(keep)
		}
		_ = a.usage.Flush()
		time.Sleep(time.Minute)
	}
}
