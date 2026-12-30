package language

import (
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// 语言标签库：把容器里 ffprobe 报出的语言标签（ISO 639-1/2B/2T/3）解析成
// 规范码 + 中英文名。名称数据来自 x/text 内嵌的 CLDR 表，这里只补 BCP-47 之外的常见写法。
//
// 容器标签以 ISO 639-2/B 居多（cze、dut、gre、rum、may、fre、ger、chi），
// x/text 会把它们统一规范到 639-1（cs、nl、el、ro、ms、fr、de、zh）。

const UnknownLanguageChineseName = "未标注语言"

var (
	zhTagNamer = display.Languages(language.Chinese)
	enTagNamer = display.Languages(language.English)
)

// 非规范/历史写法，字幕文件名和部分封装工具都会产出
var aliasTagMap = map[string]string{
	"zhs": "zh-Hans",
	"zht": "zh-Hant",
	"chs": "zh-Hans",
	"cht": "zh-Hant",
	"cn":  "zh-Hans",
	"tw":  "zh-Hant",
	"hk":  "zh-Hant",
	"sg":  "zh-Hans",
	"mo":  "zh-Hant",
}

// 容器标签里出现的中文语种，cmn/yue 的 base 不是 zh，需要单独列出
var chineseBaseTags = map[language.Base]struct{}{
	language.MustParseBase("zh"):  {},
	language.MustParseBase("cmn"): {},
	language.MustParseBase("yue"): {},
}

// LanguageTagInfo 一条语言标签的解析结果
type LanguageTagInfo struct {
	Raw       string `json:"raw"`       // 原始标签
	Canonical string `json:"canonical"` // 规范化后的 BCP-47 标签，如 chi→zh、cze→cs
	Base      string `json:"base"`      // 规范化后的基础语言码，如 zh、en、ja、ko
	Region    string `json:"region"`    // 标签里写明的地区，如 TW、CN，没有则为空
	Chinese   string `json:"chinese"`   // 中文名，未识别时为「未标注语言」
	English   string `json:"english"`   // 英文名
	Native    string `json:"native"`    // 本语言自称，如 English、español、中文
	Script    string `json:"script"`    // 标签里显式标注的书写系统，hans / hant，其余为空
	IsChinese bool   `json:"is_chinese"`
	IsEnglish bool   `json:"is_english"`
	Known     bool   `json:"known"` // 是否是能识别出名称的语言标签
}

// nativeLanguageName 语言的自称（用规范化的基础语言取，避免 zh-Hans 显示成「简体中文」与简繁副标题重复）。
// CLDR 对少数没有显示数据的语言（ext、qaa、mul）会取到空表并 panic，这里兜底为空。
func nativeLanguageName(tag language.Tag, base language.Base) (name string) {

	defer func() {
		if recover() != nil {
			name = ""
		}
	}()
	return display.Languages(tag).Name(language.Make(base.String()))
}

// LookupLanguageTag 解析一个语言标签，任何输入都会返回可展示的结果
func LookupLanguageTag(raw string) LanguageTagInfo {

	info := LanguageTagInfo{
		Raw:     raw,
		Chinese: UnknownLanguageChineseName,
		Native:  UnknownLanguageChineseName,
	}

	normalized := strings.ToLower(strings.TrimSpace(raw))
	if canonical, bok := aliasTagMap[normalized]; bok {
		normalized = canonical
	}
	if normalized == "" {
		return info
	}

	tag, err := language.Parse(normalized)
	if err != nil || tag == language.Und {
		return info
	}

	base, _ := tag.Base()
	info.Canonical = tag.String()
	info.Base = base.String()
	info.English = enTagNamer.Name(tag)
	info.Chinese = zhTagNamer.Name(tag)
	if info.Chinese == "" {
		// 冷门语种 CLDR 可能只有英文名
		info.Chinese = info.English
	}
	info.Native = nativeLanguageName(tag, base)
	if info.Native == "" {
		info.Native = info.English
	}
	if info.Native == "" {
		info.Native = info.Chinese
	}
	if info.Native == "" {
		info.Native = UnknownLanguageChineseName
	}
	if info.Chinese == "" {
		return info
	}
	info.Known = true
	_, isChineseBase := chineseBaseTags[base]
	info.IsChinese = isChineseBase
	info.IsEnglish = base.String() == "en"
	// 书写系统和地区都只认标签里写明的，zh / chi / zh-TW 这类靠推断的不算，
	// 免得把没标简繁的轨说成简体（zh-my 会被推断成 Hant）
	if script, confidence := tag.Script(); confidence == language.Exact {
		switch script.String() {
		case "Hans":
			info.Script = "hans"
		case "Hant":
			info.Script = "hant"
		}
	}
	if region, confidence := tag.Region(); confidence == language.Exact {
		info.Region = region.String()
	}

	return info
}
