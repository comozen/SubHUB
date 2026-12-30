package language

import (
	"reflect"
	"testing"
)

func TestParseSubTitle(t *testing.T) {

	empty := []string{}

	cases := []struct {
		title    string
		scripts  []string
		variants []string
	}{
		{"", empty, empty},
		{"  ", empty, empty},
		{"English", empty, empty},
		{"English (SDH)", empty, []string{"SDH"}},
		{"English (Forced) [SDH]", empty, []string{"Forced", "SDH"}},
		{"English (Signs & Songs)", empty, []string{"Signs & Songs"}},
		{"English (CC) (SDH)", empty, []string{"CC", "SDH"}},
		{"English (CC) ", empty, []string{"CC"}},
		{"Full (Dub)", empty, []string{"Dub"}},
		{"English Commentary", empty, empty},
		{"Modern Greek (1453-)", empty, empty},
		{"Spanish (Latin America)", empty, empty},
		{"简体中文", []string{"hans"}, empty},
		{"简体", []string{"hans"}, empty},
		{"繁中", []string{"hant"}, empty},
		{"正體中文", []string{"hant"}, empty},
		{"繁體中文 (SDH) [Forced]", []string{"hant"}, []string{"SDH", "Forced"}},
		{"简体中字", []string{"hans"}, empty},
		{"简英双语", []string{"hans"}, empty},
		{"繁体 (SDH)", []string{"hant"}, []string{"SDH"}},
		{"中英双语 (Forced)", empty, []string{"Forced"}},
		{"Simplified, Chinese", []string{"hans"}, empty},
		{"Chinese Traditional (SDH)", []string{"hant"}, []string{"SDH"}},
		{"简体 English (CC)", []string{"hans"}, []string{"CC"}},
		{"CHS", []string{"hans"}, empty},
		{"chs&eng", []string{"hans"}, empty},
		{"中文(简英,subhd)", []string{"hans"}, empty},
		{"Chinese (简体, SDH)", []string{"hans"}, []string{", SDH"}},
	}

	for _, tt := range cases {
		got := ParseSubTitle(tt.title)
		if reflect.DeepEqual(got.Scripts, tt.scripts) == false ||
			reflect.DeepEqual(got.Variants, tt.variants) == false {
			t.Fatalf("ParseSubTitle(%q) = %+v，期望 scripts=%v variants=%v", tt.title, got, tt.scripts, tt.variants)
		}
	}
}

func TestTitleHasChineseKeyword(t *testing.T) {

	cases := map[string]bool{
		"简体中字":       true,
		"中英双语":       true,
		"国语":         true,
		"Chinese":    true,
		"Mandarin":   true,
		"English":    false,
		"Commentary": false,
		"":           false,
	}

	for title, want := range cases {
		if got := TitleHasChineseKeyword(title); got != want {
			t.Fatalf("TitleHasChineseKeyword(%q) = %v，期望 %v", title, got, want)
		}
	}
}

func TestSubDisplayName(t *testing.T) {
	cases := []struct {
		iso   string
		title string
		want  string
	}{
		// 中英双语优先，不分简繁
		{"chi", "简英双语", "中英双语"},
		{"chi", "繁英双语", "中英双语"},
		{"chi", "中英双字", "中英双语"},
		// 单语中文按显式简繁，没有就只写中文
		{"chi", "简体中字", "简体中文"},
		{"chi", "繁體中文", "繁体中文"},
		{"zhs", "", "简体中文"},
		{"zht", "", "繁体中文"},
		{"chi", "", "中文"},
		// 其它语种给语言中文名
		{"eng", "English (SDH)", "英语"},
		{"kor", "Korean (SDH)", "韩语"},
		{"gre", "Modern Greek (1453-)", "希腊语"},
		{"ara", "Arabic", "阿拉伯语"},
		// 标题写明简繁优先于非中文语言标签
		{"eng", "简体中文", "简体中文"},
		// 语言也解析不了
		{"", "", ""},
		{"und", "", ""},
	}

	for _, one := range cases {
		info := LookupLanguageTag(one.iso)
		got := SubDisplayName(info, one.title, ParseSubTitle(one.title))
		if got != one.want {
			t.Fatalf("SubDisplayName(%q, %q) = %q，期望 %q", one.iso, one.title, got, one.want)
		}
	}
}
