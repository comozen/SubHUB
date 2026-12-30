package language

import (
	"regexp"
	"strings"
)

// SubTitleInfo 轨标题拆出来的结构化信息
type SubTitleInfo struct {
	Scripts  []string `json:"scripts"`  // 简繁标记：hans / hant，顺序固定
	Variants []string `json:"variants"` // 括号里的变体词，保留原始写法
}

// 简繁标记的各种写法，中英文和旧编码都收，统一成 hans/hant
var subTitleScriptWords = map[string]string{
	"简体中文":        "hans",
	"简体":          "hans",
	"简中":          "hans",
	"简":           "hans",
	"簡體中文":        "hans",
	"簡體":          "hans",
	"簡中":          "hans",
	"簡":           "hans",
	"simplified":  "hans",
	"hans":        "hans",
	"chs":         "hans",
	"繁體中文":        "hant",
	"繁体中文":        "hant",
	"繁體":          "hant",
	"繁体":          "hant",
	"繁中":          "hant",
	"正體":          "hant",
	"正体":          "hant",
	"繁":           "hant",
	"traditional": "hant",
	"hant":        "hant",
	"cht":         "hant",
}

// 轨标题里可识别的变体词，只有整个括号内容都由这些词组成才会被抽成副标题，
// 避免把「Modern Greek (1453-)」「Spanish (Latin America)」这类说明也抽出来
var subTitleVariantTokens = map[string]struct{}{
	"sdh":        {},
	"cc":         {},
	"hi":         {},
	"forced":     {},
	"stripped":   {},
	"commentary": {},
	"dub":        {},
	"dubbed":     {},
	"full":       {},
	"signs":      {},
	"songs":      {},
	"textless":   {},
}

// 标题里表示中文字幕的关键词，语言标签没写明中文时兜底判定用
var subTitleChineseKeywords = []string{
	"中文", "简体", "繁体", "简英", "中英", "国语", "中字", "chinese", "mandarin",
}

var (
	subTitleScriptPattern  = regexp.MustCompile(`(?i)簡體中文|簡體|簡中|简体中文|简体|简中|繁體中文|繁体中文|繁體|繁体|繁中|正體|正体|簡|简|繁|\b(?:simplified|traditional|hans|hant|chs|cht)\b`)
	subTitleBracketPattern = regexp.MustCompile(`[\(（\[［【\{｛]([^\(\)（）\[\]［］【】\{\}｛｝]*)[\)）\]］】\}｝]`)
)

// ParseSubTitle 把内封字幕轨的原始标题拆成结构化信息：
// English (SDH) → Variants=["SDH"], Scripts=[]
// Simplified, Chinese → Variants=[], Scripts=["hans"]
func ParseSubTitle(title string) SubTitleInfo {

	info := SubTitleInfo{
		Scripts:  make([]string, 0),
		Variants: make([]string, 0),
	}

	scriptCodes := make(map[string]struct{})
	// 先抽简繁标记，它们不总在括号里（「简体」「Simplified, Chinese」）
	withoutScripts := subTitleScriptPattern.ReplaceAllStringFunc(title, func(token string) string {
		if code, bok := subTitleScriptWords[strings.ToLower(token)]; bok {
			scriptCodes[code] = struct{}{}
		}
		return ""
	})

	for _, matches := range subTitleBracketPattern.FindAllStringSubmatch(withoutScripts, -1) {
		content := ""
		if len(matches) > 1 {
			content = matches[1]
		}
		tokens := strings.FieldsFunc(strings.ToLower(content), func(r rune) bool {
			return (r >= 'a' && r <= 'z') == false && (r >= '0' && r <= '9') == false
		})
		if len(tokens) == 0 {
			continue
		}
		allVariant := true
		for _, token := range tokens {
			if _, bok := subTitleVariantTokens[token]; bok == false {
				allVariant = false
				break
			}
		}
		if allVariant {
			info.Variants = append(info.Variants, strings.TrimSpace(content))
		}
	}

	for _, code := range []string{"hans", "hant"} {
		if _, bok := scriptCodes[code]; bok {
			info.Scripts = append(info.Scripts, code)
		}
	}

	return info
}

// TitleHasChineseKeyword 标题里是否出现中文字幕关键词，不区分大小写
func TitleHasChineseKeyword(title string) bool {

	lowerTitle := strings.ToLower(title)
	for _, keyword := range subTitleChineseKeywords {
		if strings.Contains(lowerTitle, keyword) {
			return true
		}
	}
	return false
}

// 轨标题里表示中英双语的常见写法，命中就归为「中英双语」，不再带简繁
var subTitleBilingualWords = []string{"中英", "简英", "繁英"}

// SubDisplayName 轨的规范中文名：中英双语 > 简体中文/繁体中文 > 语言中文名
func SubDisplayName(info LanguageTagInfo, rawTitle string, titleInfo SubTitleInfo) string {

	lowerTitle := strings.ToLower(rawTitle)
	for _, word := range subTitleBilingualWords {
		if strings.Contains(lowerTitle, word) {
			return "中英双语"
		}
	}
	if label := chineseScriptLabel(titleInfo.Scripts, info.Script); label != "" {
		return label
	}
	if info.IsChinese {
		return "中文"
	}
	if info.Known == false {
		return ""
	}
	return info.Chinese
}

// chineseScriptLabel 简繁只看显式信息：轨标题优先，其次语言标签；都写明或不明确就返回空
func chineseScriptLabel(titleScripts []string, languageScript string) string {

	hans, hant := false, false
	for _, code := range titleScripts {
		switch code {
		case "hans":
			hans = true
		case "hant":
			hant = true
		}
	}
	if hans == false && hant == false {
		switch languageScript {
		case "hans":
			hans = true
		case "hant":
			hant = true
		}
	}
	switch {
	case hans && hant == false:
		return "简体中文"
	case hant && hans == false:
		return "繁体中文"
	default:
		return ""
	}
}
