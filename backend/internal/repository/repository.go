package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"library-app/backend/internal/models"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return new(Repo{pool: pool})
}

func (r *Repo) CreateUser(ctx context.Context, email, hash string, role models.Role) (*models.User, error) {
	const q = `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, email, role, created_at`
	var u models.User
	err := r.pool.QueryRow(ctx, q, email, hash, string(role)).Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateEmail{}
		}
		return nil, err
	}
	return new(u), nil
}

func (r *Repo) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `SELECT id, email, password_hash, role, created_at FROM users WHERE email = $1`
	var u models.User
	err := r.pool.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return new(u), err
}

func (r *Repo) UserByID(ctx context.Context, id int64) (*models.User, error) {
	const q = `SELECT id, email, password_hash, role, created_at FROM users WHERE id = $1`
	var u models.User
	err := r.pool.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return new(u), err
}

func (r *Repo) ListBooks(ctx context.Context) ([]models.Book, error) {
	const q = `
		SELECT id, title, author, isbn, total_copies, available_copies, created_at
		FROM books ORDER BY id`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.TotalCopies, &b.AvailableCopies, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repo) CreateBook(ctx context.Context, title, author, isbn string, copies int) (*models.Book, error) {
	const q = `
		INSERT INTO books (title, author, isbn, total_copies, available_copies)
		VALUES ($1, $2, $3, $4, $4)
		RETURNING id, title, author, isbn, total_copies, available_copies, created_at`
	var b models.Book
	err := r.pool.QueryRow(ctx, q, title, author, isbn, copies).Scan(
		&b.ID, &b.Title, &b.Author, &b.ISBN, &b.TotalCopies, &b.AvailableCopies, &b.CreatedAt,
	)
	return new(b), err
}

func (r *Repo) DeleteBook(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var active int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM loans WHERE book_id = $1 AND returned_at IS NULL`, id).Scan(&active); err != nil {
		return err
	}
	if active > 0 {
		return ErrBookActiveLoans{}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM fines WHERE loan_id IN (SELECT id FROM loans WHERE book_id = $1)`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM loans WHERE book_id = $1`, id); err != nil {
		return err
	}
	ct, err := tx.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (r *Repo) BorrowBook(ctx context.Context, userID, bookID int64, due time.Time) (*models.Loan, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var avail int
	err = tx.QueryRow(ctx, `SELECT available_copies FROM books WHERE id = $1 FOR UPDATE`, bookID).Scan(&avail)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if avail < 1 {
		return nil, ErrNoCopies{}
	}

	const ins = `
		INSERT INTO loans (user_id, book_id, borrowed_at, due_at)
		VALUES ($1, $2, NOW(), $3)
		RETURNING id, user_id, book_id, borrowed_at, due_at, returned_at`
	var l models.Loan
	if err := tx.QueryRow(ctx, ins, userID, bookID, due).Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueAt, &l.ReturnedAt); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE books SET available_copies = available_copies - 1 WHERE id = $1`, bookID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return new(l), nil
}

func (r *Repo) ReturnLoan(ctx context.Context, loanID, userID int64, librarian bool, finePerDayCents int64, now time.Time) (*models.Loan, int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var l models.Loan
	q := `
		SELECT id, user_id, book_id, borrowed_at, due_at, returned_at
		FROM loans WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, q, loanID).Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueAt, &l.ReturnedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	if !librarian && l.UserID != userID {
		return nil, 0, ErrForbidden{}
	}
	if l.ReturnedAt != nil {
		return nil, 0, ErrAlreadyReturned{}
	}

	var fineCents int64
	if now.After(l.DueAt) {
		days := max(1, int(now.Sub(l.DueAt).Hours()/24))
		fineCents = int64(days) * finePerDayCents
		if fineCents > 0 {
			_, err = tx.Exec(ctx, `INSERT INTO fines (loan_id, amount_cents, days_late) VALUES ($1, $2, $3)`, loanID, fineCents, days)
			if err != nil {
				return nil, 0, err
			}
		}
	}

	_, err = tx.Exec(ctx, `UPDATE loans SET returned_at = $1 WHERE id = $2`, now, loanID)
	if err != nil {
		return nil, 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE books SET available_copies = available_copies + 1 WHERE id = $1`, l.BookID)
	if err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	l.ReturnedAt = new(now)
	l.FineCents = fineCents
	return new(l), fineCents, nil
}

func (r *Repo) ListLoansForUser(ctx context.Context, userID int64) ([]models.Loan, error) {
	return r.listLoans(ctx, `WHERE l.user_id = $1`, userID)
}

func (r *Repo) ListAllLoans(ctx context.Context) ([]models.Loan, error) {
	return r.listLoans(ctx, ``, nil)
}

func (r *Repo) listLoans(ctx context.Context, where string, arg any) ([]models.Loan, error) {
	q := `
		SELECT l.id, l.user_id, l.book_id, l.borrowed_at, l.due_at, l.returned_at,
		       b.id, b.title, b.author, b.isbn, b.total_copies, b.available_copies, b.created_at,
		       COALESCE((SELECT SUM(amount_cents) FROM fines f WHERE f.loan_id = l.id), 0)
		FROM loans l
		JOIN books b ON b.id = l.book_id
	` + where + ` ORDER BY l.id DESC`
	var rows pgx.Rows
	var err error
	if where != "" {
		rows, err = r.pool.Query(ctx, q, arg)
	} else {
		rows, err = r.pool.Query(ctx, q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Loan
	for rows.Next() {
		var l models.Loan
		var b models.Book
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueAt, &l.ReturnedAt,
			&b.ID, &b.Title, &b.Author, &b.ISBN, &b.TotalCopies, &b.AvailableCopies, &b.CreatedAt,
			&l.FineCents,
		); err != nil {
			return nil, err
		}
		l.Book = new(b)
		out = append(out, l)
	}
	return out, rows.Err()
}
