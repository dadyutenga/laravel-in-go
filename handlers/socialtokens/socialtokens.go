package socialtokens

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type CodeExchange struct {
	Code       string `json:"code"`
	DeviceName string `json:"device_name"`
}

func (f *CodeExchange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CodeExchange]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.RedeemLoginCode(r, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("code", "This login code is invalid or has expired.")
	}

	token, err := actions.IssueToken(r, user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"token": token, "user": user})
}
