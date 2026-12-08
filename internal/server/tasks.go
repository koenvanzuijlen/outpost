package server

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/adhocore/gronx"
	"github.com/koenvanzuijlen/outpost/internal/database"
)

// The names of the tasks. A name is the stable ID of a task in URLs and in the database.
const (
	// taskRefreshGameData is the name of the task that refreshes the game data from IGDB.
	taskRefreshGameData = "refresh-game-data"
	// taskRefreshCatalogItems is the name of the task that refreshes the genres, themes, game modes and platforms from
	// IGDB.
	taskRefreshCatalogItems = "refresh-catalog-items"
)

// task is a job that Outpost runs in the background, on its schedule or on request. Name is the stable ID in URLs
// and in the database. Label and Description are the text of the tasks page. Schedule is a cron expression; an empty
// Schedule means that the task runs only on request. RunAtStart runs the task once when RunTasks starts, before the
// first wait for the schedule. runNow receives the requests to run the task now.
type task struct {
	Name        string
	Label       string
	Description string
	Schedule    string
	RunAtStart  bool
	Run         func(ctx context.Context) error
	runNow      chan struct{}
}

// taskByName returns the task in tasks with the given name, or nil if there is none.
func taskByName(tasks []*task, name string) *task {
	i := slices.IndexFunc(tasks, func(t *task) bool { return t.Name == name })
	if i == -1 {
		return nil
	}
	return tasks[i]
}

// runOnSchedule calls job at each time of the cron expression schedule, and each time runNow receives a value, until
// ctx ends. An empty schedule has no times, so job runs only on request. It computes the next time from now, in the
// location of the time that now returns, and waits again after job returns, so two calls never overlap. Returns nil
// when ctx ends, or an error if gronx can't compute the next time.
func runOnSchedule(ctx context.Context, schedule string, now func() time.Time, runNow <-chan struct{}, job func(context.Context)) error {
	for {
		var timer *time.Timer
		var timerC <-chan time.Time
		if schedule != "" {
			next, err := gronx.NextTickAfter(schedule, now(), false)
			if err != nil {
				return fmt.Errorf("next time of %q: %w", schedule, err)
			}
			timer = time.NewTimer(next.Sub(now()))
			timerC = timer.C
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return nil
		case <-timerC:
		case <-runNow:
		}

		if timer != nil {
			timer.Stop()
		}
		job(ctx)
	}
}

// RunTasks runs every task on its schedule and on request (startTask), until ctx ends. It first marks the runs that
// were still running when Outpost stopped as interrupted. Then it runs each task with RunAtStart once. It returns
// when every task has stopped.
func (server *Server) RunTasks(ctx context.Context) {
	err := server.store.InterruptTaskRuns(ctx)
	if err != nil {
		server.logger.Error("failed to mark interrupted task runs", "error", err)
	}
	var wg sync.WaitGroup
	for _, t := range server.tasks {
		wg.Go(func() { server.runTaskLoop(ctx, t) })
	}
	wg.Wait()
}

// runTaskLoop runs t once when t.RunAtStart is true, then on its schedule and on request until ctx ends. It logs when
// the loop stops with an error.
func (server *Server) runTaskLoop(ctx context.Context, t *task) {
	if t.Schedule != "" {
		server.logger.Info("Scheduled task", "task", t.Name, "schedule", t.Schedule)
	} else {
		server.logger.Info("Task runs on request only", "task", t.Name)
	}
	if t.RunAtStart {
		server.runTask(ctx, t)
	}
	err := runOnSchedule(ctx, t.Schedule, server.now, t.runNow, func(ctx context.Context) {
		server.runTask(ctx, t)
	})
	if err != nil {
		server.logger.Error("stopped task", "task", t.Name, "error", err)
	}
}

// runTask runs t once and stores the run: running at the start, then succeeded or failed at the end. It logs a failed
// run. A run that stops because ctx ended stays running in the database, and RunTasks marks it as interrupted at the
// next start.
func (server *Server) runTask(ctx context.Context, t *task) {
	err := server.store.StartTaskRun(ctx, t.Name, server.now().UTC())
	if err != nil {
		server.logger.Error("failed to store task start", "task", t.Name, "error", err)
	}

	err = t.Run(ctx)
	if ctx.Err() != nil {
		return
	}
	status := database.TaskRunStatusSucceeded
	if err != nil {
		status = database.TaskRunStatusFailed
		server.logger.Error("task failed", "task", t.Name, "error", err)
	}

	err = server.store.FinishTaskRun(ctx, t.Name, status, server.now().UTC())
	if err != nil {
		server.logger.Error("failed to store task end", "task", t.Name, "error", err)
	}
	server.logger.Info("Task finished", "task", t.Name, "status", status)
}

// startTask asks the task with the given name to run now, without waiting for the run. It reports found false if no
// task has that name, and started false if the task is running already or RunTasks doesn't run.
func (server *Server) startTask(name string) (found, started bool) {
	t := taskByName(server.tasks, name)
	if t == nil {
		return false, false
	}
	select {
	case t.runNow <- struct{}{}:
		return true, true
	default:
		return true, false
	}
}
