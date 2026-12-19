package api

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Failed logins allowed per client in each window before it has to wait.
const (
	maxFallosLogin = 5
	ventanaLogin   = 15 * time.Minute
)

// credencialesValidas compares in constant time and refuses an empty
// password, so an unset ADMIN_PASS never opens the panel.
func credencialesValidas(user, pass, wantUser, wantPass string) bool {
	if wantPass == "" {
		return false
	}
	u := subtle.ConstantTimeCompare([]byte(user), []byte(wantUser))
	p := subtle.ConstantTimeCompare([]byte(pass), []byte(wantPass))
	return u&p == 1
}

// limiteLogin counts failed logins per client IP.
type limiteLogin struct {
	mu     sync.Mutex
	fallos map[string][]time.Time
	ahora  func() time.Time
}

func nuevoLimiteLogin() *limiteLogin {
	return &limiteLogin{fallos: map[string][]time.Time{}, ahora: time.Now}
}

// bloqueado reports whether the client used up its failures in the window.
func (l *limiteLogin) bloqueado(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recientes(ip)) >= maxFallosLogin
}

func (l *limiteLogin) fallo(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fallos[ip] = append(l.recientes(ip), l.ahora())
}

func (l *limiteLogin) exito(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fallos, ip)
}

// recientes drops failures older than the window. Called with l.mu held.
func (l *limiteLogin) recientes(ip string) []time.Time {
	desde := l.ahora().Add(-ventanaLogin)
	vivos := l.fallos[ip][:0]
	for _, t := range l.fallos[ip] {
		if t.After(desde) {
			vivos = append(vivos, t)
		}
	}
	if len(vivos) == 0 {
		delete(l.fallos, ip)
		return nil
	}
	l.fallos[ip] = vivos
	return vivos
}

// ipCliente uses X-Real-IP, which nginx sets, and falls back to the socket.
func ipCliente(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
