package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                    "testing",
			"APP_DEBUG":                  "true",
			"ADMIN_EMAILS":               "boss@example.com",
			"SPOOLMAN_URL":               "http://spoolman.test",
			"TWINT_PHONE":                "+41 00 000 00 00",
			"PAYMENT_IBAN":               "CH93 0076 2011 6238 5295 7",
			"PAYMENT_NAME":               "Test Shop",
			"PAYMENT_STREET":             "Teststrasse",
			"PAYMENT_HOUSE_NUMBER":       "1",
			"PAYMENT_ZIP":                "8000",
			"PAYMENT_CITY":               "Zürich",
			"BCRYPT_ROUNDS":              "4",
			"BROADCAST_CONNECTION":       "discard",
			"CACHE_STORE":                "memory",
			"FEATURE_STORE":              "memory",
			"HOME_ASSISTANT_WEBHOOK_URL": "",
			"INERTIA_SSR":                "false",
			"MAIL_MAILER":                "log",
			"OTEL_SDK_DISABLED":          "true",
			"QUEUE_CONNECTION":           "sync",
			"SEARCH_ENGINE":              "database",
			"SESSION_DRIVER":             "memory",
			"SMS_SENDER":                 "log",
			"WORKFLOW_STORE":             "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.FakeDisk("local"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
