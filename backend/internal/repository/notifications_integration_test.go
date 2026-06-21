//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"library-app/backend/internal/models"
	"library-app/backend/internal/testutil"
)

func TestCreateNotificationAndList(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "reader@test.local")
	book := testutil.CreateBook(t, repo, "Test Book")
	loan, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("BorrowBook: %v", err)
	}

	loanID := loan.ID
	n, err := repo.CreateNotification(ctx, user.ID, &loanID, models.NotificationLoanBorrowed,
		"Книга выдана", "тело")
	if err != nil || n == nil {
		t.Fatalf("CreateNotification: %v, n=%v", err, n)
	}

	list, err := repo.ListNotificationsForUser(ctx, user.ID, 10)
	if err != nil {
		t.Fatalf("ListNotificationsForUser: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("len = %d", len(list))
	}

	unread, err := repo.CountUnreadForUser(ctx, user.ID)
	if err != nil || unread != 1 {
		t.Fatalf("unread = %d, err = %v", unread, err)
	}
}

func TestCreateNotificationDuplicateIgnored(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "dup@test.local")
	book := testutil.CreateBook(t, repo, "Dup Book")
	loan, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("BorrowBook: %v", err)
	}

	loanID := loan.ID
	if _, err := repo.CreateNotification(ctx, user.ID, &loanID, models.NotificationLoanOverdue,
		"Просрочка", "first"); err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := repo.CreateNotification(ctx, user.ID, &loanID, models.NotificationLoanOverdue,
		"Просрочка", "second")
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if second != nil {
		t.Fatal("duplicate should be ignored")
	}

	list, _ := repo.ListNotificationsForUser(ctx, user.ID, 10)
	if len(list) != 1 {
		t.Fatalf("len = %d", len(list))
	}
}

func TestMarkNotificationRead(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "read@test.local")
	n, err := repo.CreateNotification(ctx, user.ID, nil, models.NotificationLoanReturned,
		"Возврат", "ok")
	if err != nil {
		t.Fatalf("CreateNotification: %v", err)
	}

	if err := repo.MarkNotificationRead(ctx, user.ID, n.ID); err != nil {
		t.Fatalf("MarkNotificationRead: %v", err)
	}
	unread, _ := repo.CountUnreadForUser(ctx, user.ID)
	if unread != 0 {
		t.Fatalf("unread = %d", unread)
	}
	if err := repo.MarkNotificationRead(ctx, user.ID, n.ID); err == nil {
		t.Fatal("expected error for already read")
	}
}

func TestMarkAllNotificationsRead(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "allread@test.local")
	for range 3 {
		if _, err := repo.CreateNotification(ctx, user.ID, nil, models.NotificationLoanBorrowed,
			"t", "b"); err != nil {
			t.Fatalf("CreateNotification: %v", err)
		}
	}
	if err := repo.MarkAllNotificationsRead(ctx, user.ID); err != nil {
		t.Fatalf("MarkAllNotificationsRead: %v", err)
	}
	unread, _ := repo.CountUnreadForUser(ctx, user.ID)
	if unread != 0 {
		t.Fatalf("unread = %d", unread)
	}
}

func TestListActiveOverdueLoans(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "overdue@test.local")
	book := testutil.CreateBook(t, repo, "Overdue Book")

	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(48*time.Hour)); err != nil {
		t.Fatalf("active: %v", err)
	}
	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(-48*time.Hour)); err != nil {
		t.Fatalf("overdue: %v", err)
	}

	overdue, err := repo.ListActiveOverdueLoans(ctx, time.Now())
	if err != nil {
		t.Fatalf("ListActiveOverdueLoans: %v", err)
	}
	if len(overdue) != 1 || overdue[0].Title != "Overdue Book" {
		t.Fatalf("overdue = %+v", overdue)
	}
}

func TestListActiveLoansDueSoon(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "duesoon@test.local")
	book := testutil.CreateBook(t, repo, "Due Soon Book")

	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(7*24*time.Hour)); err != nil {
		t.Fatalf("future: %v", err)
	}
	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(6*time.Hour)); err != nil {
		t.Fatalf("due soon: %v", err)
	}

	dueSoon, err := repo.ListActiveLoansDueSoon(ctx, time.Now(), 24*time.Hour)
	if err != nil {
		t.Fatalf("ListActiveLoansDueSoon: %v", err)
	}
	if len(dueSoon) != 1 || dueSoon[0].Title != "Due Soon Book" {
		t.Fatalf("dueSoon = %+v", dueSoon)
	}
}
