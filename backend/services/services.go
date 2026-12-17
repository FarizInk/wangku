package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/scan"
)

type Services struct {
	AI scan.Extractor
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{AI: scan.NineRouter{}}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
