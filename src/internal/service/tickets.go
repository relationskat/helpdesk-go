package service

import (
	"strings"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/store"
)

type ticketsService struct {
	store store.TicketStore
}

func NewTickets(s store.TicketStore) TicketsService {
	return &ticketsService{store: s}
}

func (s *ticketsService) Create(title string, authorID int) (domain.Ticket, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Ticket{}, domain.ErrInvalidTitle
	}
	return s.store.CreateTicket(title, authorID), nil
}

func (s *ticketsService) List(user domain.User) []domain.Ticket {
	items := s.store.ListTickets()
	if user.Role == domain.RoleAgent {
		return items
	}
	own := items[:0]
	for _, item := range items {
		if item.AuthorID == user.ID {
			own = append(own, item)
		}
	}
	return own
}
