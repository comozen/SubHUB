package danmaku

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// 匹配打分——移植自 danmuplus DanmuMatchScorer

const (
	WeightParentName   = 0.60
	WeightSeasonName   = 0.20
	WeightYear         = 0.20
	WeightMovieTitle   = 0.82
	WeightMovieYear    = 0.18
	AutomaticThreshold = 0.90
	CandidateFloor     = 0.58
)

var (
	wsRe       = regexp.MustCompile(`\s+`)
	reSeason   = regexp.MustCompile(`(?i)season\s*(\d+)`)
	reSeason2  = regexp.MustCompile(`(?i)\bs(\d{1,2})\b`)
)

// ScoreSeason scores a season candidate.
func ScoreSeason(parentName, seasonName string, year int, c SearchCandidate) float64 {
	pn := normalize(parentName)
	sn := normalize(seasonName)
	cp := normalize(c.Title)
	return WeightParentName*similarity(cp, pn) +
		WeightSeasonName*similarity(cp, sn) +
		WeightYear*binYear(year, c.Year)
}

// ScoreMovie scores a movie candidate.
func ScoreMovie(title string, year int, c SearchCandidate) float64 {
	t := normalize(title)
	ct := normalize(c.Title)
	return WeightMovieTitle*similarity(ct, t) +
		WeightMovieYear*binYear(year, c.Year)
}

func binYear(a, b int) float64 {
	if a > 0 && b > 0 && a == b {
		return 1.0
	}
	return 0.0
}

// normalize strips whitespace, punctuation, and season patterns for comparison.
func normalize(s string) string {
	s = wsRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	// strip punctuation but keep CJK + ASCII letters/digits
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		if r == '-' || r == '_' || r == '.' || r == ',' ||
		r == '，' || r == '。' || r == '·' || r == '：' || r == '!' || r == '?' {
			continue
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// similarity returns a normalized Levenshtein similarity (0..1).
func similarity(a, b string) float64 {
	if a == "" && b == "" {
		return 1.0
	}
	if a == "" || b == "" {
		return 0.0
	}
	d := levenshteinDistance([]rune(a), []rune(b))
	maxLen := math.Max(float64(len([]rune(a))), float64(len([]rune(b))))
	return 1.0 - float64(d)/maxLen
}

func levenshteinDistance(a, b []rune) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = mini(d[i-1][j]+1, mini(d[i][j-1]+1, d[i-1][j-1]+cost))
		}
	}
	return d[la][lb]
}

func mini(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ParseSeasonNumber extracts a season number from a display name.
func ParseSeasonNumber(s string) (int, bool) {
	if m := reSeason.FindStringSubmatch(s); m != nil {
		n, err := strconv.Atoi(m[1])
		return n, err == nil
	}
	if m := reSeason2.FindStringSubmatch(s); m != nil {
		n, err := strconv.Atoi(m[1])
		return n, err == nil
	}
	return 0, false
}