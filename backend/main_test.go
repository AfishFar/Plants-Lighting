package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (*server, string, string) {
	t.Helper()
	dir := t.TempDir()
	if e := initializeCredentials(dir); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "owner-credentials.txt"))
	if e != nil {
		t.Fatal(e)
	}
	var pass, token string
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "password=") {
			pass = strings.TrimPrefix(line, "password=")
		}
		if strings.HasPrefix(line, "device_token=") {
			token = strings.TrimPrefix(line, "device_token=")
		}
	}
	path := filepath.Join(dir, "auth.json")
	return &server{auth: newAuth(path), origin: "https://lighting.mintech64.pro", path: filepath.Join(dir, "snapshot.json"), pending: map[string]time.Time{}, subscribers: map[chan any]struct{}{}}, pass, token
}
func request(s *server, method, path, body, ip, origin, csrf string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Lighting-Client-IP", ip)
	r.Header.Set("Origin", origin)
	r.Header.Set("X-CSRF-Token", csrf)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, r)
	return w
}
func loginTest(t *testing.T, s *server, pass, ip string) (*http.Cookie, string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"password": pass})
	w := request(s, "POST", "/api/login", string(b), ip, s.origin, "", nil)
	if w.Code != 200 {
		t.Fatalf("login status %d", w.Code)
	}
	var v map[string]string
	json.Unmarshal(w.Body.Bytes(), &v)
	return w.Result().Cookies()[0], v["csrf"]
}
func TestSecurity(t *testing.T) {
	s, pass, _ := fixture(t)
	if w := request(s, "POST", "/api/command", `{"channel":"plant","on":true}`, "1.1.1.1", s.origin, "", nil); w.Code != 401 {
		t.Fatal(w.Code)
	}
	for i := 0; i < 5; i++ {
		w := request(s, "POST", "/api/login", `{"password":"wrong"}`, "1.1.1.1", s.origin, "", nil)
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
	if w := request(s, "POST", "/api/login", `{"password":"wrong"}`, "1.1.1.1", s.origin, "", nil); w.Code != 429 {
		t.Fatal(w.Code)
	}
	cookie, csrf := loginTest(t, s, pass, "2.2.2.2")
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie flags")
	}
	if w := request(s, "POST", "/api/command", `{}`, "2.2.2.2", "https://evil.example", csrf, cookie); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request(s, "POST", "/api/command", `{}`, "2.2.2.2", s.origin, "wrong", cookie); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request(s, "POST", "/api/logout", `{}`, "2.2.2.2", s.origin, csrf, cookie); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := request(s, "GET", "/api/state", "", "2.2.2.2", "", "", cookie); w.Code != 401 {
		t.Fatal(w.Code)
	}
	cookie, _ = loginTest(t, s, pass, "2.2.2.2")
	s.auth.now = func() time.Time { return time.Now().Add(31 * time.Minute) }
	if w := request(s, "GET", "/api/state", "", "2.2.2.2", "", "", cookie); w.Code != 401 {
		t.Fatal(w.Code)
	}
}
func TestPeriodAndAtomicFile(t *testing.T) {
	for _, p := range []Schedule{{Start: "17:00", End: "07:00"}, {Start: "07:00", End: "07:00"}, {Start: "25:00", End: "26:00"}, {Start: "7:00", End: "17:00"}} {
		if validPeriod(p) {
			t.Fatal("invalid period accepted")
		}
	}
	if !validPeriod(Schedule{Start: "07:01", End: "17:02"}) {
		t.Fatal("valid period rejected")
	}
	path := filepath.Join(t.TempDir(), "state.json")
	now := time.Now().UTC()
	s := Snapshot{Schedule: Schedule{Start: "07:00", End: "17:00"}, LastContact: now}
	if e := saveSnapshot(path, &s); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(path)
	if e := saveSnapshot(filepath.Join(path, "missing"), &s); e == nil {
		t.Fatal("expected failure")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("old state changed")
	}
}
