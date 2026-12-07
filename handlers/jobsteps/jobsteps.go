package jobsteps

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name string `json:"name"`
	Done bool   `json:"done"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(200)))
}

func Store(r *web.Request) *web.Response {
	job, err := models.Mine[models.Job](r).FromRoute(r, "job")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &models.JobStep{JobID: job.ID, Name: form.Name, Done: form.Done}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	step, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	step.Name, step.Done = form.Name, form.Done
	if err := model.Save(r, &step); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	step, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &step); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func find(r *web.Request) (models.JobStep, error) {
	job, err := models.Mine[models.Job](r).FromRoute(r, "job")
	if err != nil {
		return models.JobStep{}, err
	}

	return model.Related[models.JobStep](&job, "steps").FromRoute(r, "step")
}
