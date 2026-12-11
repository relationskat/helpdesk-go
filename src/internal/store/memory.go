package store

import (
	"sync"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
)

type Memory struct {
	mu      sync.Mutex
	tickets []domain.Ticket
}

func NewMemory() *Memory {
	return &Memory{tickets: []domain.Ticket{}}
}

func (m *Memory) CreateTicket(title string, authorID int) domain.Ticket {
	m.mu.Lock()
	defer m.mu.Unlock()
	item := domain.Ticket{ID: len(m.tickets) + 1, Title: title, Status: domain.StatusOpen, AuthorID: authorID}
	m.tickets = append(m.tickets, item)
	return item
}

func (m *Memory) ListTickets() []domain.Ticket {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]domain.Ticket, len(m.tickets))
	copy(items, m.tickets)
	return items
}
