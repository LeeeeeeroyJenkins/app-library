package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
	"library-app/backend/internal/auth"
	"library-app/backend/internal/config"
	"library-app/backend/internal/middleware"
	"library-app/backend/internal/models"
	"library-app/backend/internal/repository"
)

type Handlers struct {
	cfg  config.Config
	repo *repository.Repo
}

func New(cfg config.Config, repo *repository.Repo) *Handlers {
	return new(Handlers{cfg: cfg, repo: repo})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := readJSON(r, &req); err != nil || req.Email == "" || len(req.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body: need email and password (min 6 chars)"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "hash failed"})
		return
	}
	u, err := h.repo.CreateUser(r.Context(), strings.ToLower(strings.TrimSpace(req.Email)), string(hash), models.RoleUser)
	if err != nil {
		if _, ok := errors.AsType[repository.ErrDuplicateEmail](err); ok {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "email already registered"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	token, err := auth.SignToken([]byte(h.cfg.JWTSecret), u.ID, u.Role, h.cfg.AccessTokenTTL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": u, "access_token": token})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := readJSON(r, &req); err != nil || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	u, err := h.repo.UserByEmail(r.Context(), strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	token, err := auth.SignToken([]byte(h.cfg.JWTSecret), u.ID, u.Role, h.cfg.AccessTokenTTL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":         map[string]any{"id": u.ID, "email": u.Email, "role": u.Role},
		"access_token": token,
	})
}

func (h *Handlers) ListBooks(w http.ResponseWriter, r *http.Request) {
	books, err := h.repo.ListBooks(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": books})
}

type createBookReq struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Copies int    `json:"copies"`
}

func (h *Handlers) CreateBook(w http.ResponseWriter, r *http.Request) {
	var req createBookReq
	if err := readJSON(r, &req); err != nil || req.Title == "" || req.Author == "" || req.Copies < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title, author, copies>=1 required"})
		return
	}
	b, err := h.repo.CreateBook(r.Context(), req.Title, req.Author, req.ISBN, req.Copies)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"book": b})
}

func (h *Handlers) DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := h.repo.DeleteBook(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
			return
		}
		if _, ok := errors.AsType[repository.ErrBookActiveLoans](err); ok {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type borrowReq struct {
	BookID int64 `json:"book_id"`
}

func (h *Handlers) Borrow(w http.ResponseWriter, r *http.Request) {
	var req borrowReq
	if err := readJSON(r, &req); err != nil || req.BookID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "book_id required"})
		return
	}
	uid, _, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	due := time.Now().AddDate(0, 0, h.cfg.LoanDays)
	l, err := h.repo.BorrowBook(r.Context(), uid, req.BookID, due)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
			return
		}
		if _, ok := errors.AsType[repository.ErrNoCopies](err); ok {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.createLoanBorrowedNotification(r, l)
	writeJSON(w, http.StatusCreated, map[string]any{"loan": l})
}

func (h *Handlers) ReturnLoan(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	uid, role, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	librarian := role == models.RoleLibrarian
	now := time.Now()
	l, fine, err := h.repo.ReturnLoan(r.Context(), id, uid, librarian, h.cfg.FinePerDayCents, now)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "loan not found"})
			return
		}
		if _, ok := errors.AsType[repository.ErrForbidden](err); ok {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		if _, ok := errors.AsType[repository.ErrAlreadyReturned](err); ok {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.createLoanReturnedNotification(r, l, fine)
	writeJSON(w, http.StatusOK, map[string]any{"loan": l, "fine_cents": fine})
}

func (h *Handlers) ListLoans(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var loans []models.Loan
	var err error
	if role == models.RoleLibrarian {
		loans, err = h.repo.ListAllLoans(r.Context())
	} else {
		loans, err = h.repo.ListLoansForUser(r.Context(), uid)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"loans": loans})
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := middleware.Auth(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	u, err := h.repo.UserByID(r.Context(), uid)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": u.ID, "email": u.Email, "role": role})
}
