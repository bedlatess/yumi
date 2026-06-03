package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Name       string
	ServerURLs []string
	Token      string
	Interval   int // metrics collection interval in seconds
}

func Load() *Config {
	name := getEnv("YUMI_AGENT_NAME", "")
	if name == "" {
		name, _ = os.Hostname()
	}
	return &Config{
		Name:       name,
		ServerURLs: parseServerURLs(getServerURLsEnv()),
		Token:      getEnv("YUMI_TOKEN", ""),
		Interval:   getEnvInt("YUMI_INTERVAL", 5),
	}
}

func getServerURLsEnv() string {
	for _, key := range []string{"SERVER_URL", "SERVER_URLS", "YUMI_SERVER_URLS"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return "ws://localhost:8080/ws/agent"
}

func parseServerURLs(s string) []string {
	var urls []string
	for _, u := range strings.Split(s, ",") {
		u = strings.TrimSpace(u)
		if u != "" {
			urls = append(urls, u)
		}
	}
	return urls
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && i > 0 {
			return i
		}
	}
	return fallback
}
