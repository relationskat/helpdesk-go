package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
)

const PasswordIterations = 600_000

const sessionTTL = time.Hour

var ErrInvalidCredentials = errors.New("invalid credentials")

type Account struct {
	User         domain.User
	Salt         [16]byte
	PasswordHash [32]byte
}

type session struct {
	user      domain.User
	expiresAt time.Time
}

type Auth struct {
	accounts map[string]Account
	now      func() time.Time
	mu       sync.Mutex
	sessions map[[32]byte]session
}

func NewAuth(accounts map[string]Account, now func() time.Time) *Auth {
	return &Auth{accounts: accounts, now: now, sessions: make(map[[32]byte]session)}
}

func (a *Auth) Login(username, password string) (string, domain.User, error) {
	account, exists := a.accounts[username]
	// Do the same password derivation for unknown usernames.
	digest, err := pbkdf2.Key(sha256.New, password, account.Salt[:], PasswordIterations, sha256.Size)
	if err != nil {
		return "", domain.User{}, err
	}
	if subtle.ConstantTimeCompare(digest, account.PasswordHash[:]) != 1 || !exists {
		return "", domain.User{}, ErrInvalidCredentials
	}

	var rawToken [32]byte
	if _, err := rand.Read(rawToken[:]); err != nil {
		return "", domain.User{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	for key, existing := range a.sessions {
		if !now.Before(existing.expiresAt) {
			delete(a.sessions, key)
		}
	}
	a.sessions[sha256.Sum256(rawToken[:])] = session{user: account.User, expiresAt: now.Add(sessionTTL)}
	return hex.EncodeToString(rawToken[:]), account.User, nil
}

func (a *Auth) Authenticate(token string) (domain.User, bool) {
	var rawToken [32]byte
	if len(token) != hex.EncodedLen(len(rawToken)) {
		return domain.User{}, false
	}
	if _, err := hex.Decode(rawToken[:], []byte(token)); err != nil {
		return domain.User{}, false
	}
	key := sha256.Sum256(rawToken[:])

	a.mu.Lock()
	defer a.mu.Unlock()
	current, exists := a.sessions[key]
	if !exists {
		return domain.User{}, false
	}
	if !a.now().Before(current.expiresAt) {
		delete(a.sessions, key)
		return domain.User{}, false
	}
	return current.user, true
}
