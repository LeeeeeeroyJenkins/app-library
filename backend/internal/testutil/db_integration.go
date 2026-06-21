//go:build integration

package testutil

import (
	"context"
	"embed"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"library-app/backend/internal/models"
	"library-app/backend/internal/repository"
)

//go:embed migrations/*
var migrationsFS embed.FS

const defaultTestDatabaseURL = "postgres://library:library@localhost:5432/library?sslmode=disable"

func SetupRepo(t *testing.T) *repository.Repo {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = defaultTestDatabaseURL
	}

	pool, err := connect(ctx, url)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	bg := context.Background()
	if err := migrate(bg, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := truncate(bg, pool); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	return repository.New(pool)
}

func connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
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
	}
	return nil
}

func truncate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		TRUNCATE notifications, fines, loans, books, users RESTART IDENTITY CASCADE`)
	return err
}

func CreateUser(t *testing.T, repo *repository.Repo, email string) *models.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	u, err := repo.CreateUser(context.Background(), email, string(hash), models.RoleUser)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	return u
}

func CreateBook(t *testing.T, repo *repository.Repo, title string) *models.Book {
	t.Helper()
	b, err := repo.CreateBook(context.Background(), title, "Test Author", "", 3)
	if err != nil {
		t.Fatalf("CreateBook: %v", err)
	}
	return b
}
