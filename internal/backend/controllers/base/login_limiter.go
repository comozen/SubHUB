package base

import (
	"sync"
	"time"
)

const (
	// 同一来源连续失败 5 次，锁定 5 分钟；10 分钟内没再失败则重新计数
	loginMaxFailures       = 5
	loginFailureWindow     = 10 * time.Minute
	loginLockDuration      = 5 * time.Minute
	loginLimiterMaxEntries = 1024
)

type loginFailureEntry struct {
	count        int
	firstFailure time.Time
	lockedUntil  time.Time
}

type loginLimiterStore struct {
	mu      sync.Mutex
	entries map[string]*loginFailureEntry
}

var loginLimiter = &loginLimiterStore{entries: make(map[string]*loginFailureEntry)}

// allow 是否允许这次登录尝试；不允许时返回剩余锁定时间
func (l *loginLimiterStore) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, found := l.entries[key]
	if found == false {
		return true, 0
	}
	if entry.lockedUntil.After(now) {
		return false, entry.lockedUntil.Sub(now)
	}
	// 锁定已过期，或失败计数已超出统计窗口，重新开始计数
	if entry.lockedUntil.IsZero() == false || now.Sub(entry.firstFailure) > loginFailureWindow {
		delete(l.entries, key)
	}
	return true, 0
}

// fail 记录一次失败；达到阈值后锁定一段时间
func (l *loginLimiterStore) fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.entries) >= loginLimiterMaxEntries {
		l.sweepLocked(now)
	}

	entry, found := l.entries[key]
	if found == false || now.Sub(entry.firstFailure) > loginFailureWindow {
		l.entries[key] = &loginFailureEntry{count: 1, firstFailure: now}
		return
	}
	entry.count++
	if entry.count >= loginMaxFailures {
		entry.lockedUntil = now.Add(loginLockDuration)
	}
}

// reset 登录成功后清除该来源的失败记录
func (l *loginLimiterStore) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// sweepLocked 清理已过期条目，防止被大量不同来源的请求撑大内存
func (l *loginLimiterStore) sweepLocked(now time.Time) {
	for key, entry := range l.entries {
		lockExpired := entry.lockedUntil.IsZero() || now.After(entry.lockedUntil)
		if lockExpired && now.Sub(entry.firstFailure) > loginFailureWindow {
			delete(l.entries, key)
		}
	}
}
