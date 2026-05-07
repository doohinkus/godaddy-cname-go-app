package main

import (
	"os"
	"strings"
)

type config struct {
	apiKey    string
	apiSecret string
	baseURL   string
}

func loadEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func loadConfig() config {
	return config{
		apiKey:    getEnv("GODADDY_API_KEY", ""),
		apiSecret: getEnv("GODADDY_API_SECRET", ""),
		baseURL:   getEnv("GODADDY_BASE_URL", "https://api.godaddy.com"),
	}
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return strings.TrimSpace(val)
}
