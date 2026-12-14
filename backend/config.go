package main

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port          string
	DatabaseURL   string
	AdminEmail    string
	AdminUsername string
	AdminPassword string
	SessionTTL    time.Duration
	CookieSecure  bool
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadConfig() Config {
	hours, err := strconv.Atoi(getenv("SESSION_TTL_HOURS", "24"))
	if err != nil || hours <= 0 {
		hours = 24
	}
	secure, _ := strconv.ParseBool(getenv("COOKIE_SECURE", "false"))

	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   getenv("DATABASE_URL", ""),
		AdminEmail:    getenv("ADMIN_EMAIL", "admin@example.com"),
		AdminUsername: getenv("ADMIN_USERNAME", "admin"),
		AdminPassword: getenv("ADMIN_PASSWORD", ""),
		SessionTTL:    time.Duration(hours) * time.Hour,
		CookieSecure:  secure,
	}
}
