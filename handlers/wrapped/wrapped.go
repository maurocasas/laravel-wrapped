package wrapped

import (
	"crypto/rand"
	"errors"
	"net/http"
	"time"
	_ "time/tzdata"

	"go.laravel.com/cache"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cloud"
	"app/wrapped"
)

const (
	year      = 2026
	retention = 30 * 24 * time.Hour
)

type StoreWrapped struct {
	Token    string `json:"token"`
	Timezone string `json:"timezone"`
}

func (f *StoreWrapped) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required, rule.Max(2000)),
		rule.Field(&f.Timezone, rule.Max(64)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{"year": year})
}

// The token is used for this request only: it is never stored, logged or sent to the browser...
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreWrapped]()
	if err != nil {
		return web.Fail(err)
	}

	loc, err := time.LoadLocation(form.Timezone)
	if err != nil || form.Timezone == "" {
		loc = time.UTC
	}

	result, err := wrapped.Build(r, cloud.New(form.Token), year, loc)
	if message, ok := tokenProblem(err); ok {
		var invalid validation.Errors
		invalid.Add("token", message)

		return web.InvalidErrors(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	id := rand.Text()[:16]
	if err := cache.Put(r, cacheKey(id), result, retention); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("wrapped.show", "wrapped", id)
}

func Demo(r *web.Request) *web.Response {
	return inertia.Render("Wrapped", inertia.Props{"wrapped": wrapped.Demo(year), "demo": true})
}

func Show(r *web.Request) *web.Response {
	result, ok, err := cache.Get[wrapped.Wrapped](r, cacheKey(r.PathValue("wrapped")))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Wrapped", inertia.Props{"wrapped": result})
}

func tokenProblem(err error) (string, bool) {
	switch {
	case errors.Is(err, cloud.ErrUnauthorized):
		return "Laravel Cloud rejected this token. Check that it was copied correctly and hasn't expired.", true
	case errors.Is(err, cloud.ErrForbidden):
		return "This token is missing permissions. It needs at least application.view and environment.view.", true
	}

	return "", false
}

func cacheKey(id string) string {
	return "wrapped:" + id
}
