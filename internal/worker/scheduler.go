package worker

import (
	"context"
	"log/slog"

	"github.com/robfig/cron/v3"
)

// Scheduler wraps robfig/cron and provides a clean start/stop lifecycle.
type Scheduler struct {
	c *cron.Cron
}

// NewScheduler creates a new Scheduler.
func NewScheduler() *Scheduler {
	return &Scheduler{
		c: cron.New(),
	}
}

// AddJob registers a named cron job. spec is a standard cron expression (5 fields).
func (s *Scheduler) AddJob(spec, name string, fn func(ctx context.Context)) error {
	_, err := s.c.AddFunc(spec, func() {
		slog.Info("worker: running", "job", name)
		fn(context.Background())
		slog.Info("worker: done", "job", name)
	})
	if err != nil {
		return err
	}
	slog.Info("worker: registered", "job", name, "spec", spec)
	return nil
}

// Start begins processing cron jobs in the background.
func (s *Scheduler) Start() {
	s.c.Start()
}

// Stop gracefully waits for any running jobs to finish then shuts down.
func (s *Scheduler) Stop() {
	ctx := s.c.Stop()
	<-ctx.Done()
}
