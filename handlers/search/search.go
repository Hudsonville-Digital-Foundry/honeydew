package search

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"honeydew/models"
)

type query struct {
	Q string `json:"q"`
}

// Result is one match. Answer is the fact that matched, so "filter size" shows 16x25x4 right in
// the results.
type Result struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Answer string `json:"answer"`
	URL    string `json:"url"`
}

func Index(r *web.Request) *web.Response {
	input, err := r.Query[query]()
	if err != nil {
		return web.Fail(err)
	}
	results, err := Find(r, input.Q)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Search", inertia.Props{"q": input.Q, "results": results})
}

// Find is everything in the current house that matches all the words.
func Find(ctx context.Context, text string) ([]Result, error) {
	results := []Result{}
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return results, nil
	}
	words = words[:min(len(words), 8)]

	things, err := matching(models.Mine[models.Thing](ctx), words, "name", "maker", "model", "serial", "facts", "notes").OrderBy("name").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, thing := range things {
		facts := thing.Facts.V
		for label, value := range map[string]*string{"Model": thing.Model, "Serial number": thing.Serial} {
			if value != nil {
				facts = append(facts, models.Fact{Label: label, Value: *value})
			}
		}
		results = append(results, Result{"thing", thing.Name, answer(facts, words), urlFor("/things/", thing.ID)})
	}

	places, err := matching(models.Mine[models.Place](ctx), words, "name", "facts", "notes").OrderBy("position").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, place := range places {
		results = append(results, Result{"room", place.Name, answer(place.Facts.V, words), urlFor("/rooms/", place.ID)})
	}

	people, err := matching(models.Mine[models.Person](ctx), words, "name", "trade", "company", "phone", "notes").OrderBy("name").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, person := range people {
		found := Result{Kind: "person", Name: person.Name, URL: urlFor("/people/", person.ID)}
		if person.Phone != nil {
			found.Answer = *person.Phone
		}
		results = append(results, found)
	}

	jobs, err := matching(models.Mine[models.Job](ctx), words, "name", "notes").Latest("id").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, job := range jobs {
		results = append(results, Result{Kind: "job", Name: job.Name, URL: urlFor("/jobs/", job.ID)})
	}

	papers, err := matching(models.Mine[models.Paper](ctx), words, "name", "kind").Latest("id").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, paper := range papers {
		results = append(results, Result{Kind: "paper", Name: paper.Name, URL: urlFor("/papers/", paper.ID)})
	}

	entries, err := matching(models.Mine[models.Entry](ctx), words, "title", "body").Latest("happened_on").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		results = append(results, Result{"entry", entry.Title, entry.HappenedOn.Format("January 2, 2006"), urlFor("/timeline#entry-", entry.ID)})
	}

	return results, nil
}

// matching keeps the rows where every word appears in some column, so "furnace filter" finds the
// furnace by its name and its filter size together.
func matching[T any](q *model.Builder[T], words []string, columns ...string) *model.Builder[T] {
	for _, word := range words {
		pattern := "%" + strings.NewReplacer("%", "", "_", "").Replace(word) + "%"
		q = q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			for _, column := range columns {
				q = q.OrWhereLike(column, pattern, false)
			}

			return q
		})
	}

	return q
}

// answer is the fact that matches the most words.
func answer(facts []models.Fact, words []string) string {
	best, most := "", 0
	for _, fact := range facts {
		if fact.Value == "" {
			continue
		}
		text, matches := strings.ToLower(fact.Label+" "+fact.Value), 0
		for _, word := range words {
			if strings.Contains(text, word) {
				matches++
			}
		}
		if matches > most {
			best, most = fact.Label+": "+fact.Value, matches
		}
	}

	return best
}

func urlFor(path string, id int64) string {
	return path + strconv.FormatInt(id, 10)
}
