package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// PDF configures document PDFs. An empty ChromeBin means PDFs are not available.
type PDF struct {
	ChromeBin string
}

type Services struct {
	PDF PDF
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		PDF: PDF{ChromeBin: env.String("CHROME_BIN", "")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
