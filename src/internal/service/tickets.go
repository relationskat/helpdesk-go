package service

import (
	"context"
	"strings"
	"time"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/store"
)

type Tickets struct {
	store *store.SQLite
	now   func() time.Time
}

func NewTickets(s *store.SQLite, now func() time.Time) *Tickets {
	return &Tickets{store: s, now: now}
}

func (s *Tickets) Create(ctx context.Context, user domain.User, title, description string, categoryID int) (domain.Ticket, error) {
	title, description = strings.TrimSpace(title), strings.TrimSpace(description)
	if title == "" || description == "" || categoryID <= 0 {
		return domain.Ticket{}, domain.ErrInvalidRequest
	}
	return s.store.Create(ctx, domain.Ticket{
		Title: title, Description: description, CategoryID: categoryID, AuthorID: user.ID, Status: domain.StatusOpen,
	})
}

func (s *Tickets) List(ctx context.Context, user domain.User) ([]domain.Ticket, error) {
	return s.store.List(ctx, user)
}

func (s *Tickets) Detail(ctx context.Context, user domain.User, id int) (domain.Ticket, []domain.Comment, error) {
	return s.store.Detail(ctx, id, user)
}

func (s *Tickets) Assign(ctx context.Context, user domain.User, id int) (domain.Ticket, error) {
	return s.store.Update(ctx, id, func(item *domain.Ticket) error {
		if item.AssigneeID != nil {
			if *item.AssigneeID != user.ID {
				return domain.ErrAlreadyAssigned
			}
			return nil
		}
		if item.Status != domain.StatusOpen {
			return domain.ErrInvalidTransition
		}
		item.AssigneeID = &user.ID
		return nil
	})
}

func (s *Tickets) ChangeStatus(ctx context.Context, user domain.User, id int, status string) (domain.Ticket, error) {
	switch status {
	case domain.StatusOpen, domain.StatusInProgress, domain.StatusClosed:
	default:
		return domain.Ticket{}, domain.ErrInvalidRequest
	}
	return s.store.Update(ctx, id, func(item *domain.Ticket) error {
		if item.AssigneeID == nil || *item.AssigneeID != user.ID {
			return domain.ErrForbidden
		}
		if !(item.Status == domain.StatusOpen && status == domain.StatusInProgress ||
			item.Status == domain.StatusInProgress && status == domain.StatusClosed) {
			return domain.ErrInvalidTransition
		}
		item.Status = status
		return nil
	})
}

func (s *Tickets) AddComment(ctx context.Context, user domain.User, id int, text string) (domain.Comment, error) {
	text = strings.TrimSpace(text)
	return s.store.AddComment(ctx, domain.Comment{TicketID: id, AuthorID: user.ID, Text: text, CreatedAt: s.now().UTC()}, func(item domain.Ticket) error {
		if user.Role != domain.RoleAgent && item.AuthorID != user.ID {
			return domain.ErrNotFound
		}
		if item.Status == domain.StatusClosed {
			return domain.ErrTicketClosed
		}
		if text == "" {
			return domain.ErrInvalidRequest
		}
		return nil
	})
}

func (s *Tickets) Categories(ctx context.Context) ([]domain.Category, error) {
	return s.store.Categories(ctx)
}
