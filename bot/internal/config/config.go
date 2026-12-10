package config

import (
	"fmt"
	"net/url"
)

type TelegramConfig struct {
	TELEGRAM_TOKEN string
	ADMIN_IDS      []string
}

type DbConfig struct {
	DB_NAME     string
	DB_HOST     string
	DB_PORT     int32
	DB_USERNAME string
	DB_PASSWORD string
}

func (c DbConfig) getDbUrlConnection() string {
	return getDbUrlConnectionFromConfig(c)
}

func getDbUrlConnectionFromConfig(cfg DbConfig) string {
	port := cfg.DB_PORT
	if port == 0 {
		port = 5432
	}

	host := cfg.DB_HOST
	if host == "" {
		host = "localhost"
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DB_USERNAME, cfg.DB_PASSWORD),
		Host:   fmt.Sprintf("%s:%d", host, port),
		Path:   cfg.DB_NAME,
	}

	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()

	return u.String()
}
