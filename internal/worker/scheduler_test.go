package worker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/warenikov/chat_bot/internal/worker"
)

func TestScheduler_RunsJob(t *testing.T) {
	s := worker.NewScheduler()

	var called atomic.Int32

	// @every 1s — robfig/cron supports this shorthand.
	if err := s.AddJob("@every 1s", "test-job", func(_ context.Context) {
		called.Add(1)
	}); err != nil {
		t.Fatalf("add job: %v", err)
	}

	s.Start()
	time.Sleep(2500 * time.Millisecond)
	s.Stop()

	if called.Load() == 0 {
		t.Error("expected job to have run at least once")
	}
}

func TestScheduler_InvalidSpec(t *testing.T) {
	s := worker.NewScheduler()
	err := s.AddJob("not-a-cron-spec", "bad-job", func(_ context.Context) {})
	if err == nil {
		t.Error("expected error for invalid cron spec")
	}
}
