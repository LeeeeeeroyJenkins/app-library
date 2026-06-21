package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"library-app/backend/internal/config"
	"library-app/backend/internal/db"
	"library-app/backend/internal/handlers"
	appmw "library-app/backend/internal/middleware"
	"library-app/backend/internal/models"
	"library-app/backend/internal/notifier"
	"library-app/backend/internal/repository"
)

//go:embed migrations/*
var migrationsFS embed.FS

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	if err := runMigrations(ctx, pool); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	if err := seedLibrarian(ctx, pool, cfg); err != nil {
		log.Fatalf("seed: %v", err)
	}

	repo := repository.New(pool)
	h := handlers.New(cfg, repo)

	notifierCtx, stopNotifier := context.WithCancel(context.Background())
	defer stopNotifier()
	go notifier.Run(notifierCtx, repo, notifier.Config{
		Interval:   time.Duration(cfg.NotifierIntervalMinutes) * time.Minute,
		DueSoonFor: time.Duration(cfg.DueSoonHours) * time.Hour,
	})

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", h.Register)
		r.Post("/auth/login", h.Login)
		r.Get("/books", h.ListBooks)

		r.Group(func(r chi.Router) {
			r.Use(appmw.JWT([]byte(cfg.JWTSecret)))
			r.Get("/me", h.Me)
			r.Get("/loans", h.ListLoans)
			r.Post("/loans", h.Borrow)
			r.Post("/loans/{id}/return", h.ReturnLoan)
			r.Get("/notifications", h.ListNotifications)
			r.Patch("/notifications/{id}/read", h.MarkNotificationRead)
			r.Post("/notifications/read-all", h.MarkAllNotificationsRead)

			r.Group(func(r chi.Router) {
				r.Use(appmw.RequireRole(models.RoleLibrarian))
				r.Post("/books", h.CreateBook)
				r.Delete("/books/{id}", h.DeleteBook)
			})
		})
	})

	srv := new(http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	})

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	stopNotifier()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		b, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(b)); err != nil {
			return err
		}
		log.Printf("migration applied: %s", name)
	}
	return nil
}

func seedLibrarian(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.SeedLibrarianPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, 'librarian')
		ON CONFLICT (email) DO NOTHING`,
		cfg.SeedLibrarianEmail, string(hash))
	return err
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
