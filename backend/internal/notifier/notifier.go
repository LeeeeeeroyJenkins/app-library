package notifier

import (
	"context"
	"log"
	"strconv"
	"time"

	"library-app/backend/internal/models"
	"library-app/backend/internal/repository"
)

type Config struct {
	Interval   time.Duration
	DueSoonFor time.Duration
}

func Run(ctx context.Context, repo *repository.Repo, cfg Config) {
	if cfg.Interval < time.Minute {
		cfg.Interval = time.Hour
	}
	if cfg.DueSoonFor < time.Hour {
		cfg.DueSoonFor = 24 * time.Hour
	}

	tick := time.NewTicker(cfg.Interval)
	defer tick.Stop()

	runOnce(ctx, repo, cfg.DueSoonFor)

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			runOnce(ctx, repo, cfg.DueSoonFor)
		}
	}
}

func runOnce(ctx context.Context, repo *repository.Repo, dueSoonFor time.Duration) {
	now := time.Now()

	dueSoon, err := repo.ListActiveLoansDueSoon(ctx, now, dueSoonFor)
	if err != nil {
		log.Printf("notifier: due soon: %v", err)
	} else {
		for _, item := range dueSoon {
			loanID := item.Loan.ID
			_, err := repo.CreateNotification(ctx, item.Loan.UserID, &loanID, models.NotificationLoanDueSoon,
				"Срок возврата скоро истекает",
				"Книга «"+item.Title+"» должна быть возвращена до "+repository.FormatDueDate(item.Loan.DueAt)+".",
			)
			if err != nil {
				log.Printf("notifier: create due soon for loan %d: %v", loanID, err)
			}
		}
	}

	overdue, err := repo.ListActiveOverdueLoans(ctx, now)
	if err != nil {
		log.Printf("notifier: overdue: %v", err)
		return
	}
	for _, item := range overdue {
		loanID := item.Loan.ID
		days := max(1, int(now.Sub(item.Loan.DueAt).Hours()/24))
		_, err := repo.CreateNotification(ctx, item.Loan.UserID, &loanID, models.NotificationLoanOverdue,
			"Просрочка возврата",
			"Книга «"+item.Title+"» просрочена на "+formatDays(days)+". Верните её как можно скорее — начисляется штраф за каждый день.",
		)
		if err != nil {
			log.Printf("notifier: create overdue for loan %d: %v", loanID, err)
		}
	}
}

func formatDays(n int) string {
	s := strconv.Itoa(n)
	if n == 1 {
		return s + " день"
	}
	if n >= 2 && n <= 4 {
		return s + " дня"
	}
	return s + " дней"
}
