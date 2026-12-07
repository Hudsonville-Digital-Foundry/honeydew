package feature_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"honeydew/models"
	"honeydew/tests"
)

func TestUploadedPagesDownloadInsteadOfRunning(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)

	c.ActingAs(owner).Upload("/papers", url.Values{"kind": {"manual"}},
		webtest.File{Field: "files[]", Name: "evil.html", Content: []byte("<html><script>alert(1)</script></html>")},
		webtest.File{Field: "files[]", Name: "manual.pdf", Content: []byte("%PDF-1.4\n")})
	papers, err := model.Query[models.Paper]().OrderBy("id").Get(c.Context())
	tests.Must(t, err)
	if len(papers) != 2 || papers[0].Name != "evil" {
		t.Fatalf("filed %+v", papers)
	}

	page := c.ActingAs(owner).Get(fmt.Sprintf("/papers/%d", papers[0].ID)).AssertOK()
	if !strings.HasPrefix(page.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("an HTML upload is served as %q", page.Header.Get("Content-Disposition"))
	}
	pdf := c.ActingAs(owner).Get(fmt.Sprintf("/papers/%d", papers[1].ID)).AssertOK()
	if pdf.Header.Get("Content-Type") != "application/pdf" || strings.HasPrefix(pdf.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("a PDF is served with %v", pdf.Header)
	}
	c.NewBrowser().Get(fmt.Sprintf("/papers/%d", papers[1].ID)).AssertRedirect("/login")
}

func TestAHouseMovesToAnotherHoneydew(t *testing.T) {
	from := tests.New(t)
	seller, house := tests.Household(t, from)
	ctx := tests.In(from, house)

	room := models.Place{HouseID: house.ID, Name: "Utility <room>", Floor: "basement"}
	room.Facts.V = []models.Fact{{Label: "Wall color", Value: "Gray"}}
	tests.Must(t, model.Create(ctx, &room))
	plumber := models.Person{HouseID: house.ID, Name: "Pat the plumber"}
	tests.Must(t, model.Create(ctx, &plumber))
	heater := models.Thing{HouseID: house.ID, PlaceID: &room.ID, Name: "Water heater"}
	heater.Facts.V = []models.Fact{}
	tests.Must(t, model.Create(ctx, &heater))
	tests.Must(t, model.Create(ctx, &models.Upkeep{HouseID: house.ID, ThingID: &heater.ID, Name: "Flush it", Every: 1, Unit: "years", DueOn: tests.Date(t, "2027-01-01")}))
	job := models.Job{HouseID: house.ID, ThingID: &heater.ID, Name: "Replace valve", Stage: "doing", UserID: &seller.ID, BudgetCents: new(int64(5000))}
	tests.Must(t, model.Create(ctx, &job))
	tests.Must(t, model.Create(ctx, &models.JobStep{JobID: job.ID, Name: "Buy valve"}))
	tests.Must(t, model.Create(ctx, &models.Entry{
		HouseID: house.ID, Kind: "note", Title: "Installed", HappenedOn: tests.Date(t, "2020-05-01"),
		ThingID: &heater.ID, JobID: &job.ID, PersonID: &plumber.ID, CostCents: new(int64(123456)), RecordedBy: &seller.Name,
	}))
	plan := models.Plan{HouseID: house.ID, Name: "Closet", PlaceID: &room.ID, JobID: &job.ID}
	plan.Items.V = models.RectangleRoom(60, 30)
	tests.Must(t, model.Create(ctx, &plan))
	for _, kind := range []string{"manual", "receipt"} {
		from.ActingAs(seller).Upload("/papers", url.Values{"kind": {kind}, "thing_id": {fmt.Sprint(heater.ID)}},
			webtest.File{Field: "files[]", Name: kind + ".pdf", Content: []byte("%PDF-1.4\n" + kind)})
	}

	everything := from.ActingAs(seller).Get("/settings/house/file?costs=true&people=true").AssertOK().Body
	private := from.ActingAs(seller).Get("/settings/house/file?costs=false&people=false").AssertOK().Body

	for name, contents := range unzip(t, private) {
		for _, secret := range []string{"123456", "1234.56", "Pat the plumber", "Olive", "5000", "receipt"} {
			if strings.Contains(contents, secret) {
				t.Errorf("%s gives away %q", name, secret)
			}
		}
	}
	if page := unzip(t, everything)["index.html"]; !strings.Contains(page, "Utility &lt;room&gt;") || !strings.Contains(page, "$1234.56") {
		t.Errorf("the readable copy is\n%s", page)
	}

	to := tests.New(t)
	buyer, _ := tests.Household(t, to)
	to.ActingAs(buyer).Upload("/houses/import", nil, webtest.File{Field: "file", Name: "house.zip", Content: []byte("not a zip")}).AssertInvalid("file")
	to.ActingAs(buyer).Upload("/houses/import", nil, webtest.File{Field: "file", Name: "house.zip", Content: []byte(everything)}).AssertRedirect("/")

	entry, err := model.Query[models.Entry]().With("thing.place", "person").First(to.Context())
	tests.Must(t, err)
	if entry.Thing.Place.Name != "Utility <room>" || entry.Person.Name != "Pat the plumber" || *entry.CostCents != 123456 || *entry.RecordedBy != "Olive" {
		t.Errorf("the history arrived as %+v", entry)
	}
	moved, err := model.Query[models.Job]().With("steps").First(to.Context())
	tests.Must(t, err)
	if len(moved.Steps) != 1 || moved.UserID != nil || *entry.JobID != moved.ID {
		t.Errorf("the job arrived as %+v", moved)
	}
	drawn, err := model.Query[models.Plan]().First(to.Context())
	tests.Must(t, err)
	if len(drawn.Items.V) != 4 || *drawn.JobID != moved.ID {
		t.Errorf("the plan arrived as %+v", drawn)
	}
	papers, err := model.Query[models.Paper]().OrderBy("id").Get(to.Context())
	tests.Must(t, err)
	if len(papers) != 2 || papers[0].Mime != "application/pdf" || *papers[0].ThingID != entry.Thing.ID {
		t.Fatalf("the papers arrived as %+v", papers)
	}
	tests.Must(t, model.Refresh(to.Context(), buyer))
	if body := to.ActingAs(buyer).Get(fmt.Sprintf("/papers/%d", papers[0].ID)).AssertOK().Body; body != "%PDF-1.4\nmanual" {
		t.Errorf("the manual reads %q", body)
	}
}

func TestDeletingAHouseDeletesItsPapers(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	c.ActingAs(owner).Upload("/papers", url.Values{"kind": {"manual"}}, webtest.File{Field: "files[]", Name: "a.pdf", Content: []byte("%PDF-1.4\n")})
	paper, err := model.Query[models.Paper]().First(c.Context())
	tests.Must(t, err)

	c.ActingAs(tests.Member(t, c, "Hank", false)).Delete("/settings/house").AssertForbidden()
	c.ActingAs(owner).Delete("/settings/house")

	if exists, err := model.Query[models.House]().Exists(c.Context()); err != nil || exists {
		t.Errorf("the house still exists: %v", err)
	}
	c.Disk(models.PapersDisk).AssertMissing(paper.Path)
}

func unzip(t *testing.T, data string) map[string]string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader([]byte(data)), int64(len(data)))
	tests.Must(t, err)
	files := map[string]string{}
	for _, file := range archive.File {
		reader, err := file.Open()
		tests.Must(t, err)
		contents, err := io.ReadAll(reader)
		tests.Must(t, err)
		files[file.Name] = string(contents)
	}

	return files
}
