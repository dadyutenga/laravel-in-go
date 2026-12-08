package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(r *web.Request) (bool, error) {
		return models.CurrentUser(r) != nil, nil
	})
}
