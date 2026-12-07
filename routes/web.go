package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	throttle "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"honeydew/handlers/calendar"
	"honeydew/handlers/completions"
	"honeydew/handlers/currenthouses"
	"honeydew/handlers/entries"
	"honeydew/handlers/guests"
	"honeydew/handlers/home"
	"honeydew/handlers/housefiles"
	"honeydew/handlers/houses"
	"honeydew/handlers/invitations"
	"honeydew/handlers/jobs"
	"honeydew/handlers/jobsteps"
	"honeydew/handlers/members"
	"honeydew/handlers/papers"
	"honeydew/handlers/passwords"
	"honeydew/handlers/people"
	"honeydew/handlers/places"
	"honeydew/handlers/plans"
	"honeydew/handlers/reminders"
	"honeydew/handlers/search"
	"honeydew/handlers/sessions"
	"honeydew/handlers/setup"
	"honeydew/handlers/things"
	"honeydew/handlers/todo"
	"honeydew/handlers/upkeep"
	"honeydew/mcp"
	"honeydew/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/calendar/{token}/house.ics", calendar.Show)
	route.Get("/calendar/{token}/status.json", calendar.Status)

	route.Get("/guest/{token}", guests.Show)
	route.Get("/guest/{token}/papers/{paper}", guests.ShowPaper)
	route.Post("/guest/{token}/report", guests.StoreReport).Middleware(throttle.ThrottlePerHour(10).WithBucket("reports"))

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/forgot-password", passwords.Create)
		route.Post("/forgot-password", passwords.Store).Middleware(throttle.ThrottlePerMinute(5).WithBucket("passwords"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Middleware(throttle.ThrottlePerMinute(5).WithBucket("passwords"))
		route.Get("/setup", setup.Create).Name("setup")
		route.Post("/setup", setup.Store)
		route.Get("/join/{token}", invitations.Show)
		route.Post("/join/{token}", invitations.Update)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/houses/create", houses.Create).Name("houses.create")
		route.Post("/houses", houses.Store)
		route.Post("/houses/import", housefiles.Store).Limits(web.Limits{Uploads: 4 << 30})
	})

	route.Middleware(auth.Authenticate{}, middleware.RequireHouse{}).Group(inTheHouse)
}

// Bare are the routes apps call, with a token in place of a session.
func Bare(route *routing.Router, cfg *config.Config) {
	route.Post("/mcp", mcp.Endpoint)
	route.Get("/mcp", mcp.Unsupported)
	route.Delete("/mcp", mcp.Unsupported)
	route.Get("/.well-known/oauth-protected-resource", mcp.Resource)
	route.Get("/.well-known/oauth-protected-resource/mcp", mcp.Resource)
	route.Get("/.well-known/oauth-authorization-server", mcp.Server)
	route.Post("/oauth/register", mcp.Register).Middleware(throttle.ThrottlePerHour(30).WithBucket("register"))
	route.Post("/oauth/token", mcp.Exchange).Middleware(throttle.ThrottlePerMinute(60).WithBucket("token"))
}

// inTheHouse are the routes about the house the member is looking at.
func inTheHouse(route *routing.Router) {
	route.Get("/", home.Show).Name("home")
	route.Get("/search", search.Index)
	route.Post("/houses/{house}/current", currenthouses.Store)

	route.Post("/rooms", places.Store)
	route.Get("/rooms/{place}", places.Show).Name("places.show")
	route.Put("/rooms/{place}", places.Update)
	route.Delete("/rooms/{place}", places.Destroy)

	route.Get("/things", things.Index).Name("things.index")
	route.Post("/things", things.Store)
	route.Post("/things/picked", things.StorePicked)
	route.Get("/labels", things.Labels)
	route.Get("/things/{thing}", things.Show).Name("things.show")
	route.Put("/things/{thing}", things.Update)
	route.Delete("/things/{thing}", things.Destroy)

	route.Get("/todo", todo.Index).Name("todo")
	route.Post("/upkeep", upkeep.Store)
	route.Put("/upkeep/{upkeep}", upkeep.Update)
	route.Delete("/upkeep/{upkeep}", upkeep.Destroy)
	route.Post("/upkeep/{upkeep}/done", completions.StoreUpkeep)
	route.Post("/upkeep/{upkeep}/later/{until}", completions.UpdateUpkeep)

	route.Post("/jobs", jobs.Store)
	route.Get("/jobs/{job}", jobs.Show).Name("jobs.show")
	route.Put("/jobs/{job}", jobs.Update)
	route.Delete("/jobs/{job}", jobs.Destroy)
	route.Post("/jobs/{job}/done", completions.StoreJob)
	route.Post("/jobs/{job}/steps", jobsteps.Store)
	route.Put("/jobs/{job}/steps/{step}", jobsteps.Update)
	route.Delete("/jobs/{job}/steps/{step}", jobsteps.Destroy)

	route.Get("/timeline", entries.Index)
	route.Post("/entries", entries.Store)
	route.Put("/entries/{entry}", entries.Update)
	route.Delete("/entries/{entry}", entries.Destroy)

	route.Get("/papers", papers.Index)
	route.Post("/papers", papers.Store).Limits(web.Limits{Uploads: 200 << 20})
	route.Get("/papers/{paper}", papers.Show)
	route.Put("/papers/{paper}", papers.Update)
	route.Delete("/papers/{paper}", papers.Destroy)

	route.Get("/people", people.Index).Name("people.index")
	route.Post("/people", people.Store)
	route.Get("/people/{person}", people.Show).Name("people.show")
	route.Put("/people/{person}", people.Update)
	route.Delete("/people/{person}", people.Destroy)

	route.Get("/plans", plans.Index).Name("plans.index")
	route.Post("/plans", plans.Store)
	route.Get("/plans/{plan}", plans.Show).Name("plans.show")
	route.Put("/plans/{plan}", plans.Update)
	route.Delete("/plans/{plan}", plans.Destroy)

	route.Get("/guests", guests.Index)
	route.Post("/guests", guests.Store)
	route.Put("/guests/{guest}", guests.Update)
	route.Delete("/guests/{guest}", guests.Destroy)

	route.Get("/oauth/authorize", mcp.Create)
	route.Post("/oauth/authorize", mcp.Store)
	route.Post("/settings/connections", mcp.StoreToken)
	route.Delete("/settings/connections/{token}", mcp.DestroyToken)
	route.Put("/settings/reminders", reminders.Update)
	route.Post("/settings/phones", reminders.Store)
	route.Delete("/settings/phones", reminders.Destroy)
	route.Get("/settings", houses.Edit)
	route.Put("/settings/house", houses.Update)
	route.Delete("/settings/house", houses.Destroy)
	route.Get("/settings/house/file", housefiles.Show)
	route.Post("/settings/calendar", calendar.Update)
	route.Put("/settings/password", members.Update)
	route.Post("/settings/invitations", invitations.Store)
	route.Delete("/settings/invitations/{invitation}", invitations.Destroy)
	route.Delete("/settings/members/{member}", members.Destroy)
}
