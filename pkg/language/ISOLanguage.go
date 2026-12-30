package language

import (
	"fmt"

	language2 "github.com/comozen/SubHUB/pkg/types/language"
)

// 支持的语言，导出与翻译链路只处理这四种
var supportLangBases = map[string]struct{}{
	"zh": {}, "en": {}, "ja": {}, "ko": {},
}

// ISOString2SupportLang 从语言缩写字符串转换为内部的 MyLanguage 类型
// 标签解析统一走 tagdb，这里只负责映射到内部语言类型
func ISOString2SupportLang(isoString string) language2.MyLanguage {

	info := LookupLanguageTag(isoString)
	switch info.Base {
	case "zh":
		return chineseVariantLang(info)
	case "en":
		return language2.English
	case "ja":
		return language2.Japanese
	case "ko":
		return language2.Korean
	}

	return language2.Unknown
}

// chineseVariantLang 简繁只看标签里写明的书写系统或地区，都没写就只算中文，不标简繁
func chineseVariantLang(info LanguageTagInfo) language2.MyLanguage {

	switch info.Script {
	case "hans":
		return language2.ChineseSimple
	case "hant":
		return language2.ChineseTraditional
	}
	switch info.Region {
	case "CN", "SG", "MY":
		return language2.ChineseSimple
	case "TW", "HK", "MO":
		return language2.ChineseTraditional
	}

	return language2.Chinese
}

// IsSupportISOString 是否是受支持的语言，中、英、日、韩
func IsSupportISOString(isoString string) bool {

	_, bok := supportLangBases[LookupLanguageTag(isoString).Base]
	return bok
}

// ISOSupportRegexRule 获取 ISO 匹配的 regex 表达式
func ISOSupportRegexRule() string {

	if isoISORegString != "" {
		return isoISORegString
	}

	isoISORegString = language2.RegISORuleFront

	isoISORegString += addISORegSubLangString(language2.SubSuffixZhEn)
	isoISORegString += addISORegSubLangString(language2.SubSuffixZhJa)
	isoISORegString += addISORegSubLangString(language2.SubSuffixZhKo)

	isoISORegString += addISORegSubLangString(language2.ChineseISO_Hans)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_Hant)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_CN)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_TW)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_SG)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_MY)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_HK)
	isoISORegString += addISORegSubLangString(language2.ChineseISO_MO)

	isoISORegString += addISORegSubLangString(language2.ISO_639_1_Chinese)
	isoISORegString += addISORegSubLangString(language2.ISO_639_1_English)
	isoISORegString += addISORegSubLangString(language2.ISO_639_1_Korean)
	isoISORegString += addISORegSubLangString(language2.ISO_639_1_Japanese)

	isoISORegString += addISORegSubLangString(language2.ISO_639_2T_Chinese)
	isoISORegString += addISORegSubLangString(language2.ISO_639_2T_English)
	isoISORegString += addISORegSubLangString(language2.ISO_639_2T_Korean)
	isoISORegString += addISORegSubLangString(language2.ISO_639_2T_Japanese)

	isoISORegString += addISORegSubLangString(language2.ISO_639_2B_Chinese)

	isoISORegString += language2.RegISORuleEnd

	return isoISORegString
}

func addISORegSubLangString(inLang string) string {
	return fmt.Sprintf(`\b%s\b|`, inLang)
}

var isoISORegString = ""
