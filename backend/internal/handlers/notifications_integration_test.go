//go:build integration

package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"library-app/backend/internal/auth"
	"library-app/backend/internal/config"
	"library-app/backend/internal/handlers"
	appmw "library-app/backend/internal/middleware"
	"library-app/backend/internal/models"
	"library-app/backend/internal/testutil"
)

func testConfig() config.Config {
	return config.Config{
		JWTSecret:       "test-secret",
		LoanDays:        14,
		FinePerDayCents: 5000,
		AccessTokenTTL:  time.Hour,
	}
}

func testRouter(h *handlers.Handlers, jwtSecret string) http.Handler {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(appmw.JWT([]byte(jwtSecret)))
		r.Get("/notifications", h.ListNotifications)
		r.Patch("/notifications/{id}/read", h.MarkNotificationRead)
		r.Post("/notifications/read-all", h.MarkAllNotificationsRead)
		r.Post("/loans", h.Borrow)
		r.Post("/loans/{id}/return", h.ReturnLoan)
	})
	return r
}

func bearer(t *testing.T, secret []byte, uid int64, role models.Role) string {
	t.Helper()
	tok, err := auth.SignToken(secret, uid, role, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + tok
}

func TestListNotificationsHTTP(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()
	cfg := testConfig()
	h := handlers.New(cfg, repo)
	router := testRouter(h, cfg.JWTSecret)

	user := testutil.CreateUser(t, repo, "http@test.local")
	book := testutil.CreateBook(t, repo, "HTTP Book")
	loan, _ := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(24*time.Hour))
	loanID := loan.ID
	if _, err := repo.CreateNotification(ctx, user.ID, &loanID, models.NotificationLoanBorrowed,
		"Книга выдана", "тест"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Notifications []models.Notification `json:"notifications"`
		UnreadCount   int                   `json:"unread_count"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Notifications) != 1 || resp.UnreadCount != 1 {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestBorrowCreatesNotificationHTTP(t *testing.T) {
	repo := testutil.SetupRepo(t)
	cfg := testConfig()
	h := handlers.New(cfg, repo)
	router := testRouter(h, cfg.JWTSecret)

	user := testutil.CreateUser(t, repo, "borrow@test.local")
	book := testutil.CreateBook(t, repo, "Borrow Book")

	body, _ := json.Marshal(map[string]int64{"book_id": book.ID})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/loans", bytes.NewReader(body))
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp struct {
		Notifications []models.Notification `json:"notifications"`
	}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Notifications) != 1 || resp.Notifications[0].Type != models.NotificationLoanBorrowed {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestReturnWithFineCreatesNotificationHTTP(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()
	cfg := testConfig()
	h := handlers.New(cfg, repo)
	router := testRouter(h, cfg.JWTSecret)

	user := testutil.CreateUser(t, repo, "fine@test.local")
	book := testutil.CreateBook(t, repo, "Fine Book")
	loan, _ := repo.BorrowBook(ctx, user.ID, book.ID, time.Now().Add(-48*time.Hour))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/loans/"+strconv.FormatInt(loan.ID, 10)+"/return",
		bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp struct {
		Notifications []models.Notification `json:"notifications"`
	}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Notifications) != 1 || resp.Notifications[0].Type != models.NotificationLoanReturnedFine {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestMarkNotificationReadHTTP(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()
	cfg := testConfig()
	h := handlers.New(cfg, repo)
	router := testRouter(h, cfg.JWTSecret)

	user := testutil.CreateUser(t, repo, "markread@test.local")
	n, _ := repo.CreateNotification(ctx, user.ID, nil, models.NotificationLoanDueSoon, "t", "b")

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/notifications/"+strconv.FormatInt(n.ID, 10)+"/read", nil)
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	unread, _ := repo.CountUnreadForUser(ctx, user.ID)
	if unread != 0 {
		t.Fatalf("unread = %d", unread)
	}
}

func TestMarkAllNotificationsReadHTTP(t *testing.T) {
	repo := testutil.SetupRepo(t)
	ctx := context.Background()
	cfg := testConfig()
	h := handlers.New(cfg, repo)
	router := testRouter(h, cfg.JWTSecret)

	user := testutil.CreateUser(t, repo, "markall@test.local")
	for range 2 {
		repo.CreateNotification(ctx, user.ID, nil, models.NotificationLoanOverdue, "t", "b")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read-all", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", bearer(t, []byte(cfg.JWTSecret), user.ID, models.RoleUser))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	unread, _ := repo.CountUnreadForUser(ctx, user.ID)
	if unread != 0 {
		t.Fatalf("unread = %d", unread)
	}
}
