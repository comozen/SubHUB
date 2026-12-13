package automation

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

type fakeStep struct {
	kind    string
	enabled bool
	run     bool
	reason  string
	panics  bool
	ran     int32
}

func (s *fakeStep) Kind() string                      { return s.kind }
func (s *fakeStep) Enabled() bool                     { return s.enabled }
func (s *fakeStep) ShouldRun(ev Event) (bool, string) { return s.run, s.reason }

func (s *fakeStep) Run(ctx context.Context, ev Event) error {
	atomic.AddInt32(&s.ran, 1)
	if s.panics {
		panic("step boom")
	}
	return nil
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func TestPipelineMergesEventsIntoOneIndex(t *testing.T) {
	var indexCalls, indexedEvents int32
	step := &fakeStep{kind: "translate", enabled: true, run: true}

	p := NewPipeline(logrus.New(), 20*time.Millisecond, func(ctx context.Context, events []Event) error {
		atomic.AddInt32(&indexCalls, 1)
		atomic.StoreInt32(&indexedEvents, int32(len(events)))
		return nil
	}, step)

	p.Publish(Event{EventID: "1", VideoFPath: "/media/a.mkv"})
	p.Publish(Event{EventID: "2", VideoFPath: "/media/b.mkv"})

	waitFor(t, func() bool { return atomic.LoadInt32(&indexCalls) == 1 })
	if got := atomic.LoadInt32(&indexedEvents); got != 2 {
		t.Fatalf("expected 2 merged events in one index, got %d", got)
	}
	waitFor(t, func() bool { return atomic.LoadInt32(&step.ran) == 2 })
}

func TestPipelineSkipsDownstreamWhenIndexFails(t *testing.T) {
	step := &fakeStep{kind: "translate", enabled: true, run: true}

	p := NewPipeline(logrus.New(), 20*time.Millisecond, func(ctx context.Context, events []Event) error {
		return errors.New("index failed")
	}, step)

	p.Publish(Event{EventID: "1", VideoFPath: "/media/a.mkv"})

	time.Sleep(200 * time.Millisecond)
	if got := atomic.LoadInt32(&step.ran); got != 0 {
		t.Fatalf("downstream step should not run when index fails, ran %d times", got)
	}
}

func TestPipelineSkipsDisabledAndDeclinedSteps(t *testing.T) {
	disabled := &fakeStep{kind: "disabled", enabled: false, run: true}
	declined := &fakeStep{kind: "declined", enabled: true, run: false, reason: "已有中文字幕"}

	p := NewPipeline(logrus.New(), 20*time.Millisecond, func(ctx context.Context, events []Event) error {
		return nil
	}, disabled, declined)

	p.Publish(Event{EventID: "1", VideoFPath: "/media/a.mkv"})

	time.Sleep(200 * time.Millisecond)
	if atomic.LoadInt32(&disabled.ran) != 0 || atomic.LoadInt32(&declined.ran) != 0 {
		t.Fatal("disabled or declined steps should not run")
	}
}

func TestPipelineStepPanicDoesNotBreakOthers(t *testing.T) {
	panicking := &fakeStep{kind: "panicking", enabled: true, run: true, panics: true}
	healthy := &fakeStep{kind: "healthy", enabled: true, run: true}

	p := NewPipeline(logrus.New(), 20*time.Millisecond, func(ctx context.Context, events []Event) error {
		return nil
	}, panicking, healthy)

	p.Publish(Event{EventID: "1", VideoFPath: "/media/a.mkv"})

	waitFor(t, func() bool { return atomic.LoadInt32(&healthy.ran) == 1 })
}
