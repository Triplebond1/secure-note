package config

import (
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	JWTSecret       string
	DatabaseURL     string
	DatabaseUrlTest string
	Port            string
}

func Load() (Config, error) {

	secret, exists := os.LookupEnv("JWT_SECRET")
	DATABASE_URL, ok := os.LookupEnv("DATABASE_URL")
	DATABASE_URL_TEST, ok := os.LookupEnv("DATABASE_URL_TEST")
	port := os.Getenv("PORT")

	if port == "" {
		port = "9090"
	}

	if err := validatePort(port); err != nil {
		return Config{}, err
	}

	if !exists || secret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	if len(secret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 bytes")
	}

	if !ok || DATABASE_URL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	if !ok || DATABASE_URL_TEST == "" {
		return Config{}, errors.New("DATABASE_URL_TEST is required")
	}

	err := validateDatabaseURL(DATABASE_URL)

	if err != nil {
		return Config{}, err
	}

	err = validateDatabaseURL(DATABASE_URL_TEST)

	if err != nil {
		return Config{}, err
	}

	return Config{
		JWTSecret:       secret,
		DatabaseURL:     DATABASE_URL,
		DatabaseUrlTest: DATABASE_URL_TEST,
		Port:            port,
	}, nil
}

func validateDatabaseURL(databaseURL string) error {
	parsed, err := url.Parse(databaseURL)
	port := parsed.Port()

	if err != nil {
		return err
	}

	if parsed.Hostname() == "" {
		return errors.New("DATABASE_URL must contain a hostname")
	}

	if strings.Trim(parsed.Path, "/") == "" {
		return errors.New("DATABASE_URL must contain a database name")
	}

	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return errors.New("DATABASE_URL must contain a database scheme that is either postgres or postgresql")
	}

	if port != "" {
		portNumber, err := strconv.Atoi(port)
		if err != nil {
			return errors.New("DATABASE_URL contains an invalid port")
		}

		if portNumber < 1 || portNumber > 65535 {
			return errors.New("DATABASE_URL port must be between 1 and 65535")
		}
	}

	return nil
}

func validatePort(port string) error {

	portNumber, err := strconv.Atoi(port)

	if err != nil {
		return errors.New("invalid port")
	}

	if portNumber < 1 || portNumber > 65535 {
		return errors.New("PORT must be between 1 and 65535")
	}

	return nil
}
