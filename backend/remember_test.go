package main

import (
	"encoding/json"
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
