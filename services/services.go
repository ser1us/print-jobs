package services

import (
	"context"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/homeassistant"
	"app/pricing"
	"app/spoolman"
)

type Services struct {
	Spoolman      *spoolman.Client
	HomeAssistant *homeassistant.Client
	Rates         pricing.Rates
	TwintPhone    string
	BankAccount   *BankAccount
	Admins        []string
	InviteOnly    bool
}

// BankAccount is where customers pay with a Swiss QR-bill.
type BankAccount struct {
	IBAN        string `json:"iban"`
	Name        string `json:"name"`
	Street      string `json:"street"`
	HouseNumber string `json:"house_number"`
	Zip         string `json:"zip"`
	City        string `json:"city"`
}

func New(env *config.Env, app *laravel.App) Services {
	decimal := func(name string, fallback float64) float64 {
		return env.Value(name, fallback, func(text string) (float64, error) {
			return strconv.ParseFloat(text, 64)
		})
	}

	return Services{
		Spoolman:      spoolman.NewClient(env.String("SPOOLMAN_URL")),
		HomeAssistant: homeassistant.NewClient(env.String("HOME_ASSISTANT_WEBHOOK_URL")),
		Rates: pricing.Rates{
			ElectricityPerKWh: decimal("ELECTRICITY_CHF_PER_KWH", 0.30),
			PrinterWatts:      decimal("PRINTER_WATTS", 100),
			GramsPerHour:      decimal("PRINT_GRAMS_PER_HOUR", 20),
			FilamentPerKg:     decimal("DEFAULT_FILAMENT_CHF_PER_KG", 15),
		},
		TwintPhone:  env.String("TWINT_PHONE"),
		BankAccount: bankAccount(env),
		Admins:      env.List("ADMIN_EMAILS"),
		InviteOnly:  env.Bool("INVITE_ONLY", false),
	}
}

func bankAccount(env *config.Env) *BankAccount {
	account := BankAccount{
		IBAN:        env.String("PAYMENT_IBAN"),
		Name:        env.String("PAYMENT_NAME"),
		Street:      env.String("PAYMENT_STREET"),
		HouseNumber: env.String("PAYMENT_HOUSE_NUMBER"),
		Zip:         env.String("PAYMENT_ZIP"),
		City:        env.String("PAYMENT_CITY"),
	}
	if account.IBAN == "" {
		return nil
	}

	return &account
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) IsAdminEmail(email string) bool {
	for _, admin := range s.Admins {
		if strings.EqualFold(strings.TrimSpace(admin), email) {
			return true
		}
	}

	return false
}
