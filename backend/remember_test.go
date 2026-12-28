package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRememberedLogin(t *testing.T) {
	s, pass, _ := fixture(t)
	s.auth.rememberPath = filepath.Join(filepath.Dir(s.path), "remembered.json")
	body, _ := json.Marshal(map[string]any{"password": pass, "remember": true})
	w := request(s, "POST", "/api/login", string(body), "2.2.2.2", s.origin, "", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	ck := w.Result().Cookies()[0]
	if ck.MaxAge != 30*24*3600 {
		t.Fatal("cookie max age")
	}
	fresh := newAuth(s.auth.path, s.auth.rememberPath)
	s.auth = fresh
	if w = request(s, "GET", "/api/state", "", "2.2.2.2", "", "", ck); w.Code != 200 {
		t.Fatal("remembered login lost", w.Code)
	}
	var value map[string]any
	json.Unmarshal(w.Body.Bytes(), &value)
	s.auth.mu.Lock()
	entry := s.auth.remembered[rememberKey(ck.Value)]
	entry.Expires = time.Now().Add(-time.Second)
	s.auth.remembered[rememberKey(ck.Value)] = entry
	s.auth.mu.Unlock()
	if w = request(s, "GET", "/api/state", "", "2.2.2.2", "", "", ck); w.Code != 401 {
		t.Fatal("expired login accepted")
	}
}

func TestRememberedAbsoluteExpiryWithActiveSession(t *testing.T) {
	s, pass, _ := fixture(t)
	body, _ := json.Marshal(map[string]any{"password": pass, "remember": true})
	w := request(s, "POST", "/api/login", string(body), "2.2.2.2", s.origin, "", nil)
	ck := w.Result().Cookies()[0]
	expiry := s.auth.remembered[rememberKey(ck.Value)].Expires
	s.auth.now = func() time.Time { return expiry }
	active := s.auth.sessions[ck.Value]
	active.touched = expiry
	s.auth.sessions[ck.Value] = active
	if w = request(s, "GET", "/api/state", "", "2.2.2.2", "", "", ck); w.Code != 401 {
		t.Fatal("active session bypassed absolute expiry")
	}
}

func TestRememberedLogoutPersists(t *testing.T) {
	s, pass, _ := fixture(t)
	s.auth.rememberPath = filepath.Join(filepath.Dir(s.path), "remembered.json")
	body, _ := json.Marshal(map[string]any{"password": pass, "remember": true})
	w := request(s, "POST", "/api/login", string(body), "2.2.2.2", s.origin, "", nil)
	ck := w.Result().Cookies()[0]
	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)
	if w = request(s, "POST", "/api/logout", "{}", "2.2.2.2", s.origin, result["csrf"], ck); w.Code != 204 {
		t.Fatal(w.Code)
	}
	s.auth = newAuth(s.auth.path, s.auth.rememberPath)
	if w = request(s, "GET", "/api/state", "", "2.2.2.2", "", "", ck); w.Code != 401 {
		t.Fatal("logout revived after restart")
	}
}

func TestRememberedPasswordReset(t *testing.T) {
	s, pass, _ := fixture(t)
	s.auth.rememberPath = filepath.Join(filepath.Dir(s.path), "remembered.json")
	body, _ := json.Marshal(map[string]any{"password": pass, "remember": true})
	w := request(s, "POST", "/api/login", string(body), "2.2.2.2", s.origin, "", nil)
	ck := w.Result().Cookies()[0]
	dir := t.TempDir()
	if err := prepareRotation(s.auth.path, dir, "password"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(s.auth.path, b, 0600); err != nil {
		t.Fatal(err)
	}
	s.auth = newAuth(s.auth.path, s.auth.rememberPath)
	if w = request(s, "GET", "/api/state", "", "2.2.2.2", "", "", ck); w.Code != 401 {
		t.Fatal("remembered session survived password reset")
	}
}
