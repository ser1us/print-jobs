package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Printer = factory.New(func(fake *factory.Faker) models.Printer {
	return models.Printer{Name: fake.Name(), Width: 180, Depth: 180, Height: 180, Colors: 1}
})
