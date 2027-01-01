package maintenance

import (
	"context"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"
)

// Task defines a single periodic background maintenance job.
type Task struct {
	Name     string
	Interval time.Duration
	Run      func(ctx context.Context, now time.Time) error
}

// Worker runs registered periodic maintenance tasks inside a single managed lifecycle.
type Worker struct {
	tasks []Task
}

// NewWorker constructs a generic maintenance Worker for one or more periodic tasks.
func NewWorker(tasks ...Task) *Worker {
	return &Worker{tasks: tasks}
}

// Run executes each task immediately on startup and then on its configured interval
// until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	if len(w.tasks) == 0 {
		slog.Info("maintenance worker has no tasks configured; exiting")
		return nil
	}

	eg, gCtx := errgroup.WithContext(ctx)
	for _, task := range w.tasks {
		t := task
		if t.Interval <= 0 {
			t.Interval = 15 * time.Minute
		}
		eg.Go(func() error {
			slog.Info("maintenance task started", "task", t.Name, "interval", t.Interval.String())
			w.runSafe(gCtx, t, time.Now().UTC())

			ticker := time.NewTicker(t.Interval)
			defer ticker.Stop()

			for {
				select {
				case <-gCtx.Done():
					slog.Info("maintenance task stopping", "task", t.Name)
					return nil
				case now := <-ticker.C:
					w.runSafe(gCtx, t, now.UTC())
				}
			}
		})
	}
	return eg.Wait()
}

func (w *Worker) runSafe(ctx context.Context, t Task, now time.Time) {
	if t.Run == nil {
		return
	}
	if err := t.Run(ctx, now); err != nil {
		slog.Error("maintenance task failed", "task", t.Name, "error", err)
	}
}
