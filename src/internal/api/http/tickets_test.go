package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	api "github.com/relationskat/helpdesk-go/src/internal/api/http"
	"github.com/relationskat/helpdesk-go/src/internal/config"
	"github.com/relationskat/helpdesk-go/src/internal/service"
	"github.com/relationskat/helpdesk-go/src/internal/store"
)

const vpnRequest = `{"title":"  Не работает VPN  ","description":" Ошибка подключения 691 ","category_id":1}`
const vpnTicket = `{"id":1,"title":"Не работает VPN","description":"Ошибка подключения 691","category_id":1,"author_id":1,"assignee_id":null,"status":"open"}`

func newHandler(t *testing.T, now func() time.Time) http.Handler {
	t.Helper()
	h, _ := openHandler(t, filepath.Join(t.TempDir(), "test.sqlite"), now)
	return h
}

func openHandler(t *testing.T, path string, now func() time.Time) (http.Handler, func()) {
	t.Helper()
	accounts, err := config.LoadAccounts("../../../../tests/fixtures/accounts.json")
	if err != nil {
		t.Fatal(err)
	}
	database, err := store.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	closeDB := func() { database.Close() }
	t.Cleanup(closeDB)
	return api.NewServer(api.Deps{
		Config:  &config.Config{},
		Auth:    service.NewAuth(accounts, now),
		Tickets: service.NewTickets(database, now),
	}).Handler(), closeDB
}

func request(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	h.ServeHTTP(response, req)
	return response
}

func expect(t *testing.T, h http.Handler, method, path, token, body string, status int, want string) {
	t.Helper()
	res := request(h, method, path, token, body)
	if res.Code != status || res.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s: got status %d, type %q, body %s; want %d and JSON", method, path, res.Code, res.Header().Get("Content-Type"), res.Body, status)
	}
	var actual, expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(res.Body.Bytes(), &actual); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("%s %s: got %s, want %s", method, path, res.Body, want)
	}
}

// T-1: FR-2 / US-2, the response and stored ticket match the contract.
func TestCreateTicketSuccess(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, vpnTicket)
	expect(t, h, "GET", "/tickets", anna, "", 200, "["+vpnTicket+"]")
}

// T-2: FR-2 / US-2, rejected input leaves the list and the next ID intact.
func TestCreateTicketBlankTitle(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, vpnTicket)
	invalid := []string{
		`{"title":"   ","description":"ошибка","category_id":1}`,
		`{"title":"VPN","description":"    ","category_id":1}`,
		`{"title":"VPN","category_id":1}`,
		`{"title":"VPN","description":"ошибка"}`,
		`{"title":"VPN","description":"ошибка","category_id":999}`,
	}
	for _, body := range invalid {
		expect(t, h, "POST", "/tickets", anna, body, 400, `{"error":"invalid_request"}`)
	}
	expect(t, h, "GET", "/tickets", anna, "", 200, "["+vpnTicket+"]")
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, strings.Replace(vpnTicket, `"id":1`, `"id":2`, 1))
}

// T-6: FR-4, FR-8, and NFR-3.
func TestCardAndCategories(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	maria := login(t, h, "maria", "requester")
	ilya := login(t, h, "ilya", "agent")
	expect(t, h, "GET", "/categories", anna, "", 200, `[{"id":1,"name":"Доступ к сервисам"},{"id":2,"name":"Оборудование"},{"id":3,"name":"Программное обеспечение"}]`)
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, vpnTicket)
	card := strings.TrimSuffix(vpnTicket, "}") + `,"comments":[]}`
	expect(t, h, "GET", "/tickets/1", anna, "", 200, card)
	expect(t, h, "GET", "/tickets/1", ilya, "", 200, card)
	expect(t, h, "GET", "/tickets/1", maria, "", 404, `{"error":"not_found"}`)
	expect(t, h, "GET", "/tickets/999", maria, "", 404, `{"error":"not_found"}`)
	for _, route := range []struct{ method, path string }{
		{"GET", "/categories"}, {"GET", "/tickets/1"}, {"POST", "/tickets/1/assign"},
		{"PATCH", "/tickets/1/status"}, {"POST", "/tickets/1/comments"},
	} {
		expect(t, h, route.method, route.path, "", "", 401, `{"error":"unauthorized"}`)
	}
}

// T-7: FR-5 / US-5 and FR-6 / US-6.
func TestAssignmentAndStatus(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	ilya := login(t, h, "ilya", "agent")
	oleg := login(t, h, "oleg", "agent")
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, vpnTicket)
	expect(t, h, "POST", "/tickets/1/assign", anna, "", 403, `{"error":"forbidden"}`)
	assigned := strings.Replace(vpnTicket, `"assignee_id":null`, `"assignee_id":2`, 1)
	expect(t, h, "POST", "/tickets/1/assign", ilya, "", 200, assigned)
	expect(t, h, "POST", "/tickets/1/assign", ilya, "", 200, assigned)
	expect(t, h, "POST", "/tickets/1/assign", oleg, "", 409, `{"error":"already_assigned"}`)
	expect(t, h, "PATCH", "/tickets/1/status", oleg, `{"status":"in_progress"}`, 403, `{"error":"forbidden"}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"closed"}`, 409, `{"error":"invalid_transition"}`)
	expect(t, h, "GET", "/tickets/1", anna, "", 200, strings.TrimSuffix(assigned, "}")+`,"comments":[]}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"in_progress"}`, 200, `{"id":1,"status":"in_progress"}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"open"}`, 409, `{"error":"invalid_transition"}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"in_progress"}`, 409, `{"error":"invalid_transition"}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"unknown"}`, 400, `{"error":"invalid_request"}`)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"closed"}`, 200, `{"id":1,"status":"closed"}`)
	closed := strings.Replace(assigned, `"status":"open"`, `"status":"closed"`, 1)
	expect(t, h, "GET", "/tickets/1", anna, "", 200, strings.TrimSuffix(closed, "}")+`,"comments":[]}`)
}

// T-8: FR-7 and NFR-4. Restart using the same file and compare the entire card.
func TestDiscussionSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.sqlite")
	now := func() time.Time { return time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC) }
	h, closeDB := openHandler(t, path, now)
	anna := login(t, h, "anna", "requester")
	ilya := login(t, h, "ilya", "agent")
	maria := login(t, h, "maria", "requester")
	expect(t, h, "POST", "/tickets", anna, vpnRequest, 201, vpnTicket)

	assigned := strings.Replace(vpnTicket, `"assignee_id":null`, `"assignee_id":2`, 1)
	expect(t, h, "POST", "/tickets/1/assign", ilya, "", 200, assigned)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"in_progress"}`, 200, `{"id":1,"status":"in_progress"}`)
	expect(t, h, "POST", "/tickets/1/comments", maria, `{"text":"Чужой"}`, 404, `{"error":"not_found"}`)
	expect(t, h, "POST", "/tickets/1/comments", anna, `{"text":"  "}`, 400, `{"error":"invalid_request"}`)
	first := `{"id":1,"ticket_id":1,"author_id":1,"text":"VPN заработал","created_at":"2026-11-13T12:00:00Z"}`
	second := `{"id":2,"ticket_id":1,"author_id":2,"text":"Подтверждаю","created_at":"2026-11-13T12:00:00Z"}`
	expect(t, h, "POST", "/tickets/1/comments", anna, `{"text":" VPN заработал "}`, 201, first)
	expect(t, h, "POST", "/tickets/1/comments", ilya, `{"text":"Подтверждаю"}`, 201, second)
	expect(t, h, "PATCH", "/tickets/1/status", ilya, `{"status":"closed"}`, 200, `{"id":1,"status":"closed"}`)
	expect(t, h, "POST", "/tickets/1/comments", anna, `{"text":"Поздно"}`, 409, `{"error":"ticket_closed"}`)
	closed := strings.Replace(assigned, `"status":"open"`, `"status":"closed"`, 1)
	card := strings.TrimSuffix(closed, "}") + fmt.Sprintf(`,"comments":[%s,%s]}`, first, second)
	expect(t, h, "GET", "/tickets/1", anna, "", 200, card)

	closeDB()
	h, _ = openHandler(t, path, now)
	expect(t, h, "GET", "/tickets/1", anna, "", 401, `{"error":"unauthorized"}`)
	expect(t, h, "GET", "/tickets/1", login(t, h, "anna", "requester"), "", 200, card)
}

// T-9: NFR-5, whole body validation and the exact size boundary.
func TestJSONBodyValidation(t *testing.T) {
	h := newHandler(t, time.Now)
	anna := login(t, h, "anna", "requester")
	for _, body := range []string{
		"{", "null", "[]", vpnRequest + " {}", vpnRequest + " garbage",
		strings.TrimSuffix(vpnRequest, "}") + `,"unknown":true}`,
	} {
		expect(t, h, "POST", "/tickets", anna, body, 400, `{"error":"invalid_request"}`)
	}
	padded := vpnRequest + strings.Repeat(" ", 4096-len(vpnRequest))
	expect(t, h, "POST", "/tickets", anna, padded+" ", 413, `{"error":"payload_too_large"}`)
	expect(t, h, "POST", "/tickets", anna, "{"+strings.Repeat(" ", 4096), 413, `{"error":"payload_too_large"}`)
	expect(t, h, "GET", "/tickets", anna, "", 200, `[]`)
	expect(t, h, "POST", "/tickets", anna, padded, 201, vpnTicket)
}
