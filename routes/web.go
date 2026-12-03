package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/dashboard"
	"app/handlers/incidentactions"
	"app/handlers/incidents"
	"app/handlers/monitorchecks"
	"app/handlers/monitors"
	"app/handlers/monitortoggles"
	"app/handlers/status"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", status.Index).Name("home")
	route.Get("/status/{slug}", status.Show).Name("status.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Post("/login", authhandlers.StoreLogin)
		route.Post("/demo-login", authhandlers.DemoLogin).Name("demo.login")
		route.Get("/register", authhandlers.ShowRegister).Name("register")
		route.Post("/register", authhandlers.StoreRegister)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandlers.DestroyLogin).Name("logout")
		route.Get("/dashboard", dashboard.Index).Name("dashboard")

		route.Get("/monitors/create", monitors.Create).Name("monitors.create")
		route.Post("/monitors/check-all", monitorchecks.StoreAll).Name("monitors.check-all")
		route.Post("/monitors", monitors.Store).Name("monitors.store")
		route.Get("/monitors/{monitor}", monitors.Show).Name("monitors.show")
		route.Get("/monitors/{monitor}/edit", monitors.Edit).Name("monitors.edit")
		route.Put("/monitors/{monitor}", monitors.Update).Name("monitors.update")
		route.Delete("/monitors/{monitor}", monitors.Destroy).Name("monitors.destroy")
		route.Post("/monitors/{monitor}/checks", monitorchecks.Store).Name("monitors.checks.store")
		route.Post("/monitors/{monitor}/toggle", monitortoggles.Store).Name("monitors.toggle")

		route.Get("/incidents", incidents.Index).Name("incidents.index")
		route.Get("/incidents/{incident}", incidents.Show).Name("incidents.show")
		route.Post("/incidents/{incident}/acknowledge", incidentactions.Acknowledge).Name("incidents.acknowledge")
		route.Post("/incidents/{incident}/updates", incidentactions.StoreUpdate).Name("incidents.updates.store")
		route.Post("/incidents/{incident}/resolve", incidentactions.Resolve).Name("incidents.resolve")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
