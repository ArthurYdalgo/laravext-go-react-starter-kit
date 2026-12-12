package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/arthurydalgo/laravext-go"

	"app/models"
)

func Edit(r *web.Request) *web.Response {
	return laravext.Render(laravext.Props{"mustVerifyEmail": true})
}

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.String, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.String,
			rule.Lowercase,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]()),
		),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Email != user.Email {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
