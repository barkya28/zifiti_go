package config

import (
	"os"
)

// Config holds application configuration (converted from zfship C++ conf).
type Config struct {
	Port         string
	DBDriver     string
	DSN          string
	ZFShipLogins string // ZFSHIP_LOGINS - allowed login emails
	AdminLogins  string // ADMIN_LOGINS
	SessionKey   string
}

// Load reads config from environment (mirrors dmmZfship.conf usage).
func Load() *Config {
	return &Config{
		Port:         getEnv("ZIFITI_PORT", "8080"),
		DBDriver:     getEnv("ZIFITI_DB_DRIVER", "postgres"),
		DSN:          getEnv("ZIFITI_DSN", ""),
		ZFShipLogins: getEnv("ZFSHIP_LOGINS", ""),
		AdminLogins:  getEnv("ADMIN_LOGINS", ""),
		SessionKey:   getEnv("ZIFITI_SESSION_KEY", "zifiti-session"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
