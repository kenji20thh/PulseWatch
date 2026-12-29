package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/pulsewatch/backend/internal/mailer"
)

type Config struct {
	Env         string
	Port        string
	DatabaseURL string
	JWTSecret   string
	CORSOrigin  string

	// Reverse proxies (IPs or CIDRs) whose X-Forwarded-For is believed. Empty trusts none.
	TrustedProxies []string

	WorkerCount         int  // concurrent monitor checks
	RetentionDays       int  // how long check results are kept
	AllowPrivateTargets bool // DEV ONLY: disables SSRF protection

	MaxMonitorsPerUser int
	MaxServersPerUser  int

	SMTP mailer.Config // email alerts; off when SMTP_HOST is empty
}

func Load() (*Config, error) {
	_ = godotenv.Load() // optional .env file for local development

	c := &Config{
		Env:                 get("APP_ENV", "development"),
		Port:                get("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		CORSOrigin:          get("CORS_ORIGIN", "http://localhost:3000"),
		WorkerCount:         getInt("WORKER_COUNT", 20),
		RetentionDays:       getInt("RETENTION_DAYS", 90),
		AllowPrivateTargets: os.Getenv("ALLOW_PRIVATE_TARGETS") == "true",
		MaxMonitorsPerUser:  getInt("MAX_MONITORS_PER_USER", 20),
		MaxServersPerUser:   getInt("MAX_SERVERS_PER_USER", 5),
		SMTP: mailer.Config{
			Host: os.Getenv("SMTP_HOST"), Port: get("SMTP_PORT", "587"),
			Username: os.Getenv("SMTP_USERNAME"), Password: os.Getenv("SMTP_PASSWORD"),
			From: os.Getenv("SMTP_FROM"),
		},
	}
	proxies, err := parseProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return nil, err
	}
	c.TrustedProxies = proxies
	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if c.WorkerCount < 1 || c.WorkerCount > 500 {
		return nil, errors.New("WORKER_COUNT must be between 1 and 500")
	}
	if c.RetentionDays < 1 {
		return nil, errors.New("RETENTION_DAYS must be at least 1")
	}
	if c.MaxMonitorsPerUser < 1 || c.MaxServersPerUser < 1 {
		return nil, errors.New("MAX_MONITORS_PER_USER and MAX_SERVERS_PER_USER must be at least 1")
	}
	if c.AllowPrivateTargets && c.Env == "production" {
		return nil, errors.New("ALLOW_PRIVATE_TARGETS must not be enabled in production")
	}
	return c, nil
}

// parseProxies reads a comma-separated list of IPs and CIDR ranges.
func parseProxies(v string) ([]string, error) {
	var out []string
	for _, p := range strings.Split(v, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if net.ParseIP(p) == nil {
			_, n, err := net.ParseCIDR(p)
			if err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP address or CIDR range", p)
			}
			if ones, _ := n.Mask.Size(); ones == 0 {
				return nil, fmt.Errorf("TRUSTED_PROXIES: %q would let any client fake its IP", p)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
