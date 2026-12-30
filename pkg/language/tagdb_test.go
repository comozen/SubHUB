package language

import (
	"encoding/json"
	"os"
	"sort"
	"testing"
)

// 可能的爱（2026）内封 55 轨、30 种语言的真实标签，作为语言标签库的标本
func TestLookupLanguageTagSpecimen(t *testing.T) {

	cases := map[string]struct {
		canonical string
		chinese   string
	}{
		"ara": {"ar", "阿拉伯语"},
		"chi": {"zh", "中文"},
		"cze": {"cs", "捷克语"},
		"dan": {"da", "丹麦语"},
		"dut": {"nl", "荷兰语"},
		"eng": {"en", "英语"},
		"fil": {"fil", "菲律宾语"},
		"fin": {"fi", "芬兰语"},
		"fre": {"fr", "法语"},
		"ger": {"de", "德语"},
		"gre": {"el", "希腊语"},
		"heb": {"he", "希伯来语"},
		"hrv": {"hr", "克罗地亚语"},
		"hun": {"hu", "匈牙利语"},
		"ind": {"id", "印度尼西亚语"},
		"ita": {"it", "意大利语"},
		"jpn": {"ja", "日语"},
		"kor": {"ko", "韩语"},
		"may": {"ms", "马来语"},
		"nob": {"nb", "书面挪威语"},
		"pol": {"pl", "波兰语"},
		"por": {"pt", "葡萄牙语"},
		"rum": {"ro", "罗马尼亚语"},
		"rus": {"ru", "俄语"},
		"spa": {"es", "西班牙语"},
		"swe": {"sv", "瑞典语"},
		"tha": {"th", "泰语"},
		"tur": {"tr", "土耳其语"},
		"ukr": {"uk", "乌克兰语"},
		"vie": {"vi", "越南语"},
	}

	for raw, want := range cases {
		info := LookupLanguageTag(raw)
		if info.Known == false {
			t.Fatalf("%s 未识别", raw)
		}
		if info.Canonical != want.canonical || info.Chinese != want.chinese {
			t.Fatalf("%s = (%s, %s)，期望 (%s, %s)",
				raw, info.Canonical, info.Chinese, want.canonical, want.chinese)
		}
	}
}

// 用真实 ffprobe 输出校验：每条轨都能解析，且能归并出预期的语言数
func TestLookupLanguageTagSpecimenFixture(t *testing.T) {

	content, err := os.ReadFile("testdata/possible_love_embedded_subs.json")
	if err != nil {
		t.Fatal(err)
	}

	var probe struct {
		Streams []struct {
			Tags map[string]string `json:"tags"`
		} `json:"streams"`
	}
	if err = json.Unmarshal(content, &probe); err != nil {
		t.Fatal(err)
	}
	if len(probe.Streams) != 55 {
		t.Fatalf("样本轨数 = %d，期望 55", len(probe.Streams))
	}

	counts := map[string]int{}
	for _, stream := range probe.Streams {
		info := LookupLanguageTag(stream.Tags["language"])
		if info.Known == false || info.Chinese == UnknownLanguageChineseName {
			t.Fatalf("标签 %q 解析失败：%+v", stream.Tags["language"], info)
		}
		if info.Native == "" {
			t.Fatalf("标签 %q 缺少本语言自称：%+v", stream.Tags["language"], info)
		}
		counts[info.Canonical]++
	}

	if len(counts) != 30 {
		canonicals := make([]string, 0, len(counts))
		for canonical := range counts {
			canonicals = append(canonicals, canonical)
		}
		sort.Strings(canonicals)
		t.Fatalf("语言数 = %d，期望 30：%v", len(counts), canonicals)
	}
	if counts["es"] != 6 || counts["en"] != 5 || counts["ko"] != 3 || counts["pt"] != 3 {
		t.Fatalf("重复轨统计不符：%v", counts)
	}
}

// 展示用本语言自称：English、español、日本語、中文；取不到时退回英文名或占位
func TestLookupLanguageTagNativeNames(t *testing.T) {

	cases := map[string]string{
		"eng":     "English",
		"chi":     "中文",
		"spa":     "español",
		"fre":     "français",
		"ger":     "Deutsch",
		"jpn":     "日本語",
		"kor":     "한국어",
		"cze":     "čeština",
		"nob":     "norsk bokmål",
		"yue":     "粵語",
		"zh-Hant": "中文",
		"chs":     "中文",
		"ext":     "Extremaduran",
		"und":     UnknownLanguageChineseName,
		"":        UnknownLanguageChineseName,
		"zzz":     UnknownLanguageChineseName,
	}

	for raw, want := range cases {
		if got := LookupLanguageTag(raw).Native; got != want {
			t.Fatalf("%q native = %q，期望 %q", raw, got, want)
		}
	}
}

// 显式书写系统：zhs/zht 这类非标写法归一后要带出简繁，靠推断的不算
func TestLookupLanguageTagScript(t *testing.T) {

	cases := map[string]string{
		"zhs":     "hans",
		"zht":     "hant",
		"chs":     "hans",
		"cht":     "hant",
		"zh-Hans": "hans",
		"zh-Hant": "hant",
		"chi":     "",
		"zh":      "",
		"zh-TW":   "",
		"eng":     "",
	}

	for raw, want := range cases {
		if got := LookupLanguageTag(raw).Script; got != want {
			t.Fatalf("%q script = %q，期望 %q", raw, got, want)
		}
	}
}

func TestLookupLanguageTagAliasesAndChinese(t *testing.T) {

	cases := []struct {
		raw       string
		canonical string
		chinese   string
		isChinese bool
		known     bool
	}{
		{"zho", "zh", "中文", true, true},
		{"cmn", "cmn", "中文", true, true},
		{"yue", "yue", "粤语", true, true},
		{"zh-Hans", "zh-Hans", "简体中文", true, true},
		{"zh-Hant", "zh-Hant", "繁体中文", true, true},
		{"zh-TW", "zh-TW", "中文", true, true},
		{"chs", "zh-Hans", "简体中文", true, true},
		{"cht", "zh-Hant", "繁体中文", true, true},
		{"zhs", "zh-Hans", "简体中文", true, true},
		{"zht", "zh-Hant", "繁体中文", true, true},
		{"cn", "zh-Hans", "简体中文", true, true},
		{"tw", "zh-Hant", "繁体中文", true, true},
		{"und", "", UnknownLanguageChineseName, false, false},
		{"", "", UnknownLanguageChineseName, false, false},
		{"zzz", "", UnknownLanguageChineseName, false, false},
		{"ext", "ext", "Extremaduran", false, true},
	}

	for _, tt := range cases {
		info := LookupLanguageTag(tt.raw)
		if info.Canonical != tt.canonical || info.Chinese != tt.chinese ||
			info.IsChinese != tt.isChinese || info.Known != tt.known {
			t.Fatalf("%q = %+v，期望 canonical=%q chinese=%q isChinese=%v known=%v",
				tt.raw, info, tt.canonical, tt.chinese, tt.isChinese, tt.known)
		}
	}
}
