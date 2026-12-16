package mediaurl

import (
	"testing"
	"time"
)

func TestVerifyWith(t *testing.T) {
	key := []byte("test-key")
	sharePath := "/movie_dir_0/电影 A 测试/x.mkv"
	exp := int64(1_000_000)
	sig := sign(key, sharePath, exp)

	tests := []struct {
		name     string
		path     string
		expStr   string
		sigStr   string
		now      time.Time
		wantPass bool
	}{
		{name: "valid", path: sharePath, expStr: "1000000", sigStr: sig,
			now: time.Unix(999_999, 0), wantPass: true},
		{name: "valid at exp", path: sharePath, expStr: "1000000", sigStr: sig,
			now: time.Unix(1_000_000, 0), wantPass: true},
		{name: "expired", path: sharePath, expStr: "1000000", sigStr: sig,
			now: time.Unix(1_000_001, 0), wantPass: false},
		{name: "tampered path", path: "/movie_dir_0/电影 A 测试/y.mkv", expStr: "1000000", sigStr: sig,
			now: time.Unix(999_999, 0), wantPass: false},
		{name: "tampered sig", path: sharePath, expStr: "1000000", sigStr: sig[:len(sig)-1] + "0",
			now: time.Unix(999_999, 0), wantPass: false},
		{name: "bad exp", path: sharePath, expStr: "abc", sigStr: sig,
			now: time.Unix(999_999, 0), wantPass: false},
		{name: "windows backslash same url", path: `\movie_dir_0\电影 A 测试\x.mkv`, expStr: "1000000", sigStr: sig,
			now: time.Unix(999_999, 0), wantPass: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := verifyWith(key, tt.path, tt.expStr, tt.sigStr, tt.now); got != tt.wantPass {
				t.Errorf("verifyWith() = %v, want %v", got, tt.wantPass)
			}
		})
	}
}

func TestSignedURLContainsParams(t *testing.T) {
	secretOnce.Do(func() {
		secretKey = []byte("test-secret")
	})

	signed := SignedURL("/series_dir_0/剧集/abc.ass")
	if signed == "/series_dir_0/剧集/abc.ass" {
		t.Fatalf("SignedURL() did not append params: %s", signed)
	}
}

func TestSignedURLStableWithinHour(t *testing.T) {
	secretOnce.Do(func() {
		secretKey = []byte("test-secret")
	})

	sharePath := "/movie_dir_0/电影 A 测试/海报.jpg"
	now := time.Date(2026, 12, 16, 10, 5, 0, 0, time.UTC)

	first := signedURLAt(sharePath, now)
	sameHour := signedURLAt(sharePath, now.Add(40*time.Minute))
	if first != sameHour {
		t.Fatalf("URL should stay stable within one hour:\n%s\n%s", first, sameHour)
	}

	nextHour := signedURLAt(sharePath, now.Add(2*time.Hour))
	if nextHour == first {
		t.Fatal("URL should change once the hour bucket moves")
	}
}
