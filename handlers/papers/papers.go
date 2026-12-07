package papers

import (
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

// inline are the types a browser shows in place. Anything else downloads, so an uploaded HTML or
// SVG file never runs as part of Honeydew.
var inline = []string{"image/jpeg", "image/png", "image/gif", "image/webp", "application/pdf"}

type NewPapers struct {
	Files    []*web.Upload `json:"files"`
	Kind     string        `json:"kind"`
	ThingID  *int64        `json:"thing_id"`
	PlaceID  *int64        `json:"place_id"`
	JobID    *int64        `json:"job_id"`
	EntryID  *int64        `json:"entry_id"`
	PersonID *int64        `json:"person_id"`
}

func (f *NewPapers) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Files, rule.Required, rule.Max(20), rule.Each(rule.File)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.PaperKinds...)),
	)
}

type Edit struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (f *Edit) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.PaperKinds...)),
	)
}

func Index(r *web.Request) *web.Response {
	papers, err := models.Mine[models.Paper](r).With("thing", "place").Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Papers", inertia.Props{"papers": papers})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPapers]()
	if err != nil {
		return web.Fail(err)
	}
	links := models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID, JobID: form.JobID, EntryID: form.EntryID, PersonID: form.PersonID}
	if field, err := links.Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick something in this house.")
	}

	for _, file := range form.Files {
		path, err := file.Store(r, storage.Use(models.PapersDisk), "")
		if err != nil {
			return web.Fail(err)
		}
		mime, _, _ := strings.Cut(file.ContentType(), ";")
		paper := models.Paper{
			HouseID: models.CurrentHouse(r).ID, Name: nameOf(file.Name), Kind: form.Kind,
			Path: path, Mime: mime, Size: file.Size,
			ThingID: form.ThingID, PlaceID: form.PlaceID, JobID: form.JobID, EntryID: form.EntryID, PersonID: form.PersonID,
		}
		if err := model.Create(r, &paper); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Filed")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	paper, err := models.Mine[models.Paper](r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	return Serve(&paper)
}

// Serve shows a paper in the browser when that's safe, and downloads it otherwise.
func Serve(paper *models.Paper) *web.Response {
	disk := storage.Use(models.PapersDisk)
	if slices.Contains(inline, paper.Mime) {
		return web.DiskFile(disk, paper.Path).
			WithHeader("Content-Type", paper.Mime).
			WithHeader("X-Content-Type-Options", "nosniff").
			WithHeader("Cache-Control", "private, max-age=86400")
	}

	return web.DiskDownload(disk, paper.Path, paper.Name+filepath.Ext(paper.Path)).
		WithHeader("X-Content-Type-Options", "nosniff")
}

func Update(r *web.Request) *web.Response {
	paper, err := models.Mine[models.Paper](r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Edit]()
	if err != nil {
		return web.Fail(err)
	}
	paper.Name, paper.Kind = form.Name, form.Kind
	if err := model.Save(r, &paper); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	paper, err := models.Mine[models.Paper](r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := storage.Use(models.PapersDisk).Delete(r, paper.Path); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func nameOf(file string) string {
	name := []rune(strings.TrimSpace(strings.TrimSuffix(file, filepath.Ext(file))))
	if len(name) == 0 {
		return "Untitled"
	}

	return string(name[:min(len(name), 200)])
}
