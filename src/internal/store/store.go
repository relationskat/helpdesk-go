package store

import "github.com/relationskat/helpdesk-go/src/internal/domain"

type TicketStore interface {
	CreateTicket(title string, authorID int) domain.Ticket
	ListTickets() []domain.Ticket
}
