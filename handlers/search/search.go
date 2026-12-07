package search

import (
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

// result is one match. Answer is the fact that matched, so "filter size" shows 16x25x4 right in
// the results.
type result struct {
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
	words := strings.Fields(strings.ToLower(input.Q))
	results := []result{}
	if len(words) > 0 {
		if results, err = find(r, words[:min(len(words), 8)]); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Search", inertia.Props{"q": input.Q, "results": results})
}

func find(r *web.Request, words []string) ([]result, error) {
	results := []result{}

	things, err := matching(models.Mine[models.Thing](r), words, "name", "maker", "model", "serial", "facts", "notes").OrderBy("name").Limit(30).Get(r)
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
		results = append(results, result{"thing", thing.Name, answer(facts, words), urlFor("/things/", thing.ID)})
	}

	places, err := matching(models.Mine[models.Place](r), words, "name", "facts", "notes").OrderBy("position").Limit(30).Get(r)
	if err != nil {
		return nil, err
	}
	for _, place := range places {
		results = append(results, result{"room", place.Name, answer(place.Facts.V, words), urlFor("/rooms/", place.ID)})
	}

	people, err := matching(models.Mine[models.Person](r), words, "name", "trade", "company", "phone", "notes").OrderBy("name").Limit(30).Get(r)
	if err != nil {
		return nil, err
	}
	for _, person := range people {
		found := result{Kind: "person", Name: person.Name, URL: urlFor("/people/", person.ID)}
		if person.Phone != nil {
			found.Answer = *person.Phone
		}
		results = append(results, found)
	}

	jobs, err := matching(models.Mine[models.Job](r), words, "name", "notes").Latest("id").Limit(30).Get(r)
	if err != nil {
		return nil, err
	}
	for _, job := range jobs {
		results = append(results, result{Kind: "job", Name: job.Name, URL: urlFor("/jobs/", job.ID)})
	}

	papers, err := matching(models.Mine[models.Paper](r), words, "name", "kind").Latest("id").Limit(30).Get(r)
	if err != nil {
		return nil, err
	}
	for _, paper := range papers {
		results = append(results, result{Kind: "paper", Name: paper.Name, URL: urlFor("/papers/", paper.ID)})
	}

	entries, err := matching(models.Mine[models.Entry](r), words, "title", "body").Latest("happened_on").Limit(30).Get(r)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		results = append(results, result{"entry", entry.Title, entry.HappenedOn.Format("January 2, 2006"), urlFor("/timeline#entry-", entry.ID)})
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
