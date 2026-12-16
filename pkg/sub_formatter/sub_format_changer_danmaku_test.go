package sub_formatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/comozen/SubHUB/pkg/log_helper"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_formatter/common"
)

// 视频名自带语言段时，normal formatter 会把 .zh.chs[<ProviderId>_danmu].ass 整段当成扩展名，
// 改名后前缀不再等于视频名，弹幕会从字幕列表里消失。弹幕命名固定，不参与命名格式转换。
func TestAutoDetectThenChangeToSkipsDanmaku(t *testing.T) {
	// 系列扫描会读视频扩展名设置，需要先初始化配置根目录
	settings.SetConfigRootPath(t.TempDir())

	root := t.TempDir()
	seriesDir := filepath.Join(root, "Show")
	if err := os.MkdirAll(seriesDir, 0o755); err != nil {
		t.Fatalf("MkdirAll error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(seriesDir, "tvshow.nfo"), []byte(""), 0o644); err != nil {
		t.Fatalf("WriteFile tvshow.nfo error = %v", err)
	}

	// SkipFileInfo 会跳过小于 1000 字节的非软链文件
	assContent := strings.Repeat("; padding\n", 200)
	danmakuName := "Show.S01E01.zh.chs[TencentID_danmu].ass"
	normalSubName := "Show.S01E01.zh.ass"
	for _, name := range []string{danmakuName, normalSubName} {
		if err := os.WriteFile(filepath.Join(seriesDir, name), []byte(assContent), 0o644); err != nil {
			t.Fatalf("WriteFile(%s) error = %v", name, err)
		}
	}

	s := NewSubFormatChanger(log_helper.GetLogger4Tester(), nil, []string{root})
	if _, err := s.AutoDetectThenChangeTo(common.Emby); err != nil {
		t.Fatalf("AutoDetectThenChangeTo() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(seriesDir, danmakuName)); err != nil {
		t.Fatalf("danmaku file should keep its name, stat error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(seriesDir, normalSubName)); err == nil {
		t.Fatal("normal sub should be renamed to emby format")
	}
}
