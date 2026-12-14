package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := factories.Admin.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@example.com"
	})

	return err
}
