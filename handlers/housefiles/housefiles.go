// Package housefiles downloads a house as a file and brings one in.
package housefiles

import (
	"archive/zip"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/housefile"
	"honeydew/models"
)

type Include struct {
	Costs  bool `json:"costs"`
	People bool `json:"people"`
}

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File))
}

func Show(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Owner {
		return web.Abort(http.StatusForbidden)
	}
	include, err := r.Query[Include]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := housefile.Read(r, housefile.Options{Costs: include.Costs, People: include.People})
	if err != nil {
		return web.Fail(err)
	}

	name := str.Slug(file.House.Name)
	if name == "" {
		name = "house"
	}

	return web.StreamDownload(name+".zip", func(w io.Writer) error {
		return housefile.Write(r, w, file)
	})
}

func Store(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Owner {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	archive, err := zip.OpenReader(form.File.Path())
	if err != nil {
		return notAHouse()
	}
	defer archive.Close()

	house, err := housefile.Import(r, &archive.Reader)
	if errors.Is(err, housefile.ErrNotAHouse) {
		return notAHouse()
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"house_id": house.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Welcome to "+house.Name)

	return web.RedirectRoute("home")
}

func notAHouse() *web.Response {
	return web.Invalid("file", "That isn't a house file this version of Honeydew can read.")
}
