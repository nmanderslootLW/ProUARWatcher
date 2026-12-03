package view

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"sync"
)

// Per-start token of the loopback API, as SessionLab does it (backend/internal/server/session.go, read only, the
// approach copied): the Host check and the action header stop web pages on other sites, the token stops other local
// programs. The desktop window passes the token in TokenEnv and adds it as TokenHeader to every request it proxies; a
// browser tab gets it as an HttpOnly SameSite=Strict cookie from a one-time ticket link. The token is never written
// into the page.

// TokenHeader carries the token on requests from the desktop window.
const TokenHeader = "X-ARW-Token"

// TokenEnv is the environment variable the desktop window passes the token in.
const TokenEnv = "ARWATCHER_VIEWER_TOKEN"

// ActionHeader must be "1" on every request that changes something.
const ActionHeader = "X-ARW-Action"

const ticketParam = "arw_ticket"

type session struct {
	token   []byte
	mu      sync.Mutex
	tickets map[string]bool
}

func newSession(token string) (*session, error) {
	if len(token) < 32 {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		token = hex.EncodeToString(b)
	}
	return &session{token: []byte(token), tickets: map[string]bool{}}, nil
}

func (s *session) ticket() string {
	b := make([]byte, 16)
	rand.Read(b)
	t := hex.EncodeToString(b)
	s.mu.Lock()
	s.tickets[t] = true
	s.mu.Unlock()
	return t
}

func (s *session) redeem(t string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.tickets {
		if subtle.ConstantTimeCompare([]byte(k), []byte(t)) == 1 {
			delete(s.tickets, k)
			return true
		}
	}
	return false
}

func (s *session) valid(r *http.Request) bool {
	if v := r.Header.Get(TokenHeader); v != "" && subtle.ConstantTimeCompare([]byte(v), s.token) == 1 {
		return true
	}
	c, err := r.Cookie(cookieName(r))
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), s.token) == 1
}

func cookieName(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil {
		return "arw_session_" + port
	}
	return "arw_session"
}

func loopbackHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	return h == "127.0.0.1" || h == "localhost" || h == "[::1]" || h == "::1"
}

// gate: loopback Host, ticket links, the token on the page and every API call, the action header on changes, and
// security headers on every answer. Static assets of the bundle are served without the token (nothing secret in them).
func (s *session) gate(isAsset func(string) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if !loopbackHost(r.Host) {
			http.Error(w, "loopback only", http.StatusForbidden)
			return
		}
		if t := r.URL.Query().Get(ticketParam); t != "" && r.Method == http.MethodGet {
			if !s.redeem(t) {
				refused(w, r)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: cookieName(r), Value: string(s.token), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			h.Set("Cache-Control", "no-store")
			http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
			return
		}
		api := strings.HasPrefix(r.URL.Path, "/api/")
		if (api || !isAsset(r.URL.Path)) && !s.valid(r) {
			refused(w, r)
			return
		}
		if api && r.Method != http.MethodGet && r.Header.Get(ActionHeader) != "1" {
			http.Error(w, "missing "+ActionHeader, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func refused(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"this viewer needs its start link: start the AR Watcher viewer again","code":"session"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>AR Watcher</title></head><body>` +
		`<h1>AR Watcher</h1><p>This page needs the link the viewer opened when it started (a link works once). ` +
		`Start the viewer again.</p></body></html>`))
}
