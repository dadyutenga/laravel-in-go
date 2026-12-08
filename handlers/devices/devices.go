package devices

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Device struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Current   bool      `json:"current"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.AccessToken]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Latest("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	current := r.BearerToken()
	devices := make([]Device, 0, len(tokens))
	for i := range tokens {
		devices = append(devices, Device{
			ID:        tokens[i].ID,
			Name:      tokens[i].Name,
			Current:   actions.TokenMatches(&tokens[i], current),
			CreatedAt: tokens[i].CreatedAt,
			UpdatedAt: tokens[i].UpdatedAt,
		})
	}

	return web.JSON(devices)
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.AccessToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteAccessToken(&token)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
