package models

import "time"

type Role string

const (
	RoleUser       Role = "user"
	RoleLibrarian  Role = "librarian"
)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Book struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	Author           string    `json:"author"`
	ISBN             string    `json:"isbn"`
	TotalCopies      int       `json:"total_copies"`
	AvailableCopies  int       `json:"available_copies"`
	CreatedAt        time.Time `json:"created_at"`
}

type Loan struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	BookID     int64      `json:"book_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      time.Time  `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	Book       *Book      `json:"book,omitempty"`
	FineCents  int64      `json:"fine_cents"`
}

type Fine struct {
	ID        int64     `json:"id"`
	LoanID    int64     `json:"loan_id"`
	AmountCents int64   `json:"amount_cents"`
	DaysLate  int       `json:"days_late"`
	CreatedAt time.Time `json:"created_at"`
}
