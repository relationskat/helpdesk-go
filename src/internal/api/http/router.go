package http

import (
	"net/http"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
)

func registerRoutes(mux *http.ServeMux, d Deps) {
	tickets := &ticketsHandler{tickets: d.Tickets}
	auth := &authHandler{auth: d.Auth}
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("POST /login", auth.login)
	mux.HandleFunc("GET /tickets", auth.require("", tickets.list))
	mux.HandleFunc("POST /tickets", auth.require(domain.RoleRequester, tickets.create))
}
