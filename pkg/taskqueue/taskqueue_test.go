package taskqueue

import (
	"sync"
	"testing"
	"time"
)

func TestSerialQueueSameKeyRunsSerially(t *testing.T) {
	q := NewKeyed()

	var mu sync.Mutex
	running := 0
	maxRunning := 0
	done := make(chan struct{}, 3)

	for i := 0; i < 3; i++ {
		q.Submit("same", func() {
			mu.Lock()
			running++
			if running > maxRunning {
				maxRunning = running
			}
			mu.Unlock()

			time.Sleep(10 * time.Millisecond)

			mu.Lock()
			running--
			mu.Unlock()
			done <- struct{}{}
		})
	}
	for i := 0; i < 3; i++ {
		<-done
	}

	if maxRunning != 1 {
		t.Fatalf("same key should run serially, max concurrent = %d", maxRunning)
	}
}

func TestSerialQueueDifferentKeysRunInParallel(t *testing.T) {
	q := NewKeyed()

	started := make(chan string, 2)
	release := make(chan struct{})
	for _, key := range []string{"a", "b"} {
		oneKey := key
		q.Submit(oneKey, func() {
			started <- oneKey
			<-release
		})
	}

	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("different keys should not block each other")
		}
	}
	close(release)
}

func TestSerialQueueSurvivesPanic(t *testing.T) {
	q := NewGlobalSerial()

	done := make(chan struct{})
	q.Submit("", func() { panic("boom") })
	q.Submit("", func() { close(done) })

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("queue should keep running after a job panic")
	}
}
