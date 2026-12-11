package http_test

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func login(t *testing.T, h http.Handler, username, wantRole string) string {
	t.Helper()
	body := `{"username":"` + username + `","password":"` + username + `-lab5"}`
	response := request(h, http.MethodPost, "/login", "", body)
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("login %s: status=%d type=%q", username, response.Code, response.Header().Get("Content-Type"))
	}
	var result struct {
		Token string
		Role  string
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(result.Token)
	if result.Role != wantRole || err != nil || len(raw) != 32 {
		t.Fatalf("login %s: role=%q, want %q; token format valid=%t", username, result.Role, wantRole, err == nil && len(raw) == 32)
	}
	return result.Token
}

// T-3: FR-1 / US-1, the roles from login govern create and list.
func TestLoginAndTicketAccess(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	ilya := login(t, h, "ilya", "agent")
	maria := login(t, h, "maria", "requester")
	if anna == ilya || anna == maria || ilya == maria {
		t.Fatal("login issued duplicate tokens")
	}

	assertJSON := func(method, token, body string, status int, want string) {
		t.Helper()
		res := request(h, method, "/tickets", token, body)
		if res.Code != status || res.Body.String() != want+"\n" {
			t.Fatalf("%s /tickets: status=%d body=%q, want %d and %s", method, res.Code, res.Body.String(), status, want)
		}
	}
	const ticket = vpnTicket
	assertJSON(http.MethodGet, anna, "", http.StatusOK, `[]`)
	assertJSON(http.MethodPost, anna, vpnRequest, http.StatusCreated, ticket)
	assertJSON(http.MethodPost, ilya, `{"title":"Запрещённая заявка"}`, http.StatusForbidden, `{"error":"forbidden"}`)
	assertJSON(http.MethodGet, maria, "", http.StatusOK, `[]`)

	const second = `{"id":2,"title":"Другая заявка","description":"Другое описание","category_id":2,"author_id":3,"assignee_id":null,"status":"open"}`
	assertJSON(http.MethodPost, maria, `{"title":"Другая заявка","description":"Другое описание","category_id":2}`, http.StatusCreated, second)
	assertJSON(http.MethodGet, anna, "", http.StatusOK, `[`+ticket+`]`)
	assertJSON(http.MethodGet, maria, "", http.StatusOK, `[`+second+`]`)
	assertJSON(http.MethodGet, ilya, "", http.StatusOK, `[`+ticket+`,`+second+`]`)
}

// T-4: FR-1 / US-1, a wrong password returns no token and data remains unchanged.
func TestLoginWrongPassword(t *testing.T) {
	h := newHandler(t, time.Now)
	res := request(h, http.MethodPost, "/login", "", `{"username":"anna","password":"wrong"}`)
	if res.Code != http.StatusUnauthorized || res.Body.String() != "{\"error\":\"invalid_credentials\"}\n" {
		t.Fatalf("login failure: status=%d body=%q", res.Code, res.Body.String())
	}

	list := request(h, http.MethodGet, "/tickets", "", "")
	if list.Code != http.StatusUnauthorized || list.Body.String() != "{\"error\":\"unauthorized\"}\n" {
		t.Fatalf("unauthenticated list: status=%d body=%q", list.Code, list.Body.String())
	}
	create := request(h, http.MethodPost, "/tickets", "", `{"title":"Запрещённая заявка"}`)
	if create.Code != http.StatusUnauthorized || create.Body.String() != "{\"error\":\"unauthorized\"}\n" {
		t.Fatalf("unauthenticated create: status=%d body=%q", create.Code, create.Body.String())
	}

	agent := login(t, h, "ilya", "agent")
	queue := request(h, http.MethodGet, "/tickets", agent, "")
	if queue.Code != http.StatusOK || queue.Body.String() != "[]\n" {
		t.Fatalf("queue after rejection: status=%d body=%q, want 200 and []", queue.Code, queue.Body.String())
	}
}

// T-5: at the one-hour boundary, a previously valid token is rejected.
func TestExpiredSession(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	h := newHandler(t, func() time.Time { return now })
	token := login(t, h, "anna", "requester")

	now = now.Add(time.Hour - time.Second)
	if res := request(h, http.MethodGet, "/tickets", token, ""); res.Code != http.StatusOK {
		t.Fatalf("before expiration: status=%d, want 200", res.Code)
	}
	now = now.Add(time.Second)
	if res := request(h, http.MethodGet, "/tickets", token, ""); res.Code != http.StatusUnauthorized {
		t.Fatalf("at expiration: status=%d, want 401", res.Code)
	}
}
