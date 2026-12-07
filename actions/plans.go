package actions

import (
	"context"

	"go.laravel.com/db"

	"honeydew/models"
)

// SavePlan saves a drawing made from a version of the plan. It returns what's wrong, or "". A plan
// someone else has saved since is left alone.
func SavePlan(ctx context.Context, plan *models.Plan, from int64) (string, error) {
	if plan.Items.V == nil {
		plan.Items.V = []models.PlanItem{}
	}
	if problem := models.ProblemWith(plan.Items.V); problem != "" {
		return problem, nil
	}

	saved, err := models.Mine[models.Plan](ctx).WhereEq("id", plan.ID).WhereEq("version", from).Update(ctx, db.Values{
		"name": plan.Name, "place_id": plan.PlaceID, "job_id": plan.JobID, "items": plan.Items,
		"backdrop_id": plan.BackdropID, "backdrop_width": plan.BackdropWidth, "version": from + 1,
	})
	if err != nil {
		return "", err
	}
	if saved == 0 {
		return "This plan was changed somewhere else. Reload it to carry on.", nil
	}
	plan.Version = from + 1

	return "", nil
}
