package translate_eval

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const SeverityWarning = "warning"

// Violation 翻译质量问题。当前只产出 warning，用于日志/统计，不改变译文。
type Violation struct {
	Code     string
	Severity string
	CueIndex int // 0-based
	Message  string
}

// ValidateOptions 校验阈值，零值走默认
type ValidateOptions struct {
	MaxLineRunes int     // 单条译文字数上限
	HardCps      float64 // 每秒显示字符数硬上限
}

func (o ValidateOptions) withDefaults() ValidateOptions {
	if o.MaxLineRunes <= 0 {
		o.MaxLineRunes = 40
	}
	if o.HardCps <= 0 {
		o.HardCps = 30
	}
	return o
}

var (
	validateStripRe = regexp.MustCompile(`<[^>]*>|__ST_[A-Z]+_\d+__`)
	// 只在出现 ≥4 个连续字母时判为英文残留，避免 OK/VIP/TV 这类缩写误报
	latinWordRe = regexp.MustCompile(`[A-Za-z]{4,}`)
)

// ValidateTranslation 检查译文：未翻译、中英混排、行过长、语速过快。
// 全部为 warning，供调用方记录，不影响已产出的译文。
func ValidateTranslation(source, target []Cue, opts ValidateOptions) []Violation {
	opts = opts.withDefaults()

	n := len(target)
	if len(source) < n {
		n = len(source)
	}

	out := make([]Violation, 0)
	for i := 0; i < n; i++ {
		text := strings.TrimSpace(target[i].Text)
		plain := strings.TrimSpace(validateStripRe.ReplaceAllString(text, ""))
		if plain == "" {
			continue
		}
		ts := strings.TrimSpace(source[i].Start)

		hasCJK := containsCJK(plain)
		hasLatin := latinWordRe.MatchString(plain)

		if !hasCJK && hasLatin {
			out = append(out, Violation{
				Code: "untranslated", Severity: SeverityWarning, CueIndex: i,
				Message: fmt.Sprintf("cue %d @ %s 疑似未翻译: %s", i+1, ts, truncateRunes(text, 30)),
			})
			continue
		}
		if hasCJK && hasLatin {
			out = append(out, Violation{
				Code: "mixed_latin", Severity: SeverityWarning, CueIndex: i,
				Message: fmt.Sprintf("cue %d @ %s 中英混排: %s", i+1, ts, truncateRunes(text, 30)),
			})
		}
		if rc := len([]rune(text)); rc > opts.MaxLineRunes {
			out = append(out, Violation{
				Code: "line_too_long", Severity: SeverityWarning, CueIndex: i,
				Message: fmt.Sprintf("cue %d @ %s 过长(%d 字)", i+1, ts, rc),
			})
		}
		if cps, ok := cueCps(source[i], text); ok && cps > opts.HardCps {
			out = append(out, Violation{
				Code: "cps_high", Severity: SeverityWarning, CueIndex: i,
				Message: fmt.Sprintf("cue %d @ %s 语速过快(%.1f 字/秒)", i+1, ts, cps),
			})
		}
	}
	return out
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// cueCps 按源 cue 时长算译文字符/秒，时间非法返回 false
func cueCps(sourceCue Cue, text string) (float64, bool) {
	start, ok1 := SrtTimeToMs(sourceCue.Start)
	end, ok2 := SrtTimeToMs(sourceCue.End)
	if !ok1 || !ok2 || end <= start {
		return 0, false
	}
	secs := float64(end-start) / 1000.0
	return float64(len([]rune(text))) / secs, true
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
