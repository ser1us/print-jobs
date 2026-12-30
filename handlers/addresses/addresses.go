package addresses

import (
	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const maxAddresses = 40

// Form uses the lengths that a Swiss QR-bill allows.
type Form struct {
	Name        string `json:"name"`
	Street      string `json:"street"`
	HouseNumber string `json:"house_number"`
	Zip         string `json:"zip"`
	City        string `json:"city"`
	Country     string `json:"country"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(70)),
		rule.Field(&f.Street, rule.Required, rule.Max(70)),
		rule.Field(&f.HouseNumber, rule.Max(16)),
		rule.Field(&f.Zip, rule.Required, rule.Max(16)),
		rule.Field(&f.City, rule.Required, rule.Max(35)),
		rule.Field(&f.Country, rule.Required, rule.In(models.AddressCountries...)),
	)
}

func (f *Form) fill(address *models.Address) {
	address.Name = f.Name
	address.Street = f.Street
	address.HouseNumber = f.HouseNumber
	address.Zip = f.Zip
	address.City = f.City
	address.Country = f.Country
}

type kinds struct {
	Kinds []models.AddressKind `json:"kinds"`
}

func (k *kinds) Rules() validation.Rules {
	return validation.For(k,
		rule.Field(&k.Kinds, rule.Required, rule.Max(2), rule.Distinct, rule.Each(rule.In(models.AddressDelivery, models.AddressBilling))),
	)
}

// Store saves the address once for each kind it's for.
func Store(r *web.Request) *web.Response {
	chosen, err := r.Validate[kinds]()
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	count, err := model.Query[models.Address]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if int(count)+len(chosen.Kinds) > maxAddresses {
		return web.Invalid("name", lang.Get(r, "You have too many addresses. Remove one first."))
	}

	for _, kind := range chosen.Kinds {
		address := models.Address{UserID: user.ID, Kind: kind}
		form.fill(&address)
		if err := model.Create(r, &address); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	address, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(address)
	if err := model.Save(r, address); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	address, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, address); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func find(r *web.Request) (*models.Address, error) {
	address, err := model.FromRoute[models.Address](r)
	if err != nil {
		return nil, err
	}

	return &address, auth.Authorize(r, models.EditAddress(&address))
}
