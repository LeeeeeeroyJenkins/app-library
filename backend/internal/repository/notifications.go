package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"library-app/backend/internal/models"
)

type LoanWithBook struct {
	Loan  models.Loan
	Title string
}

func (r *Repo) BookTitle(ctx context.Context, bookID int64) (string, error) {
	var title string
	err := r.pool.QueryRow(ctx, `SELECT title FROM books WHERE id = $1`, bookID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

func (r *Repo) CreateNotification(ctx context.Context, userID int64, loanID *int64, nType models.NotificationType, title, body string) (*models.Notification, error) {
	const q = `
		INSERT INTO notifications (user_id, loan_id, type, title, body)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, loan_id, type, title, body, read_at, created_at`
	var n models.Notification
	err := r.pool.QueryRow(ctx, q, userID, loanID, string(nType), title, body).Scan(
		&n.ID, &n.UserID, &n.LoanID, &n.Type, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, nil
		}
		return nil, err
	}
	return new(n), nil
}

func (r *Repo) ListNotificationsForUser(ctx context.Context, userID int64, limit int) ([]models.Notification, error) {
	if limit < 1 {
		limit = 50
	}
	const q = `
		SELECT id, user_id, loan_id, type, title, body, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2`
	rows, err := r.pool.Query(ctx, q, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Notification
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.LoanID, &n.Type, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *Repo) CountUnreadForUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&n)
	return n, err
}

func (r *Repo) MarkNotificationRead(ctx context.Context, userID, id int64) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE notifications SET read_at = NOW()
		WHERE id = $1 AND user_id = $2 AND read_at IS NULL`, id, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) MarkAllNotificationsRead(ctx context.Context, userID int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notifications SET read_at = NOW()
		WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}

func (r *Repo) ListActiveLoansDueSoon(ctx context.Context, now time.Time, within time.Duration) ([]LoanWithBook, error) {
	until := now.Add(within)
	const q = `
		SELECT l.id, l.user_id, l.book_id, l.borrowed_at, l.due_at, l.returned_at, b.title
		FROM loans l
		JOIN books b ON b.id = l.book_id
		WHERE l.returned_at IS NULL
		  AND l.due_at > $1
		  AND l.due_at <= $2
		ORDER BY l.due_at`
	return r.scanLoansWithBook(ctx, q, now, until)
}

func (r *Repo) ListActiveOverdueLoans(ctx context.Context, now time.Time) ([]LoanWithBook, error) {
	const q = `
		SELECT l.id, l.user_id, l.book_id, l.borrowed_at, l.due_at, l.returned_at, b.title
		FROM loans l
		JOIN books b ON b.id = l.book_id
		WHERE l.returned_at IS NULL
		  AND l.due_at < $1
		ORDER BY l.due_at`
	return r.scanLoansWithBook(ctx, q, now)
}

func (r *Repo) scanLoansWithBook(ctx context.Context, q string, args ...any) ([]LoanWithBook, error) {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LoanWithBook
	for rows.Next() {
		var item LoanWithBook
		if err := rows.Scan(
			&item.Loan.ID, &item.Loan.UserID, &item.Loan.BookID,
			&item.Loan.BorrowedAt, &item.Loan.DueAt, &item.Loan.ReturnedAt,
			&item.Title,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func FormatDueDate(t time.Time) string {
	return t.Format("02.01.2006 15:04")
}

func FormatFineRub(cents int64) string {
	return fmt.Sprintf("%.2f", float64(cents)/100)
}
