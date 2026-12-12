package passwordconfirmation

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/web"
)

type Confirm struct {
	Password string `json:"password"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	if !auth.CheckPassword(r, form.Password) {
		return web.Invalid("password", "The provided password is incorrect.")
	}

	r.Session().Put("auth.password_confirmed_at", date.Now(r).Unix())

	return web.NoContent()
}
