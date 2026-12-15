package translate_eval

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ProtectedTokenKind 被保护的内容类型
type ProtectedTokenKind string

const (
	TokenTag   ProtectedTokenKind = "TAG"
	TokenURL   ProtectedTokenKind = "URL"
	TokenEmail ProtectedTokenKind = "EMAIL"
)

// ProtectedToken 一条被占位符替代的原始内容
type ProtectedToken struct {
	Placeholder string
	Raw         string
	Kind        ProtectedTokenKind
}

var (
	placeholderRe = regexp.MustCompile(`__ST_(?:TAG|URL|EMAIL)_\d+__`)
	standardTagRe = regexp.MustCompile(`</?[ibuIU]>`)
	urlRe         = regexp.MustCompile(`(?:https?://|ftp://|www\.)[^\s<>"']+`)
	emailRe       = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
)

type tokenMatch struct {
	start, end int
	raw        string
	kind       ProtectedTokenKind
}

// protectText 把 <i>/<b>/<u>、URL、email 替换为占位符。
// 返回保护后的文本和源码顺序的 token 列表。无匹配时原文不变。
func protectText(text string) (string, []ProtectedToken) {
	var matches []tokenMatch

	for _, loc := range standardTagRe.FindAllStringIndex(text, -1) {
		matches = append(matches, tokenMatch{loc[0], loc[1], text[loc[0]:loc[1]], TokenTag})
	}
	for _, loc := range urlRe.FindAllStringIndex(text, -1) {
		matches = append(matches, tokenMatch{loc[0], loc[1], text[loc[0]:loc[1]], TokenURL})
	}
	for _, loc := range emailRe.FindAllStringIndex(text, -1) {
		matches = append(matches, tokenMatch{loc[0], loc[1], text[loc[0]:loc[1]], TokenEmail})
	}

	if len(matches) == 0 {
		return text, nil
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].start < matches[j].start })

	// 去重：重叠的后续匹配扔掉
	deduped := []tokenMatch{matches[0]}
	for _, m := range matches[1:] {
		if m.start >= deduped[len(deduped)-1].end {
			deduped = append(deduped, m)
		}
	}

	tokens := make([]ProtectedToken, len(deduped))
	result := text
	// 从后往前替换，保持前面匹配的起始位置不移动
	for i := len(deduped) - 1; i >= 0; i-- {
		m := deduped[i]
		placeholder := fmt.Sprintf("__ST_%s_%d__", m.kind, i)
		result = result[:m.start] + placeholder + result[m.end:]
		tokens[i] = ProtectedToken{Placeholder: placeholder, Raw: m.raw, Kind: m.kind}
	}

	return result, tokens
}

// restoreProtectedTokens 校验译文里的占位符顺序与原始一致，然后还原为原始内容。
// 占位符数量不匹配、顺序错乱均返回 error。
func restoreProtectedTokens(translated string, tokens []ProtectedToken) (string, error) {
	if len(tokens) == 0 {
		return translated, nil
	}

	found := placeholderRe.FindAllString(translated, -1)

	if len(found) != len(tokens) {
		return "", fmt.Errorf("placeholder count mismatch: got %d, want %d", len(found), len(tokens))
	}
	for i, f := range found {
		if f != tokens[i].Placeholder {
			return "", fmt.Errorf("placeholder %d mismatch: got %s, want %s", i, f, tokens[i].Placeholder)
		}
	}

	result := translated
	for _, t := range tokens {
		result = strings.Replace(result, t.Placeholder, t.Raw, 1)
	}

	return result, nil
}
