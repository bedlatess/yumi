package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                int
	DatabasePath        string
	JWTSecret           string
	AllowOrigins        string
	GitHubClientID      string
	GitHubClientSecret  string
	GoogleClientID      string
	GoogleClientSecret  string
	OAuthRedirectBase   string
}

func Load() *Config {
	return &Config{
		Port:                getEnvInt("YUMI_SERVER_PORT", 8080),
		DatabasePath:        getEnv("YUMI_DB_PATH", "./yumi.db"),
		JWTSecret:           getEnv("YUMI_JWT_SECRET", "yumi-default-secret-change-in-production"),
		AllowOrigins:        getEnv("YUMI_ALLOW_ORIGINS", "*"),
		GitHubClientID:      getEnv("YUMI_GITHUB_CLIENT_ID", ""),
		GitHubClientSecret:  getEnv("YUMI_GITHUB_CLIENT_SECRET", ""),
		GoogleClientID:      getEnv("YUMI_GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:  getEnv("YUMI_GOOGLE_CLIENT_SECRET", ""),
		OAuthRedirectBase:   getEnv("YUMI_OAUTH_REDIRECT_BASE", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
