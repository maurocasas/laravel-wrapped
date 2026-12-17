package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/wrapped"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", wrapped.Create).Name("wrapped.create")
	route.Post("/wrapped", wrapped.Store).Name("wrapped.store").
		Middleware(middleware.ThrottlePerMinute(5))
	route.Get("/demo", wrapped.Demo).Name("wrapped.demo")
	route.Get("/wrapped/{wrapped}", wrapped.Show).Name("wrapped.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
