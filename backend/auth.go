package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

type Credentials struct {
	Salt         []byte `json:"salt"`
	PasswordHash []byte `json:"passwordHash"`
	DeviceHash   []byte `json:"deviceHash"`
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}
func randomString() string { return base64.RawURLEncoding.EncodeToString(randomBytes(32)) }
func passwordHash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
}
func digest(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }
func loadCredentials(path string) (Credentials, error) {
	var c Credentials
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil || len(c.Salt) != 16 || len(c.PasswordHash) != 32 || len(c.DeviceHash) != 32 {
		return c, errors.New("invalid credentials")
	}
	return c, nil
}

// Run as administrator in a private directory. Secrets are never printed.
func initializeCredentials(dir string) error {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	password, token := randomString(), randomString()
	salt := randomBytes(16)
	c := Credentials{salt, passwordHash(password, salt), digest(token)}
	data, e := json.Marshal(c)
	if e != nil {
		return e
	}
	for name, value := range map[string][]byte{"auth.json": data, "owner-credentials.txt": []byte("password=" + password + "\ndevice_token=" + token + "\n")} {
		f, e := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(value)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

// Prepare a replacement verifier and a separately delivered random secret.
// The administrator installs auth.json atomically with the service's group.
func prepareRotation(path, dir, kind string) error {
	c, e := loadCredentials(path)
	if e != nil {
		return e
	}
	secret := randomString()
	switch kind {
	case "password":
		c.Salt = randomBytes(16)
		c.PasswordHash = passwordHash(secret, c.Salt)
	case "device":
		c.DeviceHash = digest(secret)
	default:
		return errors.New("rotation must be password or device")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	for name, value := range map[string][]byte{"auth.json": b, "replacement-secret.txt": []byte(secret + "\n")} {
		f, e := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(value)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

type session struct {
	csrf       string
	touched    time.Time
	credential string
}
type rememberedSession struct {
	CSRF       string    `json:"csrf"`
	Expires    time.Time `json:"expires"`
	Credential string    `json:"credential"`
}
type failure struct {
	times []time.Time
	until time.Time
}
type auth struct {
	mu           sync.Mutex
	sessions     map[string]session
	remembered   map[string]rememberedSession
	rememberPath string
	failures     map[string]*failure
	path         string
	now          func() time.Time
	slots        chan struct{}
}

func newAuth(path string, rememberPath ...string) *auth {
	a := &auth{sessions: map[string]session{}, remembered: map[string]rememberedSession{}, failures: map[string]*failure{}, path: path, now: time.Now, slots: make(chan struct{}, 2)}
	if len(rememberPath) > 0 {
		a.rememberPath = rememberPath[0]
		b, e := os.ReadFile(a.rememberPath)
		if e == nil {
			if json.Unmarshal(b, &a.remembered) != nil {
				panic("invalid remembered sessions")
			}
		} else if !os.IsNotExist(e) {
			panic(e)
		}
	}
	if a.remembered == nil {
		a.remembered = map[string]rememberedSession{}
	}
	return a
}
func rememberKey(id string) string { return hex.EncodeToString(digest(id)) }
func (a *auth) saveRemembered() error {
	if a.rememberPath == "" {
		return nil
	}
	dir := filepath.Dir(a.rememberPath)
	f, e := os.CreateTemp(dir, ".remember-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0600); e == nil {
		e = json.NewEncoder(f).Encode(a.remembered)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Rename(f.Name(), a.rememberPath); e != nil {
		return e
	}
	if runtime.GOOS == "windows" {
		return nil
	}
	d, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func fingerprint(c Credentials) string {
	return base64.RawURLEncoding.EncodeToString(digest(string(c.Salt) + string(c.PasswordHash)))
}
func (a *auth) source(r *http.Request) string {
	// Nginx overwrites this header on the private Unix socket.
	ip := net.ParseIP(r.Header.Get("X-Lighting-Client-IP"))
	if ip == nil {
		return ""
	}
	return ip.String()
}
func (a *auth) current(r *http.Request) (session, bool) {
	return a.lookup(r, true)
}
func (a *auth) validWithoutTouch(r *http.Request) bool {
	_, ok := a.lookup(r, false)
	return ok
}
func (a *auth) lookup(r *http.Request, touch bool) (session, bool) {
	cookie, e := r.Cookie("__Host-lighting")
	if e != nil {
		return session{}, false
	}
	c, e := loadCredentials(a.path)
	if e != nil {
		return session{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key := rememberKey(cookie.Value)
	if remembered, exists := a.remembered[key]; exists {
		if !a.now().Before(remembered.Expires) || remembered.Credential != fingerprint(c) {
			delete(a.sessions, cookie.Value)
			delete(a.remembered, key)
			return session{}, false
		}
		return session{csrf: remembered.CSRF, touched: a.now(), credential: remembered.Credential}, true
	}
	s, ok := a.sessions[cookie.Value]
	if !ok || a.now().Sub(s.touched) >= 10*time.Minute || s.credential != fingerprint(c) {
		delete(a.sessions, cookie.Value)
		return session{}, false
	}
	if touch {
		s.touched = a.now()
		a.sessions[cookie.Value] = s
	}
	return s, true
}
func (a *auth) login(w http.ResponseWriter, r *http.Request, password string, remember bool) {
	ip := a.source(r)
	if ip == "" {
		http.Error(w, "forbidden", 403)
		return
	}
	// Serialize decisions per source with the mutex through verification.
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	for key, entry := range a.remembered {
		if !now.Before(entry.Expires) {
			for id := range a.sessions {
				if rememberKey(id) == key {
					delete(a.sessions, id)
				}
			}
			delete(a.remembered, key)
		}
	}
	for k, f := range a.failures {
		if !f.until.After(now) && (len(f.times) == 0 || now.Sub(f.times[len(f.times)-1]) >= time.Minute) {
			delete(a.failures, k)
		}
	}
	for k, s := range a.sessions {
		if now.Sub(s.touched) >= 10*time.Minute {
			delete(a.sessions, k)
		}
	}
	f := a.failures[ip]
	if f != nil && f.until.After(now) {
		http.Error(w, "try later", 429)
		return
	}
	if len(a.failures) >= 4096 && f == nil {
		http.Error(w, "try later", 429)
		return
	}
	c, e := loadCredentials(a.path)
	if e != nil {
		http.Error(w, "unavailable", 503)
		return
	}
	select {
	case a.slots <- struct{}{}:
	default:
		http.Error(w, "try later", 429)
		return
	}
	match := subtle.ConstantTimeCompare(passwordHash(password, c.Salt), c.PasswordHash) == 1
	<-a.slots
	if !match {
		if f == nil {
			f = &failure{}
			a.failures[ip] = f
		}
		kept := f.times[:0]
		for _, t := range f.times {
			if now.Sub(t) < time.Minute {
				kept = append(kept, t)
			}
		}
		f.times = append(kept, now)
		if len(f.times) >= 5 {
			f.until = now.Add(time.Minute)
		}
		http.Error(w, "invalid login", 401)
		return
	}
	delete(a.failures, ip)
	if len(a.sessions) >= 4096 {
		http.Error(w, "try later", 429)
		return
	}
	id, csrf := randomString(), randomString()
	a.sessions[id] = session{csrf, now, fingerprint(c)}
	if remember && len(a.remembered) >= 4096 {
		delete(a.sessions, id)
		http.Error(w, "try later", 429)
		return
	}
	age := 0
	if remember {
		age = 30 * 24 * 3600
		a.remembered[rememberKey(id)] = rememberedSession{csrf, now.Add(30 * 24 * time.Hour), fingerprint(c)}
		if e := a.saveRemembered(); e != nil {
			delete(a.sessions, id)
			delete(a.remembered, rememberKey(id))
			http.Error(w, "session storage unavailable", 503)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: "__Host-lighting", Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: age})
	writeJSON(w, map[string]string{"csrf": csrf})
}
func deviceOK(r *http.Request, c Credentials) bool {
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	return len(h) > len(prefix) && h[:len(prefix)] == prefix && subtle.ConstantTimeCompare(digest(h[len(prefix):]), c.DeviceHash) == 1
}

func (a *auth) isRemembered(r *http.Request) bool {
	cookie, e := r.Cookie("__Host-lighting")
	if e != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.remembered[rememberKey(cookie.Value)]
	return ok
}
