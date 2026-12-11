package service

import "github.com/relationskat/helpdesk-go/src/internal/domain"

type TicketsService interface {
	Create(title string, authorID int) (domain.Ticket, error)
	List(user domain.User) []domain.Ticket
}
