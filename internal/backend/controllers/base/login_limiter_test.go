package base

import (
	"testing"
	"time"
)

func newTestLimiter() *loginLimiterStore {
	return &loginLimiterStore{entries: make(map[string]*loginFailureEntry)}
}

func TestLoginLimiterLockAndUnlock(t *testing.T) {
	l := newTestLimiter()
	key := "10.0.0.8"
	now := time.Unix(1_000, 0)

	if allowed, _ := l.allow(key, now); allowed == false {
		t.Fatal("first attempt should be allowed")
	}
	for i := 0; i < loginMaxFailures; i++ {
		l.fail(key, now)
	}

	if allowed, wait := l.allow(key, now.Add(time.Minute)); allowed || wait <= 0 {
		t.Fatalf("should be locked, allowed=%v wait=%v", allowed, wait)
	}
	if allowed, _ := l.allow(key, now.Add(loginLockDuration+time.Second)); allowed == false {
		t.Fatal("should unlock after lock duration")
	}
}

func TestLoginLimiterWindowReset(t *testing.T) {
	l := newTestLimiter()
	key := "10.0.0.9"
	now := time.Unix(2_000, 0)

	for i := 0; i < loginMaxFailures-1; i++ {
		l.fail(key, now)
	}
	// 超出统计窗口后失败计数重新开始，不应直接锁定
	later := now.Add(loginFailureWindow + time.Second)
	if allowed, _ := l.allow(key, later); allowed == false {
		t.Fatal("should be allowed after failure window expires")
	}
	l.fail(key, later)
	if entry := l.entries[key]; entry == nil || entry.count != 1 {
		t.Fatalf("failure count should restart, got %+v", entry)
	}
}

func TestLoginLimiterResetOnSuccess(t *testing.T) {
	l := newTestLimiter()
	key := "10.0.0.10"
	now := time.Unix(3_000, 0)

	for i := 0; i < loginMaxFailures-1; i++ {
		l.fail(key, now)
	}
	l.reset(key)

	for i := 0; i < loginMaxFailures-1; i++ {
		l.fail(key, now)
	}
	if allowed, _ := l.allow(key, now); allowed == false {
		t.Fatal("reset should clear failure history")
	}
}
