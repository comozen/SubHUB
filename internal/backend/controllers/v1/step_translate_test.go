package v1

import (
	"testing"

	"github.com/comozen/SubHUB/pkg/ffmpeg_helper"
)

func TestIsChineseSubFileName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"Movie.chs.srt", true},
		{"Movie.zh.ass", true},
		{"Movie[chs].ass", true},
		{"Movie.zh-CN.srt", true},
		{"Movie.简.srt", true},
		{"Movie.繁体.srt", true},
		{"Movie.en.srt", false},
		{"Movie.srt", false},
		{"Zhu.Movie.srt", false},
	}

	for _, one := range cases {
		if got := isChineseSubFileName(one.name); got != one.want {
			t.Fatalf("isChineseSubFileName(%q) = %v, want %v", one.name, got, one.want)
		}
	}
}

func TestIsChineseLanguage(t *testing.T) {
	cases := []struct {
		iso  string
		want bool
	}{
		{"zh", true},
		{"chi", true},
		{"zho", true},
		{"cmn", true},
		{"yue", true},
		{"ZH", true},
		{"zh-hans", true},
		{"cn", true},
		{"tw", true},
		{"chs", true},
		{"cht", true},
		{"zhs", true},
		{"zht", true},
		{"en", false},
		{"eng", false},
		{"jpn", false},
		{"", false},
	}

	for _, one := range cases {
		if got := isChineseLanguage(one.iso); got != one.want {
			t.Fatalf("isChineseLanguage(%q) = %v, want %v", one.iso, got, one.want)
		}
	}
}

func TestPickSourceStream(t *testing.T) {
	// 英文优先于默认轨
	subs := []ffmpeg_helper.EmbeddedSubInfo{
		{Index: 1, Language: "chi"},
		{Index: 2, Language: "eng"},
		{Index: 3, Language: "jpn", IsDefault: true},
	}
	if got := pickSourceStream(subs); got != 2 {
		t.Fatalf("english track should win, got %d", got)
	}

	// 没有英文时取默认轨
	subs = []ffmpeg_helper.EmbeddedSubInfo{
		{Index: 1, Language: "chi"},
		{Index: 3, Language: "jpn", IsDefault: true},
		{Index: 4, Language: "kor"},
	}
	if got := pickSourceStream(subs); got != 3 {
		t.Fatalf("default track should win, got %d", got)
	}

	// 只有中文字幕时不可翻译
	subs = []ffmpeg_helper.EmbeddedSubInfo{
		{Index: 1, Language: "chi"},
		{Index: 2, Title: "简体中文"},
	}
	if got := pickSourceStream(subs); got != -1 {
		t.Fatalf("expected no translatable track, got %d", got)
	}

	if got := pickSourceStream(nil); got != -1 {
		t.Fatalf("expected -1 for empty subs, got %d", got)
	}
}

func TestIsChineseSubTrackInfo(t *testing.T) {
	cases := []struct {
		iso   string
		title string
		want  bool
	}{
		{"chi", "", true},
		{"eng", "", false},
		{"", "简体中字", true},
		{"", "Chinese", true},
		{"", "Mandarin", true},
		{"", "English (SDH)", false},
		{"", "Modern Greek (1453-)", false},
		{"", "CHS", true},
		{"", "Traditional", true},
		{"eng", "chs", true},
	}
	for _, one := range cases {
		if got := isChineseSubTrackInfo(one.iso, one.title); got != one.want {
			t.Fatalf("isChineseSubTrackInfo(%q, %q) = %v, want %v", one.iso, one.title, got, one.want)
		}
	}
}
