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
	fired := make(chan []string, 8)
	w := Start(log_helper.GetLogger4Tester(), []string{root}, nil, func(changedPaths []string) {
		select {
		case fired <- changedPaths:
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

	// 已有剧集目录里新增一季
	seasonDir := filepath.Join(root, "new-series", "Season 1")
	if err := os.MkdirAll(seasonDir, 0o755); err != nil {
		t.Fatal(err)
	}
	waitFired(t, fired)

	// 等新季目录纳入监听后再落分集文件，否则分集的创建事件收不到
	time.Sleep(200 * time.Millisecond)

	if err := os.WriteFile(filepath.Join(seasonDir, "E01.mkv"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed := waitFired(t, fired)

	// 调用方靠这些路径定向失效剧集明细缓存，缺了就退化成整库重扫
	foundEpisode := false
	for _, one := range changed {
		if filepath.Base(one) == "E01.mkv" {
			foundEpisode = true
			break
		}
	}
	if foundEpisode == false {
		t.Fatalf("变化的路径里没有新分集: %+v", changed)
	}
}

func waitFired(t *testing.T, fired chan []string) []string {

	t.Helper()
	select {
	case changed := <-fired:
		return changed
	case <-time.After(3 * time.Second):
		t.Fatal("媒体目录变化后监控没有触发")
		return nil
	}
}
