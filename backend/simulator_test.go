package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A scripted ESP32 peer. The test drives monotonic device time independently
// of the server's real heartbeat and confirmation deadlines.
type esp struct {
	t       *testing.T
	c       *websocket.Conn
	session uint64
	state   Snapshot
	now     time.Duration
	issued  map[uint64]time.Duration
}
type rig struct {
	t                 *testing.T
	s                 *server
	ts                *httptest.Server
	cookie            *http.Cookie
	csrf, token, pass string
	events            *bufio.Scanner
}

func setup(t *testing.T) *rig {
	s, p, k := fixture(t)
	r := &rig{t: t, s: s, token: k, pass: p}
	r.start()
	return r
}
func (r *rig) start() {
	r.ts = httptest.NewTLSServer(r.s.routes())
	r.t.Cleanup(r.ts.Close)
	r.cookie, r.csrf = loginTest(r.t, r.s, r.pass, "192.0.2.1")
	req, _ := http.NewRequest("GET", r.ts.URL+"/api/events", nil)
	req.AddCookie(r.cookie)
	client := r.ts.Client()
	client.Timeout = 35 * time.Second
	res, e := client.Do(req)
	if e != nil {
		r.t.Fatal(e)
	}
	r.t.Cleanup(func() { res.Body.Close() })
	r.events = bufio.NewScanner(res.Body)
}

type event struct {
	Type, Key, ID   string
	CurrentRevision *uint32
	LastContact     time.Time
	Data            struct {
		Online    bool
		Snapshot  *Snapshot
		Freshness string
	}
}

func (r *rig) next(kind string) event {
	r.t.Helper()
	for r.events.Scan() {
		line := r.events.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev event
		if json.Unmarshal([]byte(line[6:]), &ev) != nil || ev.Type != kind {
			r.t.Fatalf("expected %s, got %s", kind, ev.Type)
		}
		return ev
	}
	r.t.Fatalf("missing %s: %v", kind, r.events.Err())
	return event{}
}
func (r *rig) dial(token string, status int) *websocket.Conn {
	d := websocket.Dialer{TLSClientConfig: r.ts.Client().Transport.(*http.Transport).TLSClientConfig, HandshakeTimeout: 3 * time.Second}
	h := http.Header{}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	c, res, e := d.Dial("wss"+r.ts.URL[5:]+"/ws/device", h)
	if res == nil || res.StatusCode != status {
		r.t.Fatalf("expected upgrade status %d: %v", status, e)
	}
	if c != nil {
		r.t.Cleanup(func() { c.Close() })
	} else {
		res.Body.Close()
	}
	return c
}
func (r *rig) connect() *esp {
	a := &esp{t: r.t, c: r.dial(r.token, 101), issued: map[uint64]time.Duration{}, state: Snapshot{ClockValid: true, Schedule: Schedule{Start: "07:00", End: "17:00"}}}
	a.session = a.read("hello").Session
	if a.session == 0 {
		r.t.Fatal("zero session")
	}
	a.read("state_request")
	if r.next("state").Data.Online {
		r.t.Fatal("online before snapshot")
	}
	return a
}
func (a *esp) read(kind string) Message {
	a.t.Helper()
	a.c.SetReadDeadline(time.Now().Add(8 * time.Second))
	var m Message
	if e := a.c.ReadJSON(&m); e != nil {
		a.t.Fatal(e)
	}
	if m.Type != kind || m.Version != 1 || a.session != 0 && m.Session != a.session {
		a.t.Fatalf("expected %s got %s or wrong session", kind, m.Type)
	}
	return m
}
func (a *esp) send(m Message) {
	m.Session = a.session
	m.Version = 1
	if e := a.c.WriteJSON(m); e != nil {
		a.t.Fatal(e)
	}
}
func (a *esp) ticket(n uint64) {
	a.issued[n] = a.now
	a.send(Message{Type: "ticket", Ticket: n})
}
func (a *esp) sync(r *rig) string {
	a.send(Message{Type: "snapshot", Snapshot: &a.state})
	ev := r.next("state")
	if !ev.Data.Online || ev.Data.Snapshot == nil || ev.Data.Snapshot.LastContact.IsZero() {
		a.t.Fatal("missing fresh snapshot")
	}
	return ev.Data.Freshness
}
func (a *esp) apply(m Message) string {
	issued, ok := a.issued[m.Ticket]
	if !ok || m.Session != a.session || a.now-issued >= 5*time.Second || a.now < issued {
		return "rejected"
	}
	if m.Type == "schedule" {
		if m.ExpectedRevision != a.state.Schedule.Revision || m.Schedule == nil {
			return "rejected"
		}
		a.state.Schedule = Schedule{Start: m.Schedule.Start, End: m.Schedule.End, Revision: m.ExpectedRevision + 1}
	} else {
		o := &a.state.Plant
		if m.Channel == "room" {
			o = &a.state.Room
		}
		if o.Revision != m.ExpectedRevision || m.On == nil || *m.On && (a.state.SafeMode || m.Channel == "plant" && !a.state.ClockValid) {
			return "rejected"
		}
		o.On = *m.On
		o.Revision++
	}
	return "applied"
}
func (r *rig) post(key, channel string, rev int, status int) string {
	body := map[string]any{"freshness": key, "revision": rev}
	path := "/api/command"
	if strings.Contains(channel, "-") {
		pair := strings.Split(channel, "-")
		path = "/api/schedule"
		body["schedule"] = map[string]string{"start": pair[0], "end": pair[1]}
	} else {
		body["channel"] = channel
		body["on"] = true
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", r.ts.URL+path, bytes.NewReader(b))
	if err != nil {
		r.t.Fatal(err)
	}
	req.AddCookie(r.cookie)
	req.Header.Set("Origin", r.s.origin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", r.csrf)
	w, err := r.ts.Client().Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer w.Body.Close()
	if w.StatusCode != status {
		r.t.Fatalf("expected %d got %d", status, w.StatusCode)
	}
	if status != 200 {
		return ""
	}
	var v struct{ ID, Status string }
	if json.NewDecoder(w.Body).Decode(&v) != nil || v.ID == "" || v.Status != "pending" {
		r.t.Fatal("missing pending")
	}
	return v.ID
}
func (a *esp) confirm(r *rig, m Message, id, want string) {
	if m.ID != id || a.apply(m) != want {
		a.t.Fatal("unexpected device decision or ID")
	}
	revision := uint32(0)
	a.send(Message{Type: want, ID: id, CurrentRevision: &revision})
	ev := r.next(want)
	if ev.ID != id || ev.CurrentRevision == nil || *ev.CurrentRevision != 0 {
		a.t.Fatal("wrong confirmation")
	}
	a.read("state_request")
	a.sync(r)
}
