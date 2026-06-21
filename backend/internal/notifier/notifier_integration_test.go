//go:build integration

package notifier

import (
	"context"
	"testing"
	"time"

	"library-app/backend/internal/models"
	"library-app/backend/internal/testutil"
)

func TestRunOnceCreatesDueSoonAndOverdueNotifications(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()

	user := testutil.CreateUser(t, repo, "notify@test.local")
	book := testutil.CreateBook(t, repo, "Notify Book")

	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(6*time.Hour)); err != nil {
		t.Fatalf("due soon loan: %v", err)
	}
	if _, err := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(-24*time.Hour)); err != nil {
		t.Fatalf("overdue loan: %v", err)
	}

	runOnce(ctx, repo, 24*time.Hour)

	list, err := repo.ListNotificationsForUser(ctx, user.ID, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("len = %d", len(list))
	}

	types := map[models.NotificationType]bool{}
	for _, n := range list {
		types[n.Type] = true
	}
	if !types[models.NotificationLoanDueSoon] || !types[models.NotificationLoanOverdue] {
		t.Fatalf("types = %v", types)
	}

	runOnce(ctx, repo, 24*time.Hour)
	list, _ = repo.ListNotificationsForUser(ctx, user.ID, 10)
	if len(list) != 2 {
		t.Fatalf("after rerun len = %d, want 2 (no duplicates)", len(list))
	}
}
