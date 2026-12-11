package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/service"
)

type authHandler struct {
	auth *service.Auth
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input, false) {
		return
	}
	if input.Username == "" || input.Password == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	h.issueSession(w, input.Username, input.Password)
}

func (h *authHandler) issueSession(w http.ResponseWriter, username, password string) {
	token, user, err := h.auth.Login(username, password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		writeAPIError(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Token string      `json:"token"`
		Role  domain.Role `json:"role"`
	}{Token: token, Role: user.Role})
}

func (h *authHandler) require(role domain.Role, next func(http.ResponseWriter, *http.Request, domain.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			token = ""
		}
		user, ok := h.auth.Authenticate(token)
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeAPIError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if role != "" && user.Role != role {
			writeAPIError(w, http.StatusForbidden, "forbidden")
			return
		}
		next(w, r, user)
	}
}

func writeAPIError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: code})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
