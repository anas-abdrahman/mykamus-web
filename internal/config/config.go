// Package config reads the settings from the environment, and from .env when there is one.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config is every setting the server reads.
type Config struct {
	Name           string
	Production     bool
	URL            string // public address, used for canonical links, the sitemap and share pictures
	Address        string
	DatabaseURL    string
	DictionaryPath string
	SSRURL         string // empty: pages are drawn in the browser only
	UmamiScript    string
	UmamiWebsite   string
}

// Load reads the settings. Variables already in the environment win over .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	env := func(name, fallback string) string { return cmp.Or(os.Getenv(name), fallback) }

	config := Config{
		Name:           env("APP_NAME", "MyKamus"),
		Production:     env("APP_ENV", "production") == "production",
		URL:            strings.TrimRight(os.Getenv("APP_URL"), "/"),
		Address:        net.JoinHostPort(env("SERVER_HOST", "127.0.0.1"), env("SERVER_PORT", "3000")),
		DatabaseURL:    env("DATABASE_URL", "postgres://postgres@127.0.0.1:5432/mykamus"),
		DictionaryPath: env("DICTIONARY_PATH", "resources/data/kamus.db"),
		UmamiScript:    os.Getenv("UMAMI_SCRIPT_URL"),
		UmamiWebsite:   os.Getenv("UMAMI_WEBSITE_ID"),
	}
	if env("INERTIA_SSR", "false") == "true" {
		config.SSRURL = env("INERTIA_SSR_URL", "http://127.0.0.1:13714")
	}
	return config, nil
}
