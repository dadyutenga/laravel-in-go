package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/frontend"
)

type Services struct {
	Frontend frontend.App
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Frontend: frontend.App{URL: env.String("FRONTEND_URL", "http://localhost:3000")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
