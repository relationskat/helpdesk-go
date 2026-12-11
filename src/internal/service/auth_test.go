package service

import (
	"errors"
	"testing"
	"time"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
)

func TestLoginDoesNotStoreSessionForWrongPassword(t *testing.T) {
	a := NewAuth(map[string]Account{
		"anna": {User: domain.User{ID: 1, Role: domain.RoleRequester}},
	}, time.Now)

	token, _, err := a.Login("anna", "wrong")
	if !errors.Is(err, ErrInvalidCredentials) || token != "" || len(a.sessions) != 0 {
		t.Fatalf("invalid login: err=%v, has token=%t, session count=%d", err, token != "", len(a.sessions))
	}
}
