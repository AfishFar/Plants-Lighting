package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestR12Heartbeat(t *testing.T) {
	t.Parallel()
	r := setup(t)
	r.next("state")
	a := r.connect()
	a.ticket(1)
	key := a.sync(r)
	start := time.Now()
	pings := 0
	a.c.SetPingHandler(func(string) error { pings++; return nil })
	a.c.SetReadDeadline(start.Add(19 * time.Second))
	if _, _, e := a.c.ReadMessage(); e == nil {
		t.Fatal("unexpected message")
	}
	elapsed := time.Since(start)
	if elapsed < 14*time.Second || elapsed > 18*time.Second || pings < 2 {
		t.Fatalf("%v, %d pings", elapsed, pings)
	}
	if r.next("state").Data.Online {
		t.Fatal("still online")
	}
	r.post(key, "plant", 0, 409)
}
func TestR13LostConfirmation(t *testing.T) {
	t.Parallel()
	r := setup(t)
	r.next("state")
	a := r.connect()
	a.ticket(1)
	key := a.sync(r)
	start := time.Now()
	id := r.post(key, "plant", 0, 200)
	m := a.read("command")
	if a.apply(m) != "applied" {
		t.Fatal("expected applied")
	}
	a.send(Message{Type: "applied", ID: "unknown"})
	if r.next("unconfirmed").ID != id || time.Since(start) < 5*time.Second {
		t.Fatal("timeout")
	}
	a.read("state_request")
	a.send(Message{Type: "applied", ID: id})
	a.sync(r)
	r.post(key, "plant", 1, 409)
	a.ticket(2)
	key = r.next("freshness").Key
	id = r.post(key, "room", 0, 200)
	a.confirm(r, a.read("command"), id, "applied")
}
func TestR14P03P04(t *testing.T) {
	r := setup(t)
	r.next("state")
	a := r.connect()
	r.post("", "plant", 0, 409)
	a.ticket(1)
	key := a.sync(r)
	a.ticket(2)
	fresh := r.next("freshness").Key
	id := r.post(key, "plant", 0, 200)
	m := a.read("command")
	if m.Ticket != 1 || m.Channel != "plant" || m.On == nil || !*m.On {
		t.Fatal("request changed")
	}
	a.state.Room.Revision++
	a.now = 4999 * time.Millisecond
	a.confirm(r, m, id, "applied")
	a.send(Message{Type: "applied", ID: id})
	id = r.post(fresh, "room", 1, 200)
	m = a.read("command")
	a.now = time.Second * 5
	a.confirm(r, m, id, "rejected")
	a.ticket(3)
	fresh = r.next("freshness").Key
	id = r.post(fresh, "plant", 1, 200)
	a.state.Plant.Revision++
	a.confirm(r, a.read("command"), id, "rejected")
	r.post(fresh, "17:00-07:00", 0, 400)
	id = r.post(fresh, "07:01-17:02", 0, 200)
	a.confirm(r, a.read("schedule"), id, "applied")
	id = r.post(fresh, "08:00-18:00", 0, 200)
	a.confirm(r, a.read("schedule"), id, "rejected")
	if a.state.Schedule.Start != "07:01" || a.state.Schedule.End != "17:02" {
		t.Fatal("stale edit")
	}
}
func TestR12R17Recovery(t *testing.T) {
	r := setup(t)
	r.next("state")
	a := r.connect()
	changed := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	a.state.Plant = Output{On: true, Revision: 3, ChangedAt: &changed}
	a.state.Room.ChangedAt = &changed
	a.ticket(1)
	key := a.sync(r)
	id := r.post(key, "room", 0, 200)
	a.read("command")
	a.c.Close()
	if r.next("unconfirmed").ID != id || r.next("state").Data.Online {
		t.Fatal("disconnect")
	}
	r.post(key, "room", 0, 409)
	r.ts.CloseClientConnections()
	r.ts.Close()
	saved, e := readSnapshot(r.s.path)
	if e != nil || saved == nil {
		t.Fatal("load failed")
	}
	r.s = &server{auth: newAuth(r.s.auth.path), path: r.s.path, origin: r.s.origin, snap: saved, pending: map[string]time.Time{}, subscribers: map[chan any]struct{}{}}
	r.start()
	v := r.next("state").Data
	if v.Online || !v.Snapshot.Plant.On || !v.Snapshot.Plant.ChangedAt.Equal(changed) || !v.Snapshot.Room.ChangedAt.Equal(changed) || v.Snapshot.Schedule != a.state.Schedule || v.Snapshot.LastContact.IsZero() {
		t.Fatal("bad recovery")
	}
	b := r.connect()
	b.ticket(1)
	newKey := b.sync(r)
	if b.session == a.session {
		t.Fatal("reused session")
	}
	r.post(key, "plant", 0, 409)
	id = r.post(newKey, "plant", 0, 200)
	b.confirm(r, b.read("command"), id, "applied")
}
func TestR15P02Rotation(t *testing.T) {
	r := setup(t)
	r.next("state")
	r.dial("", 401)
	r.dial("wrong", 401)
	for _, kind := range []string{"password", "device"} {
		dir := t.TempDir()
		if e := prepareRotation(r.s.auth.path, dir, kind); e != nil {
			t.Fatal(e)
		}
		if e := os.Rename(filepath.Join(dir, "auth.json"), r.s.auth.path); e != nil {
			t.Fatal(e)
		}
		if kind == "password" {
			if request(r.s, "GET", "/api/state", "", "192.0.2.1", "", "", r.cookie).Code != 401 {
				t.Fatal("old session survived")
			}
		} else {
			r.dial(r.token, 401)
			b, _ := os.ReadFile(filepath.Join(dir, "replacement-secret.txt"))
			r.dial(strings.TrimSpace(string(b)), 101)
		}
	}
}

func TestR12SessionTakeover(t *testing.T) {
	r := setup(t)
	r.next("state")
	a := r.connect()
	a.ticket(1)
	key := a.sync(r)
	id := r.post(key, "plant", 0, 200)
	a.read("command")
	c := r.dial(r.token, 101)
	if r.next("unconfirmed").ID != id {
		t.Fatal("pending command survived replacement")
	}
	b := &esp{t: t, c: c, issued: map[uint64]time.Duration{}, state: a.state}
	b.session = b.read("hello").Session
	b.read("state_request")
	if r.next("state").Data.Online {
		t.Fatal("online before resync")
	}
	b.send(Message{Type: "applied", ID: id})
	b.ticket(1)
	fresh := b.sync(r)
	r.post(key, "plant", 0, 409)
	for n := uint64(2); n <= 6; n++ {
		b.ticket(n)
		r.next("freshness")
	}
	r.post(fresh, "plant", 0, 409)
}

func TestR17ContactPersistence(t *testing.T) {
	r := setup(t)
	r.next("state")
	a := r.connect()
	changed := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	a.state.Plant.ChangedAt = &changed
	a.state.Room.ChangedAt = &changed
	a.ticket(1)
	a.sync(r)
	r.s.mu.Lock()
	oldPointer := r.s.snap
	before := *oldPointer
	r.s.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	a.ticket(2)
	ev := r.next("freshness")
	if !ev.LastContact.After(before.LastContact) {
		t.Fatal("freshness did not advance contact")
	}
	r.s.mu.Lock()
	current := *r.s.snap
	r.s.mu.Unlock()
	if !oldPointer.LastContact.Equal(before.LastContact) {
		t.Fatal("queued snapshot mutated")
	}
	if !current.LastContact.Equal(ev.LastContact) {
		t.Fatal("event contact mismatch")
	}
	saved, err := readSnapshot(r.s.path)
	if err != nil {
		t.Fatal(err)
	}
	before.LastContact = current.LastContact
	if !reflect.DeepEqual(before, current) || !reflect.DeepEqual(*saved, current) {
		t.Fatal("contact update changed state or was not durable")
	}
}
