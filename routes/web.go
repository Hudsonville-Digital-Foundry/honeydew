package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"honeydew/handlers/calendar"
	"honeydew/handlers/completions"
	"honeydew/handlers/currenthouses"
	"honeydew/handlers/entries"
	"honeydew/handlers/home"
	"honeydew/handlers/housefiles"
	"honeydew/handlers/houses"
	"honeydew/handlers/invitations"
	"honeydew/handlers/jobs"
	"honeydew/handlers/jobsteps"
	"honeydew/handlers/members"
	"honeydew/handlers/papers"
	"honeydew/handlers/people"
	"honeydew/handlers/places"
	"honeydew/handlers/search"
	"honeydew/handlers/sessions"
	"honeydew/handlers/setup"
	"honeydew/handlers/things"
	"honeydew/handlers/todo"
	"honeydew/handlers/upkeep"
	"honeydew/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/calendar/{token}/house.ics", calendar.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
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
