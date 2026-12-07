package commands

import (
	"context"

	"go.laravel.com/schedule"

	"honeydew/notify"
)

func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Call("remind", notify.Remind).EveryFifteenMinutes()
}
