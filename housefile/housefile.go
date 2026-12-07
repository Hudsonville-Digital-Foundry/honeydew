// Package housefile writes a house's whole record to one zip file, and reads one back. It's how a
// house changes hands: the next owner imports it into their own Honeydew, or opens index.html in
// any browser and reads it without one.
//
// The zip holds house.json, with every record; papers/, with the files; and index.html.
package housefile

import (
	"context"

	"honeydew/models"
)

// Format is the version of house.json. Raise it when older code couldn't read the new one.
const Format = 1

type File struct {
	Format  int             `json:"format"`
	House   models.House    `json:"house"`
	Places  []models.Place  `json:"places"`
	Things  []models.Thing  `json:"things"`
	People  []models.Person `json:"people"`
	Upkeep  []models.Upkeep `json:"upkeep"`
	Jobs    []models.Job    `json:"jobs"`
	Entries []models.Entry  `json:"entries"`
	Plans   []models.Plan   `json:"plans"`
	Papers  []Paper         `json:"papers"`
}

// Paper is a paper and where its file is in the zip.
type Paper struct {
	models.Paper
	File string `json:"file"`
}

// Options leave out what the next owner needn't see.
type Options struct {
	Costs  bool
	People bool
}

// Read gathers the current house's record.
func Read(ctx context.Context, options Options) (File, error) {
	file := File{Format: Format, House: *models.CurrentHouse(ctx), People: []models.Person{}, Papers: []Paper{}}

	var err error
	if file.Places, err = models.Places(ctx); err != nil {
		return file, err
	}
	if file.Things, err = models.Mine[models.Thing](ctx).OrderBy("name").OrderBy("id").Get(ctx); err != nil {
		return file, err
	}
	if options.People {
		if file.People, err = models.Mine[models.Person](ctx).OrderBy("name").OrderBy("id").Get(ctx); err != nil {
			return file, err
		}
	}
	if file.Upkeep, err = models.Mine[models.Upkeep](ctx).OrderBy("due_on").OrderBy("id").Get(ctx); err != nil {
		return file, err
	}
	if file.Jobs, err = models.Mine[models.Job](ctx).With("steps").OrderBy("id").Get(ctx); err != nil {
		return file, err
	}
	if file.Entries, err = models.Mine[models.Entry](ctx).OrderByDesc("happened_on").OrderByDesc("id").Get(ctx); err != nil {
		return file, err
	}
	if file.Plans, err = models.Mine[models.Plan](ctx).OrderBy("id").Get(ctx); err != nil {
		return file, err
	}
	papers, err := models.Mine[models.Paper](ctx).OrderBy("id").Get(ctx)
	if err != nil {
		return file, err
	}
	for _, paper := range papers {
		// A receipt is a cost, whatever else it is...
		if !options.Costs && paper.Kind == "receipt" {
			continue
		}
		if !options.People {
			paper.PersonID = nil
		}
		file.Papers = append(file.Papers, Paper{Paper: paper, File: nameInZip(paper)})
	}

	for i := range file.Jobs {
		file.Jobs[i].UserID = nil
		if !options.Costs {
			file.Jobs[i].BudgetCents = nil
		}
		if !options.People {
			file.Jobs[i].PersonID = nil
		}
	}
	for i := range file.Entries {
		if !options.Costs {
			file.Entries[i].CostCents = nil
		}
		if !options.People {
			file.Entries[i].PersonID, file.Entries[i].RecordedBy = nil, nil
		}
	}

	return file, nil
}
