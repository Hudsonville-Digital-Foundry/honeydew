package housefile

import (
	"archive/zip"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/gabriel-vasile/mimetype"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"

	"honeydew/models"
)

// ErrNotAHouse is a file that isn't a house file this version can read.
var ErrNotAHouse = errors.New("housefile: not a house file")

// A house file comes from a stranger, so a small zip can't be allowed to unpack into a full disk.
const (
	maxRecord = 64 << 20
	maxPaper  = 512 << 20
	maxPapers = 20 << 30
)

// Import adds the house in a zip to this Honeydew. Its records get new IDs.
func Import(ctx context.Context, archive *zip.Reader) (models.House, error) {
	file, err := open(archive)
	if err != nil {
		return models.House{}, err
	}

	stored := []string{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return (&importer{archive: archive, file: &file, stored: &stored}).run(ctx)
	})
	if err != nil {
		for _, path := range stored {
			err = errors.Join(err, storage.Use(models.PapersDisk).Delete(ctx, path))
		}
	}

	return file.House, err
}

func open(archive *zip.Reader) (File, error) {
	var file File

	record, err := archive.Open("house.json")
	if err != nil {
		return file, ErrNotAHouse
	}
	defer record.Close()

	data, err := io.ReadAll(io.LimitReader(record, maxRecord+1))
	if err != nil || len(data) > maxRecord {
		return file, ErrNotAHouse
	}
	if err := json.Unmarshal(data, &file); err != nil || file.Format < 1 || file.Format > Format || file.House.Name == "" {
		return file, ErrNotAHouse
	}

	for _, place := range file.Places {
		if !slices.Contains(models.Floors, place.Floor) {
			return file, ErrNotAHouse
		}
	}
	for _, upkeep := range file.Upkeep {
		if upkeep.Every < 1 || upkeep.Every > 365 || !slices.Contains(models.Units, upkeep.Unit) ||
			!isMonth(upkeep.Month) || !isMonth(upkeep.FromMonth) || !isMonth(upkeep.ToMonth) {
			return file, ErrNotAHouse
		}
	}
	for _, plan := range file.Plans {
		if models.ProblemWith(plan.Items.V) != "" {
			return file, ErrNotAHouse
		}
	}
	stages := []string{models.StageTodo, models.StageWaiting, models.StageDoing, models.StageDone}
	for _, job := range file.Jobs {
		if !slices.Contains(stages, job.Stage) {
			return file, ErrNotAHouse
		}
	}

	return file, nil
}

func isMonth(month *int64) bool {
	return month == nil || (*month >= 1 && *month <= 12)
}

// ids maps the IDs in the file to the ones the records get here.
type ids map[int64]int64

func (m ids) of(old *int64) *int64 {
	if old == nil {
		return nil
	}
	if id, ok := m[*old]; ok {
		return &id
	}

	return nil
}

type importer struct {
	archive  *zip.Reader
	file     *File
	stored   *[]string
	unpacked int64

	places, things, people, upkeep, jobs, entries, papers ids
}

func (i *importer) run(ctx context.Context) error {
	i.places, i.things, i.people, i.upkeep, i.jobs, i.entries, i.papers = ids{}, ids{}, ids{}, ids{}, ids{}, ids{}, ids{}

	house := &i.file.House
	house.ID, house.CalendarToken = 0, str.Random(40)
	if err := model.Create(ctx, house); err != nil {
		return err
	}

	for _, place := range i.file.Places {
		old := place.ID
		place.ID, place.HouseID = 0, house.ID
		place.Facts.V = models.CleanFacts(place.Facts.V)
		if err := model.Create(ctx, &place); err != nil {
			return err
		}
		i.places[old] = place.ID
	}
	for _, person := range i.file.People {
		old := person.ID
		person.ID, person.HouseID = 0, house.ID
		if err := model.Create(ctx, &person); err != nil {
			return err
		}
		i.people[old] = person.ID
	}
	for _, thing := range i.file.Things {
		old := thing.ID
		thing.ID, thing.HouseID, thing.Place = 0, house.ID, nil
		thing.PlaceID = i.places.of(thing.PlaceID)
		thing.Facts.V = models.CleanFacts(thing.Facts.V)
		if err := model.Create(ctx, &thing); err != nil {
			return err
		}
		i.things[old] = thing.ID
	}
	for _, upkeep := range i.file.Upkeep {
		old := upkeep.ID
		upkeep.ID, upkeep.HouseID, upkeep.Thing, upkeep.Place = 0, house.ID, nil, nil
		upkeep.ThingID, upkeep.PlaceID = i.things.of(upkeep.ThingID), i.places.of(upkeep.PlaceID)
		if err := model.Create(ctx, &upkeep); err != nil {
			return err
		}
		i.upkeep[old] = upkeep.ID
	}
	if err := i.importJobs(ctx); err != nil {
		return err
	}
	for _, entry := range i.file.Entries {
		old := entry.ID
		entry.ID, entry.HouseID = 0, house.ID
		entry.Thing, entry.Place, entry.Person, entry.Papers = nil, nil, nil, nil
		entry.ThingID, entry.PlaceID, entry.PersonID = i.things.of(entry.ThingID), i.places.of(entry.PlaceID), i.people.of(entry.PersonID)
		entry.JobID, entry.UpkeepID = i.jobs.of(entry.JobID), i.upkeep.of(entry.UpkeepID)
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
		i.entries[old] = entry.ID
	}

	for _, paper := range i.file.Papers {
		if err := i.importPaper(ctx, paper); err != nil {
			return err
		}
	}
	for _, plan := range i.file.Plans {
		plan.ID, plan.HouseID, plan.Place, plan.Job = 0, house.ID, nil, nil
		plan.PlaceID, plan.JobID, plan.BackdropID = i.places.of(plan.PlaceID), i.jobs.of(plan.JobID), i.papers.of(plan.BackdropID)
		if err := model.Create(ctx, &plan); err != nil {
			return err
		}
	}

	return nil
}

func (i *importer) importJobs(ctx context.Context) error {
	for _, job := range i.file.Jobs {
		old, steps := job.ID, job.Steps
		job.ID, job.HouseID, job.UserID = 0, i.file.House.ID, nil
		job.Tags.V = models.CleanTags(job.Tags.V)
		job.Thing, job.Place, job.Person, job.User, job.Steps = nil, nil, nil, nil, nil
		job.ThingID, job.PlaceID, job.PersonID = i.things.of(job.ThingID), i.places.of(job.PlaceID), i.people.of(job.PersonID)
		if err := model.Create(ctx, &job); err != nil {
			return err
		}
		i.jobs[old] = job.ID

		for _, step := range steps {
			step.ID, step.JobID = 0, job.ID
			if err := model.Create(ctx, &step); err != nil {
				return err
			}
		}
	}

	return nil
}

var extension = regexp.MustCompile(`^\.[a-zA-Z0-9]{1,10}$`)

func (i *importer) importPaper(ctx context.Context, item Paper) error {
	source, err := i.archive.Open(item.File)
	if err != nil {
		return nil // The file was already missing when the house was exported...
	}
	defer source.Close()

	path := str.Random(40)
	if ext := filepath.Ext(item.File); extension.MatchString(ext) {
		path += ext
	}
	*i.stored = append(*i.stored, path)

	counted := &counter{r: io.LimitReader(source, maxPaper+1)}
	disk := storage.Use(models.PapersDisk)
	if err := disk.WriteStream(ctx, path, counted); err != nil {
		return err
	}
	if i.unpacked += counted.n; counted.n > maxPaper || i.unpacked > maxPapers {
		return fmt.Errorf("%w: its papers are too big", ErrNotAHouse)
	}

	saved, err := disk.ReadStream(ctx, path)
	if err != nil {
		return err
	}
	defer saved.Close()
	kind, err := mimetype.DetectReader(saved)
	if err != nil {
		return err
	}

	paper := models.Paper{
		HouseID: i.file.House.ID, Name: item.Name, Kind: item.Kind, Path: path, Mime: kind.String(), Size: counted.n,
		ThingID: i.things.of(item.ThingID), PlaceID: i.places.of(item.PlaceID), JobID: i.jobs.of(item.JobID),
		EntryID: i.entries.of(item.EntryID), PersonID: i.people.of(item.PersonID), CreatedAt: item.CreatedAt,
	}
	if !slices.Contains(models.PaperKinds, paper.Kind) {
		paper.Kind = "other"
	}

	if err := model.Create(ctx, &paper); err != nil {
		return err
	}
	i.papers[item.ID] = paper.ID

	return nil
}

type counter struct {
	r io.Reader
	n int64
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)

	return n, err
}
