package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	DatabaseURL       string
	JWTSecret         string
	LoanDays          int
	FinePerDayCents   int64
	AccessTokenTTL    time.Duration
}

func Load() Config {
	loanDays, _ := strconv.Atoi(getenv("LOAN_DAYS", "14"))
	finePerDay, _ := strconv.ParseInt(getenv("FINE_PER_DAY_CENTS", "5000"), 10, 64) // 50.00 local units per day
	ttlMin, _ := strconv.Atoi(getenv("JWT_TTL_MINUTES", "720"))

	return Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     getenv("DATABASE_URL", "postgres://library:library@localhost:5432/library?sslmode=disable"),
		JWTSecret:       getenv("JWT_SECRET", "dev-secret-change-in-production"),
		LoanDays:        loanDays,
		FinePerDayCents: finePerDay,
		AccessTokenTTL:  time.Duration(ttlMin) * time.Minute,
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
