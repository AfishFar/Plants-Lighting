package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

//go:embed web/*
var assets embed.FS

type Message struct {
	Version          int       `json:"version"`
	Type             string    `json:"type"`
	Session          uint64    `json:"session,omitempty"`
	Ticket           uint64    `json:"ticket,omitempty"`
	ID               string    `json:"id,omitempty"`
	Channel          string    `json:"channel,omitempty"`
	On               *bool     `json:"on,omitempty"`
	Schedule         *Schedule `json:"schedule,omitempty"`
	Snapshot         *Snapshot `json:"snapshot,omitempty"`
	ExpectedRevision uint64    `json:"expectedRevision"`
	Reason           string    `json:"reason,omitempty"`
	CurrentRevision  *uint32   `json:"currentRevision,omitempty"`
}
type grant struct {
	key    string
	ticket uint64
	at     time.Time
}
type device struct {
	conn    *websocket.Conn
	session uint64
	ticket  uint64
	grants  []grant
	ready   bool
	write   sync.Mutex
}

func (d *device) send(m Message) error {
	d.write.Lock()
	defer d.write.Unlock()
	d.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return d.conn.WriteJSON(m)
}

type server struct {
	mu           sync.Mutex
	auth         *auth
	origin, path string
	snap         *Snapshot
	device       *device
	pending      map[string]time.Time
	subscribers  map[chan any]struct{}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", 400)
		return false
	}
	return true
}
func (s *server) viewLocked() any {
	v := map[string]any{"online": s.device != nil && s.device.ready, "snapshot": s.snap}
	if d := s.device; d != nil && d.ready && len(d.grants) > 0 {
		g := d.grants[len(d.grants)-1]
		if time.Since(g.at) < 5*time.Second {
			v["freshness"] = g.key
		}
	}
	return v
}
func (s *server) broadcastLocked(v any) {
	for ch := range s.subscribers {
		select {
		case ch <- v:
		default:
			close(ch)
			delete(s.subscribers, ch)
		}
	}
}
func (s *server) publishLocked() {
	s.broadcastLocked(map[string]any{"type": "state", "data": s.viewLocked()})
}
func (s *server) protect(w http.ResponseWriter, r *http.Request, mutating bool) bool {
	sess, ok := s.auth.current(r)
	if !ok {
		http.Error(w, "unauthorized", 401)
		return false
	}
	if mutating && (r.Header.Get("Origin") != s.origin || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(sess.csrf)) != 1) {
		http.Error(w, "forbidden", 403)
		return false
	}
	return true
}
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != s.origin {
			http.Error(w, "forbidden", 403)
			return
		}
		var body struct {
			Password string `json:"password"`
			Remember bool   `json:"remember"`
		}
		if !decode(w, r, &body) {
			return
		}
		if len(body.Password) > 1024 {
			http.Error(w, "invalid request", 400)
			return
		}
		s.auth.login(w, r, body.Password, body.Remember)
	})
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if !s.protect(w, r, true) {
			return
		}
		c, _ := r.Cookie("__Host-lighting")
		s.auth.mu.Lock()
		oldSession, hadSession := s.auth.sessions[c.Value]
		oldRemembered, hadRemembered := s.auth.remembered[rememberKey(c.Value)]
		delete(s.auth.sessions, c.Value)
		delete(s.auth.remembered, rememberKey(c.Value))
		if err := s.auth.saveRemembered(); err != nil {
			if hadSession {
				s.auth.sessions[c.Value] = oldSession
			}
			if hadRemembered {
				s.auth.remembered[rememberKey(c.Value)] = oldRemembered
			}
			s.auth.mu.Unlock()
			http.Error(w, "session storage unavailable", 503)
			return
		}
		s.auth.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "__Host-lighting", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.auth.current(r)
		if !ok {
			http.Error(w, "unauthorized", 401)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		writeJSON(w, map[string]any{"csrf": sess.csrf, "remembered": s.auth.isRemembered(r), "state": s.viewLocked()})
	})
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("POST /api/command", s.command)
	mux.HandleFunc("POST /api/schedule", s.command)
	mux.HandleFunc("GET /ws/device", s.deviceWS)
	web, _ := fs.Sub(assets, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))
	// Serve only the embedded web directory at the root.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if r.URL.Path != "/" && r.URL.Path != "/app.js" && r.URL.Path != "/style.css" && !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/ws/device" {
			http.NotFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	if !s.protect(w, r, false) {
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	ch := make(chan any, 32)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	initial := s.viewLocked()
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.subscribers, ch); s.mu.Unlock() }()
	send := func(v any) bool {
		b, e := json.Marshal(v)
		if e != nil {
			return false
		}
		_, e = fmt.Fprintf(w, "data: %s\n\n", b)
		fl.Flush()
		return e == nil
	}
	if !send(map[string]any{"type": "state", "data": initial}) {
		return
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case v, open := <-ch:
			if !open || !s.auth.validWithoutTouch(r) || !send(v) {
				return
			}
		case <-ticker.C:
			if !s.auth.validWithoutTouch(r) {
				return
			}
			if _, e := io.WriteString(w, ": keepalive\n\n"); e != nil {
				return
			}
			fl.Flush()
		}
	}
}
func (s *server) command(w http.ResponseWriter, r *http.Request) {
	if !s.protect(w, r, true) {
		return
	}
	var req struct {
		Channel   string    `json:"channel"`
		On        *bool     `json:"on"`
		Schedule  *Schedule `json:"schedule"`
		Revision  *uint64   `json:"revision"`
		Freshness string    `json:"freshness"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Revision == nil {
		http.Error(w, "missing revision", 400)
		return
	}
	m := Message{Version: 1, ID: randomString(), ExpectedRevision: *req.Revision}
	if r.URL.Path == "/api/command" {
		if (req.Channel != "plant" && req.Channel != "room") || req.On == nil || req.Schedule != nil {
			http.Error(w, "invalid command", 400)
			return
		}
		m.Type = "command"
		m.Channel = req.Channel
		m.On = req.On
	} else {
		if req.Schedule == nil || !validPeriod(*req.Schedule) || req.On != nil || req.Channel != "" {
			http.Error(w, "invalid schedule", 400)
			return
		}
		m.Type = "schedule"
		m.Schedule = req.Schedule
	}
	s.mu.Lock()
	d := s.device
	if d != nil && d.ready {
		for _, g := range d.grants {
			if req.Freshness == g.key && time.Since(g.at) < 5*time.Second {
				m.Ticket = g.ticket
				break
			}
		}
	}
	if m.Ticket == 0 {
		s.mu.Unlock()
		http.Error(w, "offline", 409)
		return
	}
	if len(s.pending) >= 128 {
		s.mu.Unlock()
		http.Error(w, "busy", 429)
		return
	}
	m.Session = d.session

	s.pending[m.ID] = time.Now()
	// Keep connection replacement serialized with the send.
	err := d.send(m)
	if err != nil {
		delete(s.pending, m.ID)
		s.mu.Unlock()
		http.Error(w, "unavailable", 503)
		return
	}
	s.mu.Unlock()
	time.AfterFunc(5*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.pending[m.ID]; ok {
			delete(s.pending, m.ID)
			s.broadcastLocked(map[string]any{"type": "unconfirmed", "id": m.ID})
			if s.device == d {
				_ = d.send(Message{Version: 1, Type: "state_request", Session: d.session})
			}
		}
	})
	writeJSON(w, map[string]string{"id": m.ID, "status": "pending"})
}
func (s *server) abandonLocked() {
	for id := range s.pending {
		s.broadcastLocked(map[string]any{"type": "unconfirmed", "id": id})
		delete(s.pending, id)
	}
}
func (s *server) deviceWS(w http.ResponseWriter, r *http.Request) {
	initial, e := loadCredentials(s.auth.path)
	if e != nil || !deviceOK(r, initial) {
		http.Error(w, "unauthorized", 401)
		return
	}
	up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "" }}
	conn, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	// 48-bit identifiers are exactly representable in browser JSON.
	b := randomBytes(6)
	var id uint64
	for _, v := range b {
		id = id<<8 | uint64(v)
	}
	if id == 0 {
		id = 1
	}
	d := &device{conn: conn, session: id}
	s.mu.Lock()
	if old := s.device; old != nil {
		s.abandonLocked()
		_ = old.conn.Close()
	}
	s.device = d
	s.publishLocked()
	s.mu.Unlock()
	defer func() {
		conn.Close()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.device == d {
			s.device = nil
			s.abandonLocked()
			s.publishLocked()
		}
	}()
	if d.send(Message{Version: 1, Type: "hello", Session: id}) != nil {
		return
	}
	if d.send(Message{Version: 1, Type: "state_request", Session: id}) != nil {
		return
	}
	conn.SetReadLimit(16384)
	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	conn.SetPongHandler(func(string) error {
		if ignorePong() {
			return nil
		}
		return conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	})
	done := make(chan struct{})
	defer close(done)
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				current, e := loadCredentials(s.auth.path)
				if e != nil || subtle.ConstantTimeCompare(initial.DeviceHash, current.DeviceHash) != 1 {
					conn.Close()
					return
				}
				if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(3*time.Second)) != nil {
					conn.Close()
					return
				}
			}
		}
	}()
	for {
		var m Message
		if conn.ReadJSON(&m) != nil || m.Version != 1 || m.Session != id {
			return
		}
		s.mu.Lock()
		if s.device != d {
			s.mu.Unlock()
			return
		}
		switch m.Type {
		case "ticket":
			if m.Ticket > d.ticket {
				d.ticket = m.Ticket
				d.grants = append(d.grants, grant{randomString(), m.Ticket, time.Now()})
				if len(d.grants) > 5 {
					d.grants = d.grants[1:]
				}
				if d.ready {
					// Keep snapshots immutable once queued for event-stream readers.
					// A valid ticket is authenticated device contact even if outputs
					// have not changed. Persist before exposing the new timestamp.
					next := *s.snap
					next.LastContact = time.Now().UTC()
					if saveSnapshot(s.path, &next) != nil {
						s.mu.Unlock()
						return
					}
					s.snap = &next
					s.broadcastLocked(map[string]any{"type": "freshness", "key": d.grants[len(d.grants)-1].key, "lastContact": next.LastContact})
				}
			}
		case "snapshot":
			if m.Snapshot == nil || !validPeriod(m.Snapshot.Schedule) {
				s.mu.Unlock()
				return
			}
			m.Snapshot.LastContact = time.Now().UTC()
			if saveSnapshot(s.path, m.Snapshot) != nil {
				s.mu.Unlock()
				return
			}
			s.snap = m.Snapshot
			d.ready = true
			s.publishLocked()
		case "applied", "rejected":
			if m.Type == "applied" && discardApplied() {
				s.mu.Unlock()
				continue
			}
			if sent, ok := s.pending[m.ID]; ok {
				delete(s.pending, m.ID)
				if time.Since(sent) >= 5*time.Second {
					m.Type = "unconfirmed"
					m.Reason = ""
				}
				s.broadcastLocked(map[string]any{"type": m.Type, "id": m.ID, "reason": m.Reason, "currentRevision": m.CurrentRevision})
				_ = d.send(Message{Version: 1, Type: "state_request", Session: id})
			}
		default:
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
}
func main() {
	socket := flag.String("socket", "/run/lighting/backend.sock", "Unix socket")
	state := flag.String("state", "/var/lib/lighting/snapshot.json", "snapshot file")
	credentials := flag.String("auth", "/etc/lighting/auth.json", "credential verifier file")
	origin := flag.String("origin", "https://lighting.mintech64.pro", "allowed browser origin")
	initDir := flag.String("init-dir", "", "initialize credentials in a private directory")
	rotate := flag.String("prepare-rotation", "", "prepare password or device rotation")
	rotateDir := flag.String("rotation-dir", "", "private destination for rotation")
	flag.Parse()
	if *rotate != "" {
		if *rotateDir == "" {
			log.Fatal("rotation directory required")
		}
		if err := prepareRotation(*credentials, *rotateDir, *rotate); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *initDir != "" {
		if err := initializeCredentials(*initDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if _, err := loadCredentials(*credentials); err != nil {
		log.Fatal("invalid credential configuration")
	}
	snap, err := readSnapshot(*state)
	if err != nil {
		log.Fatal("invalid saved snapshot")
	}
	s := &server{auth: newAuth(*credentials, filepath.Join(filepath.Dir(*state), "remembered.json")), origin: *origin, path: *state, snap: snap, pending: map[string]time.Time{}, subscribers: map[chan any]struct{}{}}
	if fi, e := os.Lstat(*socket); e == nil {
		if fi.Mode()&os.ModeSocket == 0 {
			log.Fatal("socket path occupied")
		}
		c, e := net.DialTimeout("unix", *socket, time.Second)
		if e == nil {
			c.Close()
			log.Fatal("socket already in use")
		}
		if err = os.Remove(*socket); err != nil {
			log.Fatal(err)
		}
	} else if !os.IsNotExist(e) {
		log.Fatal(e)
	}
	if err = os.MkdirAll(filepath.Dir(*socket), 0750); err != nil {
		log.Fatal(err)
	}
	l, err := net.Listen("unix", *socket)
	if err != nil {
		log.Fatal(err)
	}
	if err = os.Chmod(*socket, 0660); err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	log.Print("lighting service started on Unix socket")
	log.Fatal(srv.Serve(l))
}
