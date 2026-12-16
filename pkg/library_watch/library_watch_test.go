package library_watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	log_helper "github.com/comozen/SubHUB/pkg/log_helper"
)

func TestWatcherFiresOnMediaChange(t *testing.T) {

	oldDebounce := changeDebounce
	changeDebounce = 50 * time.Millisecond
	defer func() {
		changeDebounce = oldDebounce
	}()

	root := t.TempDir()
	fired := make(chan struct{}, 8)
	w := Start(log_helper.GetLogger4Tester(), []string{root}, nil, func() {
		select {
		case fired <- struct{}{}:
		default:
		}
	})
	if w == nil {
		t.Skip("watcher 未启动（路径被判定为网络挂载）")
	}
	defer w.Close()

	// 新剧集根目录出现
	if err := os.Mkdir(filepath.Join(root, "new-series"), 0o755); err != nil {
		t.Fatal(err)
	}
	waitFired(t, fired)

	// 等上一轮 debounce 结束，避免和新事件合并
	time.Sleep(200 * time.Millisecond)

	// 已有剧集目录里新增一季和一集文件
	seasonDir := filepath.Join(root, "new-series", "Season 1")
	if err := os.MkdirAll(seasonDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seasonDir, "E01.mkv"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFired(t, fired)
}

func waitFired(t *testing.T, fired chan struct{}) {

	t.Helper()
	select {
	case <-fired:
	case <-time.After(3 * time.Second):
		t.Fatal("媒体目录变化后监控没有触发")
	}
}
