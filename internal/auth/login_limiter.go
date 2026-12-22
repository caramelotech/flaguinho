package auth

import (
	"crypto/sha256"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	maxLoginAttempts = 5
	loginWindow      = time.Minute
)

type loginAttempts struct {
	count   int
	expires time.Time
}

// loginLimiter limita tentativas por IP e email, para que errar a senha de uma
// conta não bloqueie o dono dela em outro endereço.
// shortcut: contagem em memória, por instância; mover para o banco se houver várias réplicas.
type loginLimiter struct {
	mu        sync.Mutex
	attempts  map[[sha256.Size]byte]loginAttempts
	nextSweep time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{attempts: map[[sha256.Size]byte]loginAttempts{}}
}

func loginKey(r *http.Request, email string) [sha256.Size]byte {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return sha256.Sum256([]byte(ip + "\x00" + email))
}

// allow conta a tentativa antes de a senha ser verificada, senão requisições
// simultâneas passariam do limite.
func (l *loginLimiter) allow(key [sha256.Size]byte) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if now.After(l.nextSweep) {
		for k, a := range l.attempts {
			if now.After(a.expires) {
				delete(l.attempts, k)
			}
		}
		l.nextSweep = now.Add(loginWindow)
	}

	a, ok := l.attempts[key]
	if !ok || now.After(a.expires) {
		a = loginAttempts{expires: now.Add(loginWindow)}
	}
	if a.count >= maxLoginAttempts {
		return false
	}
	a.count++
	l.attempts[key] = a
	return true
}

func (l *loginLimiter) reset(key [sha256.Size]byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
