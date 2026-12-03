package factories

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Social(provider social.Provider, id string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Password = nil
		user.Provider = &provider
		user.ProviderID = &id
	}
}
