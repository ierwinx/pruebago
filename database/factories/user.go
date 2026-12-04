package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes a read-only user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Username: fake.Unique().Email(),
		Rol:      models.Consulta,
		Password: fake.Password(),
	}
})

func Editor(_ *factory.Faker, user *models.User) {
	user.Rol = models.Editor
}
