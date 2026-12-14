package danmaku

import (
	"testing"
)

func TestSimilarity(t *testing.T) {
	tests := []struct {
		a, b string
		want float64
	}{
		{"", "", 1.0},
		{"abc", "abc", 1.0},
		{"abc", "", 0.0},
		{"斗罗大陆", "斗罗大陆", 1.0},
		{"凡人修仙传", "凡人修仙传", 1.0},
	}
	for _, tt := range tests {
		got := similarity(tt.a, tt.b)
		if got < tt.want-0.01 || got > tt.want+0.01 {
			t.Errorf("similarity(%q, %q) = %f, want %f", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestScoreSeason(t *testing.T) {
	c := SearchCandidate{ID: "1", Title: "斗罗大陆", Year: 2018, ProviderID: "TencentID"}
	score := ScoreSeason("斗罗大陆", "第一季", 2018, c)
	if score < 0.70 {
		t.Errorf("ScoreSeason = %f, want >= 0.70", score)
	}
}

func TestScoreMovie(t *testing.T) {
	c := SearchCandidate{ID: "1", Title: "让子弹飞", Year: 2010, ProviderID: "TencentID"}
	score := ScoreMovie("让子弹飞", 2010, c)
	if score < 0.90 {
		t.Errorf("ScoreMovie = %f, want >= 0.90", score)
	}
}

func TestNormalize(t *testing.T) {
	got := normalize("斗罗大陆 第一季")
	want := "斗罗大陆第一季"
	if got != want {
		t.Errorf("normalize = %q, want %q", got, want)
	}
}

// 模拟搜索返回的混杂候选：只有标题匹配的应过资格线并排第一
func TestScoreFiltersUnrelated(t *testing.T) {
	cands := []SearchCandidate{
		{ID: "a", Title: "此刻的生活", Year: 2026},
		{ID: "b", Title: "四喜", Year: 2025},
		{ID: "c", Title: "欢乐颂5", Year: 2024},
		{ID: "d", Title: "美人余", Year: 2026},
		{ID: "e", Title: "归还世界给你", Year: 2019},
		{ID: "f", Title: "繁花", Year: 2023},
		{ID: "g", Title: "林深见鹿", Year: 2022},
	}
	var passed []SearchCandidate
	for _, c := range cands {
		c.Score = ScoreSeason("此刻的生活", "Season 1", 2026, c)
		if c.Score >= CandidateFloor {
			passed = append(passed, c)
		}
	}
	if len(passed) != 1 || passed[0].ID != "a" {
		t.Fatalf("expected only 此刻的生活 to pass, got %d: %+v", len(passed), passed)
	}
	// 精确标题+年份匹配、季名为纯 Season N 时季名相似度为 0（与插件一致），总分 0.80；
	// 0.90 自动阈值需季描述文本匹配或 TMDB 别名，MVP 不做自动选中
	if passed[0].Score < 0.80 {
		t.Errorf("exact match score = %f, want >= 0.80", passed[0].Score)
	}
}