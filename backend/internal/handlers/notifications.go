package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"library-app/backend/internal/middleware"
	"library-app/backend/internal/models"
	"library-app/backend/internal/repository"
)

func (h *Handlers) ListNotifications(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	notifications, err := h.repo.ListNotificationsForUser(r.Context(), uid, 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	unread, err := h.repo.CountUnreadForUser(r.Context(), uid)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if notifications == nil {
		notifications = []models.Notification{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notifications": notifications,
		"unread_count":  unread,
	})
}

func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := h.repo.MarkNotificationRead(r.Context(), uid, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "notification not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if err := h.repo.MarkAllNotificationsRead(r.Context(), uid); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) createLoanBorrowedNotification(r *http.Request, loan *models.Loan) {
	title, err := h.repo.BookTitle(r.Context(), loan.BookID)
	if err != nil {
		return
	}
	loanID := loan.ID
	_, _ = h.repo.CreateNotification(r.Context(), loan.UserID, &loanID, models.NotificationLoanBorrowed,
		"Книга выдана",
		"Вы взяли «"+title+"». Верните до "+repository.FormatDueDate(loan.DueAt)+".",
	)
}

func (h *Handlers) createLoanReturnedNotification(r *http.Request, loan *models.Loan, fineCents int64) {
	title, err := h.repo.BookTitle(r.Context(), loan.BookID)
	if err != nil {
		return
	}
	loanID := loan.ID
	if fineCents > 0 {
		_, _ = h.repo.CreateNotification(r.Context(), loan.UserID, &loanID, models.NotificationLoanReturnedFine,
			"Возврат с просрочкой",
			"Книга «"+title+"» возвращена. Начислен штраф: "+repository.FormatFineRub(fineCents)+" руб.",
		)
		return
	}
	_, _ = h.repo.CreateNotification(r.Context(), loan.UserID, &loanID, models.NotificationLoanReturned,
		"Книга возвращена",
		"Книга «"+title+"» успешно возвращена в срок.",
	)
}
