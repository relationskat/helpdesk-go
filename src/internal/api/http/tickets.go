package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/service"
)

type ticketsHandler struct {
	tickets *service.Tickets
}

func (h *ticketsHandler) list(w http.ResponseWriter, r *http.Request, user domain.User) {
	items, err := h.tickets.List(r.Context(), user)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ticketsHandler) create(w http.ResponseWriter, r *http.Request, user domain.User) {
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		CategoryID  int    `json:"category_id"`
	}
	if !readJSON(w, r, &input, false) {
		return
	}
	item, err := h.tickets.Create(r.Context(), user, input.Title, input.Description, input.CategoryID)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *ticketsHandler) detail(w http.ResponseWriter, r *http.Request, user domain.User, id int) {
	item, comments, err := h.tickets.Detail(r.Context(), user, id)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		domain.Ticket
		Comments []domain.Comment `json:"comments"`
	}{item, comments})
}

func (h *ticketsHandler) assign(w http.ResponseWriter, r *http.Request, user domain.User, id int) {
	if !readJSON(w, r, &struct{}{}, true) {
		return
	}
	item, err := h.tickets.Assign(r.Context(), user, id)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *ticketsHandler) changeStatus(w http.ResponseWriter, r *http.Request, user domain.User, id int) {
	var input struct {
		Status string `json:"status"`
	}
	if !readJSON(w, r, &input, false) {
		return
	}
	item, err := h.tickets.ChangeStatus(r.Context(), user, id, input.Status)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}{item.ID, item.Status})
}

func (h *ticketsHandler) addComment(w http.ResponseWriter, r *http.Request, user domain.User, id int) {
	var input struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &input, false) {
		return
	}
	item, err := h.tickets.AddComment(r.Context(), user, id, input.Text)
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *ticketsHandler) categories(w http.ResponseWriter, r *http.Request, _ domain.User) {
	items, err := h.tickets.Categories(r.Context())
	if err != nil {
		writeTicketError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func withTicketID(next func(http.ResponseWriter, *http.Request, domain.User, int)) func(http.ResponseWriter, *http.Request, domain.User) {
	return func(w http.ResponseWriter, r *http.Request, user domain.User) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			writeTicketError(w, domain.ErrNotFound)
			return
		}
		next(w, r, user, id)
	}
}

func writeTicketError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidRequest):
		writeAPIError(w, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, domain.ErrForbidden):
		writeAPIError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, domain.ErrAlreadyAssigned):
		writeAPIError(w, http.StatusConflict, "already_assigned")
	case errors.Is(err, domain.ErrTicketClosed):
		writeAPIError(w, http.StatusConflict, "ticket_closed")
	case errors.Is(err, domain.ErrInvalidTransition):
		writeAPIError(w, http.StatusConflict, "invalid_transition")
	default:
		writeAPIError(w, http.StatusInternalServerError, "internal_error")
	}
}
