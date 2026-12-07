// Package calendar publishes a house's upkeep and dated jobs as a calendar feed, so reminders come
// from the calendar app everyone already checks. The address holds a secret in place of a login.
package calendar

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"honeydew/models"
)

func Show(r *web.Request) *web.Response {
	house, err := model.Query[models.House]().WhereEq("calendar_token", r.PathValue("token")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	ctx := models.WithHouse(r.Context(), &house)

	upkeep, err := models.Mine[models.Upkeep](ctx).OrderBy("due_on").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := models.Mine[models.Job](ctx).WhereNe("stage", models.StageDone).WhereNotNull("due_on").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	feed := &feed{today: house.Today(r), stamp: date.Now(r).UTC().Format("20060102T150405Z"), link: urls.To(r, "/todo")}
	feed.line("BEGIN:VCALENDAR")
	feed.line("VERSION:2.0")
	feed.line("PRODID:-//Honeydew//House//EN")
	feed.line("X-WR-CALNAME:" + escape(house.Name))
	feed.line("REFRESH-INTERVAL;VALUE=DURATION:PT6H")
	for _, item := range upkeep {
		feed.event(fmt.Sprintf("upkeep-%d", item.ID), item.Name, item.How, item.DueOn)
	}
	for _, job := range jobs {
		feed.event(fmt.Sprintf("job-%d", job.ID), job.Name, job.Notes, *job.DueOn)
	}
	feed.line("END:VCALENDAR")

	return web.Text(feed.String()).WithHeader("Content-Type", "text/calendar; charset=utf-8")
}

// Update gives the feed a new address, which cuts off everyone who had the old one.
func Update(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentHouse(r), db.Values{"calendar_token": str.Random(40)}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type feed struct {
	strings.Builder
	today date.Date
	stamp string
	link  string
}

// event adds an all-day event. Something overdue shows up today rather than in the past, where
// nobody would look.
func (f *feed) event(id, name string, details *string, on date.Date) {
	if on.Before(f.today) {
		on = f.today
	}

	f.line("BEGIN:VEVENT")
	f.line("UID:" + id + "@honeydew")
	f.line("DTSTAMP:" + f.stamp)
	f.line("DTSTART;VALUE=DATE:" + on.Format("20060102"))
	f.line("DTEND;VALUE=DATE:" + on.AddDays(1).Format("20060102"))
	f.line("SUMMARY:" + escape(name))
	if details != nil && *details != "" {
		f.line("DESCRIPTION:" + escape(*details))
	}
	f.line("URL:" + f.link)
	f.line("TRANSP:TRANSPARENT")
	f.line("BEGIN:VALARM")
	f.line("ACTION:DISPLAY")
	f.line("DESCRIPTION:" + escape(name))
	f.line("TRIGGER:PT9H")
	f.line("END:VALARM")
	f.line("END:VEVENT")
}

// line writes one line, folded at 75 bytes without splitting a character, as RFC 5545 asks.
func (f *feed) line(text string) {
	width := 0
	for _, char := range text {
		size := utf8.RuneLen(char)
		if width+size > 75 {
			f.WriteString("\r\n ")
			width = 1
		}
		f.WriteRune(char)
		width += size
	}
	f.WriteString("\r\n")
}

func escape(text string) string {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`).Replace(text)
}
