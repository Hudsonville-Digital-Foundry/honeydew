package housefile

import (
	"archive/zip"
	"context"
	"embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path/filepath"

	"go.laravel.com/storage"

	"honeydew/models"
)

//go:embed index.html
var page embed.FS

// Write writes the zip.
func Write(ctx context.Context, w io.Writer, file File) error {
	archive := zip.NewWriter(w)

	data, err := archive.Create("house.json")
	if err != nil {
		return err
	}
	if err := json.MarshalWrite(data, file); err != nil {
		return err
	}

	index, err := archive.Create("index.html")
	if err != nil {
		return err
	}
	if err := render(index, file); err != nil {
		return err
	}

	for _, paper := range file.Papers {
		if err := writePaper(ctx, archive, paper); err != nil {
			return err
		}
	}

	return archive.Close()
}

func writePaper(ctx context.Context, archive *zip.Writer, paper Paper) error {
	source, err := storage.Use(models.PapersDisk).ReadStream(ctx, paper.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer source.Close()

	// Photos and PDFs are already compressed...
	target, err := archive.CreateHeader(&zip.FileHeader{Name: paper.File, Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)

	return err
}

func nameInZip(paper models.Paper) string {
	return fmt.Sprintf("papers/%d%s", paper.ID, filepath.Ext(paper.Path))
}

func render(w io.Writer, file File) error {
	places, things := map[int64]string{}, map[int64]string{}
	for _, place := range file.Places {
		places[place.ID] = place.Name
	}
	for _, thing := range file.Things {
		things[thing.ID] = thing.Name
	}

	name := func(names map[int64]string) func(*int64) string {
		return func(id *int64) string {
			if id == nil {
				return ""
			}
			return names[*id]
		}
	}

	view, err := template.New("index.html").Funcs(template.FuncMap{
		"place": name(places),
		"thing": name(things),
		"thingsIn": func(id int64) []models.Thing {
			found := []models.Thing{}
			for _, thing := range file.Things {
				if (id == 0 && thing.PlaceID == nil) || (thing.PlaceID != nil && *thing.PlaceID == id) {
					found = append(found, thing)
				}
			}
			return found
		},
		"money": func(cents *int64) string { return fmt.Sprintf("$%d.%02d", *cents/100, *cents%100) },
	}).ParseFS(page, "index.html")
	if err != nil {
		return err
	}

	return view.Execute(w, file)
}
