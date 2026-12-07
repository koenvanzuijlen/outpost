package server

import (
	"context"
	"fmt"
	"time"

	"github.com/adhocore/gronx"
)

// runOnSchedule calls job at each time of the cron expression schedule, until ctx ends. It computes the next time from
// now, in the location of the time that now returns, and starts the wait again after job returns, so two calls never
// overlap. Returns nil when ctx ends, or an error if gronx can't compute the next time.
func runOnSchedule(ctx context.Context, schedule string, now func() time.Time, job func(context.Context)) error {
	for {
		next, err := gronx.NextTickAfter(schedule, now(), false)
		if err != nil {
			return fmt.Errorf("next time of %q: %w", schedule, err)
		}
		timer := time.NewTimer(next.Sub(now()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
			job(ctx)
		}
	}
}
