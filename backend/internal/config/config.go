package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const defaultJWTSecret = "dev-secret-change-in-production"

type Config struct {
	Port                    string
	DatabaseURL             string
	JWTSecret               string
	LoanDays                int
	FinePerDayCents         int64
	AccessTokenTTL          time.Duration
	SeedLibrarianEmail      string
	SeedLibrarianPassword   string
	NotifierIntervalMinutes int
	DueSoonHours            int
}

func Load() (Config, error) {
	_ = godotenv.Load()

	loanDays, err := envInt("LOAN_DAYS", 14)
	if err != nil {
		return Config{}, fmt.Errorf("LOAN_DAYS: %w", err)
	}
	if loanDays < 1 {
		return Config{}, errors.New("LOAN_DAYS must be >= 1")
	}

	finePerDay, err := envInt64("FINE_PER_DAY_CENTS", 5000)
	if err != nil {
		return Config{}, fmt.Errorf("FINE_PER_DAY_CENTS: %w", err)
	}
	if finePerDay < 0 {
		return Config{}, errors.New("FINE_PER_DAY_CENTS must be >= 0")
	}

	ttlMin, err := envInt("JWT_TTL_MINUTES", 720)
	if err != nil {
		return Config{}, fmt.Errorf("JWT_TTL_MINUTES: %w", err)
	}
	if ttlMin < 1 {
		return Config{}, errors.New("JWT_TTL_MINUTES must be >= 1")
	}

	port := envString("PORT", "8080")
	if port == "" {
		return Config{}, errors.New("PORT must not be empty")
	}

	databaseURL := envString("DATABASE_URL", "postgres://library:library@localhost:5432/library?sslmode=disable")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL must not be empty")
	}

	jwtSecret := envString("JWT_SECRET", defaultJWTSecret)
	if jwtSecret == "" {
		return Config{}, errors.New("JWT_SECRET must not be empty")
	}
	if envString("APP_ENV", "") == "production" && jwtSecret == defaultJWTSecret {
		return Config{}, errors.New("JWT_SECRET must be changed when APP_ENV=production")
	}

	seedEmail := envString("SEED_LIBRARIAN_EMAIL", "librarian@library.local")
	seedPassword := envString("SEED_LIBRARIAN_PASSWORD", "librarian123")
	if seedEmail == "" || seedPassword == "" {
		return Config{}, errors.New("SEED_LIBRARIAN_EMAIL and SEED_LIBRARIAN_PASSWORD must not be empty")
	}

	notifierMin, err := envInt("NOTIFIER_INTERVAL_MINUTES", 60)
	if err != nil {
		return Config{}, fmt.Errorf("NOTIFIER_INTERVAL_MINUTES: %w", err)
	}
	if notifierMin < 1 {
		return Config{}, errors.New("NOTIFIER_INTERVAL_MINUTES must be >= 1")
	}

	dueSoonHours, err := envInt("DUE_SOON_HOURS", 24)
	if err != nil {
		return Config{}, fmt.Errorf("DUE_SOON_HOURS: %w", err)
	}
	if dueSoonHours < 1 {
		return Config{}, errors.New("DUE_SOON_HOURS must be >= 1")
	}

	return Config{
		Port:                    port,
		DatabaseURL:             databaseURL,
		JWTSecret:               jwtSecret,
		LoanDays:                loanDays,
		FinePerDayCents:         finePerDay,
		AccessTokenTTL:          time.Duration(ttlMin) * time.Minute,
		SeedLibrarianEmail:      seedEmail,
		SeedLibrarianPassword:   seedPassword,
		NotifierIntervalMinutes: notifierMin,
		DueSoonHours:            dueSoonHours,
	}, nil
}

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envInt(key string, def int) (int, error) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", v)
	}
	return n, nil
}

func envInt64(key string, def int64) (int64, error) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", v)
	}
	return n, nil
}
