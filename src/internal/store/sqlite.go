package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/relationskat/helpdesk-go/src/internal/domain"
)

//go:embed schema.sql
var schema string

const ticketColumns = "id, title, description, category_id, author_id, assignee_id, status"

type SQLite struct {
	db *sql.DB
}

func OpenSQLite(path string) (*SQLite, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute), RawQuery: "_foreign_keys=on&_busy_timeout=5000"}
	db, err := sql.Open("sqlite3", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := inTransaction(context.Background(), db, func(tx *sql.Tx) error {
		_, err := tx.Exec(schema)
		return err
	}); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize SQLite: %w", err)
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

func inTransaction(ctx context.Context, db *sql.DB, action func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := action(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type rowScanner interface {
	Scan(...any) error
}

func scanTicket(row rowScanner) (domain.Ticket, error) {
	var item domain.Ticket
	err := row.Scan(&item.ID, &item.Title, &item.Description, &item.CategoryID, &item.AuthorID, &item.AssigneeID, &item.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return item, domain.ErrNotFound
	}
	return item, err
}

func (s *SQLite) Create(ctx context.Context, item domain.Ticket) (domain.Ticket, error) {
	err := inTransaction(ctx, s.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `
			INSERT INTO tickets (title, description, category_id, author_id, status)
			SELECT ?, ?, id, ?, ? FROM categories WHERE id = ?
			RETURNING id`, item.Title, item.Description, item.AuthorID, item.Status, item.CategoryID).Scan(&item.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInvalidRequest
		}
		return err
	})
	return item, err
}

func (s *SQLite) List(ctx context.Context, user domain.User) ([]domain.Ticket, error) {
	query := "SELECT " + ticketColumns + " FROM tickets"
	var args []any
	if user.Role != domain.RoleAgent {
		query += " WHERE author_id = ?"
		args = append(args, user.ID)
	}
	rows, err := s.db.QueryContext(ctx, query+" ORDER BY id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Ticket, 0)
	for rows.Next() {
		item, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *SQLite) Detail(ctx context.Context, id int, user domain.User) (domain.Ticket, []domain.Comment, error) {
	var item domain.Ticket
	comments := make([]domain.Comment, 0)
	err := inTransaction(ctx, s.db, func(tx *sql.Tx) error {
		query := "SELECT " + ticketColumns + " FROM tickets WHERE id = ?"
		args := []any{id}
		if user.Role != domain.RoleAgent {
			query += " AND author_id = ?"
			args = append(args, user.ID)
		}
		var err error
		item, err = scanTicket(tx.QueryRowContext(ctx, query, args...))
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT id, ticket_id, author_id, text, created_at
			FROM comments WHERE ticket_id = ? ORDER BY created_at, id`, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var comment domain.Comment
			var stamp int64
			if err := rows.Scan(&comment.ID, &comment.TicketID, &comment.AuthorID, &comment.Text, &stamp); err != nil {
				return err
			}
			comment.CreatedAt = time.Unix(0, stamp).UTC()
			comments = append(comments, comment)
		}
		return rows.Err()
	})
	return item, comments, err
}

func (s *SQLite) Update(ctx context.Context, id int, apply func(*domain.Ticket) error) (domain.Ticket, error) {
	var item domain.Ticket
	err := inTransaction(ctx, s.db, func(tx *sql.Tx) error {
		current, err := scanTicket(tx.QueryRowContext(ctx, "SELECT "+ticketColumns+" FROM tickets WHERE id = ?", id))
		if err != nil {
			return err
		}
		item = current
		if err := apply(&item); err != nil {
			return err
		}
		if item.Status == current.Status && item.AssigneeID == current.AssigneeID {
			return nil
		}
		_, err = tx.ExecContext(ctx, "UPDATE tickets SET assignee_id = ?, status = ? WHERE id = ?", item.AssigneeID, item.Status, id)
		return err
	})
	return item, err
}

func (s *SQLite) AddComment(ctx context.Context, item domain.Comment, validate func(domain.Ticket) error) (domain.Comment, error) {
	err := inTransaction(ctx, s.db, func(tx *sql.Tx) error {
		ticket, err := scanTicket(tx.QueryRowContext(ctx, "SELECT "+ticketColumns+" FROM tickets WHERE id = ?", item.TicketID))
		if err != nil {
			return err
		}
		if err := validate(ticket); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `INSERT INTO comments (ticket_id, author_id, text, created_at)
			VALUES (?, ?, ?, ?) RETURNING id`, item.TicketID, item.AuthorID, item.Text, item.CreatedAt.UnixNano()).Scan(&item.ID)
	})
	return item, err
}

func (s *SQLite) Categories(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name FROM categories ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Category, 0)
	for rows.Next() {
		var item domain.Category
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
