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