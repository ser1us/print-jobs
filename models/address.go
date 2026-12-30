package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type AddressKind string

const (
	AddressDelivery AddressKind = "delivery"
	AddressBilling  AddressKind = "billing"
)

// AddressCountries are where prints can be sent.
var AddressCountries = []string{"CH", "LI", "DE", "AT", "FR", "IT"}

// Address is one of a user's saved addresses. A user can have several of each kind.
type Address struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"-"`
	Kind        AddressKind `json:"kind"`
	Name        string      `json:"name"`
	Street      string      `json:"street"`
	HouseNumber string      `json:"house_number"`
	Zip         string      `json:"zip"`
	City        string      `json:"city"`
	Country     string      `json:"country"`
	CreatedAt   time.Time   `json:"-"`
	UpdatedAt   time.Time   `json:"-"`
}

// PrintAddress is a copy of the address as it was when the print was submitted.
type PrintAddress struct {
	// ID is the saved address it came from, which may have changed or be gone.
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Street      string `json:"street"`
	HouseNumber string `json:"house_number"`
	Zip         string `json:"zip"`
	City        string `json:"city"`
	Country     string `json:"country"`
}

func (a *Address) ForPrint() *db.JSON[PrintAddress] {
	return &db.JSON[PrintAddress]{V: PrintAddress{
		ID: a.ID, Name: a.Name, Street: a.Street, HouseNumber: a.HouseNumber, Zip: a.Zip, City: a.City, Country: a.Country,
	}}
}

func EditAddress(address *Address) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != address.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
