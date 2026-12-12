package verification

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/arthurydalgo/laravext-go"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	if r.User[models.User]().HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	// Keep the intended URL in the session, rather than handing it to this
	// page, so opening the link in the email returns the user there.
	intended, ok := r.Session().Value[string]("url.intended")

	return laravext.Render(laravext.Props{"status": r.Session().Get("status")}).
		Then(func(r *web.Request, _ *web.Response) error {
			if ok {
				r.Session().Put("url.intended", intended)
			}

			return nil
		})
}

func Resend(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return web.JSON(map[string]string{"status": "email-already-verified"})
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "verification-link-sent"})
}

func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard?verified=1")
}
