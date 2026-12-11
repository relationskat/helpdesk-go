package domain

import "errors"

var (
	ErrInvalidRequest    = errors.New("invalid_request")
	ErrForbidden         = errors.New("forbidden")
	ErrNotFound          = errors.New("not_found")
	ErrAlreadyAssigned   = errors.New("already_assigned")
	ErrInvalidTransition = errors.New("invalid_transition")
	ErrTicketClosed      = errors.New("ticket_closed")
)
