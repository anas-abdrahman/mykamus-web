// Package tests holds the application's tests.
package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New starts the application for a test, with an empty database.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"COMMUNITY_ENABLED":    "false",
			"WORD_LISTS_ENABLED":   "false",
			"TASRIF_ENABLED":       "false",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"UMAMI_SCRIPT_URL":     "",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
