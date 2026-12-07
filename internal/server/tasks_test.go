package server

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// TestRunOnSchedule checks that runOnSchedule calls the job at each time of the schedule and not before, and returns
// nil when the context ends.
func TestRunOnSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// In the bubble of synctest, the clock starts at 2000-01-01 00:00:00 UTC.
		ctx, cancel := context.WithCancel(t.Context())
		runs := make(chan time.Time, 3)
		done := make(chan error)
		go func() {
			done <- runOnSchedule(ctx, "0 4 * * *", func() time.Time { return time.Now().UTC() }, func(context.Context) {
				runs <- time.Now().UTC()
			})
		}()

		steps := []struct {
			after    time.Duration // the total time since the start
			wantRuns int
			wantLast time.Time
		}{
			{3*time.Hour + 59*time.Minute, 0, time.Time{}},
			{4 * time.Hour, 1, time.Date(2000, 1, 1, 4, 0, 0, 0, time.UTC)},
			{4*time.Hour + time.Minute, 1, time.Date(2000, 1, 1, 4, 0, 0, 0, time.UTC)},
			{28 * time.Hour, 2, time.Date(2000, 1, 2, 4, 0, 0, 0, time.UTC)},
		}
		start := time.Now()
		var got []time.Time
		for _, step := range steps {
			time.Sleep(step.after - time.Since(start))
			synctest.Wait()
		receive:
			for {
				select {
				case run := <-runs:
					got = append(got, run)
				default:
					break receive
				}
			}

			if len(got) != step.wantRuns {
				t.Fatalf("after %v: runOnSchedule() runs = %v, want %d", step.after, got, step.wantRuns)
			}
			if step.wantRuns > 0 && !got[len(got)-1].Equal(step.wantLast) {
				t.Errorf("after %v: runOnSchedule() last run = %v, want %v", step.after, got[len(got)-1], step.wantLast)
			}
		}

		cancel()
		if err := <-done; err != nil {
			t.Errorf("runOnSchedule() = %v, want nil", err)
		}
	})
}

// TestRunOnScheduleInvalid checks that runOnSchedule returns an error for a schedule that gronx rejects, and never
// calls the job.
func TestRunOnScheduleInvalid(t *testing.T) {
	var runs int
	err := runOnSchedule(t.Context(), "61 4 * * *", time.Now, func(context.Context) { runs++ })
	if err == nil {
		t.Error("runOnSchedule() error = nil, want an error")
	}
	if runs != 0 {
		t.Errorf("runOnSchedule() runs = %d, want 0", runs)
	}
}
