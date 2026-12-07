package bootstrap

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"honeydew/models"
	"honeydew/starter"
)

type sharedUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Owner bool   `json:"owner"`
}

type choice struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	PlaceID *int64 `json:"place_id,omitempty"`
}

// choices fill the pickers in forms, which can open on any page.
type choices struct {
	Places  []choice `json:"places"`
	Things  []choice `json:"things"`
	People  []choice `json:"people"`
	Members []choice `json:"members"`
	Houses  []choice `json:"houses"`
	// Catalog is the names of what can be added with its upkeep, by group.
	Catalog []shelf `json:"catalog"`
}

type shelf struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{"user": nil, "house": nil, "today": nil, "choices": nil}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}
	props["user"] = sharedUser{ID: user.ID, Name: user.Name, Owner: user.Owner}

	house := models.CurrentHouse(r)
	if house == nil {
		return props, nil
	}
	props["house"] = house
	props["today"] = house.Today(r)
	props["choices"] = inertia.Lazy(loadChoices)

	return props, nil
}

func loadChoices(ctx context.Context) (choices, error) {
	list := choices{Places: []choice{}, Things: []choice{}, People: []choice{}, Members: []choice{}, Houses: []choice{}}

	for _, group := range starter.Catalog() {
		items := shelf{Name: group.Name}
		for _, thing := range group.Things {
			items.Items = append(items.Items, thing.Name)
		}
		list.Catalog = append(list.Catalog, items)
	}

	places, err := models.Places(ctx)
	if err != nil {
		return list, err
	}
	for _, place := range places {
		list.Places = append(list.Places, choice{ID: place.ID, Name: place.Name})
	}

	things, err := models.Mine[models.Thing](ctx).WhereNull("retired_on").OrderBy("name").Get(ctx)
	if err != nil {
		return list, err
	}
	for _, thing := range things {
		list.Things = append(list.Things, choice{ID: thing.ID, Name: thing.Name, PlaceID: thing.PlaceID})
	}

	people, err := models.Mine[models.Person](ctx).OrderBy("name").Get(ctx)
	if err != nil {
		return list, err
	}
	for _, person := range people {
		list.People = append(list.People, choice{ID: person.ID, Name: person.Name})
	}

	members, err := model.Query[models.User]().OrderBy("name").Get(ctx)
	if err != nil {
		return list, err
	}
	for _, member := range members {
		list.Members = append(list.Members, choice{ID: member.ID, Name: member.Name})
	}

	houses, err := model.Query[models.House]().OrderBy("id").Get(ctx)
	if err != nil {
		return list, err
	}
	for _, house := range houses {
		list.Houses = append(list.Houses, choice{ID: house.ID, Name: house.Name})
	}

	return list, nil
}
