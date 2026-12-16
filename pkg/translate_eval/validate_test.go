package translate_eval

import (
	"strings"
	"testing"
)

func hasCode(vs []Violation, code string) bool {
	for _, v := range vs {
		if v.Code == code {
			return true
		}
	}
	return false
}

func TestValidateMessageHasTimestamp(t *testing.T) {
	src := []Cue{{Start: "00:12:34,120", End: "00:12:36,000", Text: "Hello there."}}
	tgt := []Cue{{Start: "00:12:34,120", End: "00:12:36,000", Text: "Hello there."}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{})
	if len(vs) == 0 || !strings.Contains(vs[0].Message, "00:12:34,120") {
		t.Fatalf("warning message should carry the timestamp: %#v", vs)
	}
}

func TestValidateClean(t *testing.T) {
	src := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "Hello there."}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "你好啊。"}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{})
	if len(vs) != 0 {
		t.Fatalf("clean translation should have no warnings, got %#v", vs)
	}
}

func TestValidateUntranslated(t *testing.T) {
	src := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "Hello there."}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "Hello there."}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{})
	if !hasCode(vs, "untranslated") {
		t.Fatalf("want untranslated warning, got %#v", vs)
	}
}

func TestValidateMixedLatin(t *testing.T) {
	src := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "Ask Alexei."}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:03,000", Text: "问 Alexei。"}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{})
	if !hasCode(vs, "mixed_latin") {
		t.Fatalf("want mixed_latin warning, got %#v", vs)
	}
}

func TestValidateAcronymNotMixed(t *testing.T) {
	// VIP/TV 这类缩写（<4 字母）不算英文残留
	src := []Cue{{Start: "00:00:01,000", End: "00:00:05,000", Text: "VIP room."}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:05,000", Text: "VIP 包间。"}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{})
	if hasCode(vs, "mixed_latin") || hasCode(vs, "untranslated") {
		t.Fatalf("acronym should not be flagged, got %#v", vs)
	}
}

func TestValidateLineTooLong(t *testing.T) {
	long := ""
	for i := 0; i < 50; i++ {
		long += "字"
	}
	src := []Cue{{Start: "00:00:01,000", End: "00:00:10,000", Text: "x"}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:10,000", Text: long}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{MaxLineRunes: 40})
	if !hasCode(vs, "line_too_long") {
		t.Fatalf("want line_too_long, got %#v", vs)
	}
}

func TestValidateCpsHigh(t *testing.T) {
	// 1 秒内显示 40 个汉字 => 40 字/秒
	long := ""
	for i := 0; i < 40; i++ {
		long += "字"
	}
	src := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "x"}}
	tgt := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: long}}
	vs := ValidateTranslation(src, tgt, ValidateOptions{HardCps: 30, MaxLineRunes: 100})
	if !hasCode(vs, "cps_high") {
		t.Fatalf("want cps_high, got %#v", vs)
	}
}

func TestSrtTimeToMs(t *testing.T) {
	cases := map[string]int64{
		"00:00:01,500": 1500,
		"01:02:03,004": 3723004,
		"00:00:00.000": 0,
		"02:06:25,709": 7585709,
	}
	for in, want := range cases {
		got, ok := SrtTimeToMs(in)
		if !ok || got != want {
			t.Errorf("SrtTimeToMs(%q) = %d,%v want %d", in, got, ok, want)
		}
	}
	if _, ok := SrtTimeToMs("garbage"); ok {
		t.Error("invalid time should return false")
	}
}
