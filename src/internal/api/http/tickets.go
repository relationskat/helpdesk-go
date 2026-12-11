package http

import (
	"encoding/json"
	"net/http"

	"github.com/relationskat/helpdesk-go/src/internal/api/http/dto"
	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/service"
)

type ticketsHandler struct {
	tickets service.TicketsService
}

func (h *ticketsHandler) list(w http.ResponseWriter, r *http.Request, user domain.User) {
	items := h.tickets.List(user)
	response := make([]dto.TicketResponse, len(items))
	for i, item := range items {
		response[i] = dto.TicketFromDomain(item)
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *ticketsHandler) create(w http.ResponseWriter, r *http.Request, user domain.User) {
	var input dto.CreateTicketRequest
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "expected JSON with non-empty title (max 4096 bytes)", http.StatusBadRequest)
		return
	}
	item, err := h.tickets.Create(input.Title, user.ID)
	if err != nil {
		http.Error(w, "expected JSON with non-empty title (max 4096 bytes)", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, dto.TicketFromDomain(item))
}
