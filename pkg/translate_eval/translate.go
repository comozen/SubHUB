package translate_eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// missingRetryTimes 模型偶尔会漏掉个别条目，只重翻缺失的部分，避免整批白跑
const missingRetryTimes = 2

// TranslateSystemPrompt 字幕翻译的系统提示词。固定在代码里、不开放用户配置，
// 避免随意改动破坏 JSON 输出、占位符保留、字幕排版这些结构约定。
const TranslateSystemPrompt = `你是专业的影视字幕译者，把整部影片的字幕翻译成简体中文。

规则：
1. 只输出 JSON 数组，不要任何解释或代码块标记。
2. 数组顺序与输入条目顺序一致，数量必须完全相同。
3. 每条只翻译该条自身的内容，不得把相邻条目的内容挪进当前条。
4. 片段含义不清时宁可保守直译，不要借用相邻内容补全。
5. 人名、地名、专业术语在全片范围内使用同一个中文译名，优先采用通用译名，不要保留原文词句。
6. 源文是日语或韩语时，专业术语按中文通行译法翻译，不要照搬日文汉字词的字面写法，也不要保留韩语原词。
7. 斜体、系统提示、广播文字按对应语气处理，不要一律当对白。

字幕排版必须遵守中文字幕惯例：
8. 只去掉句末的句号和逗号；问号、感叹号、省略号必须保留，句中的逗号也必须保留。
9. 原文用换行或斜杠分隔的多个短句，译成中文后合并成一行，去掉分隔符。
10. 只有标点的行（如 ...）保持原样。
11. 去掉 <font>、{\an8} 这类非标准样式标签。`

type translateItem struct {
	I  int    `json:"i"`
	En string `json:"en,omitempty"`
	Zh string `json:"zh,omitempty"`
}

// Translate 整片一次交给模型，返回与原文一一对应的译文与累计 token 消耗。
// 产品路径固定传 TranslateSystemPrompt；systemPrompt 参数仅为评测工具覆盖提示词保留。
// brief 为预分析提取的角色/术语表（可为 nil）。
func Translate(ctx context.Context, client *LLMClient, source []Cue, systemPrompt string, brief *TranslationBrief) ([]Cue, Usage, error) {

	n := len(source)

	// 保护标签/URL/email，避免模型弄丢
	protectedTexts := make([]string, n)
	tokensPerCue := make([][]ProtectedToken, n)
	for i, cue := range source {
		text, tokens := protectText(cue.Text)
		protectedTexts[i] = text
		tokensPerCue[i] = tokens
	}

	// 构造保护后的 cue 数组
	protectedSource := make([]Cue, n)
	for i := range source {
		protectedSource[i] = source[i]
		protectedSource[i].Text = protectedTexts[i]
	}

	out := make([]Cue, n)
	copy(out, source)

	texts, missing, usage, err := callTranslate(ctx, client, systemPrompt, buildTranslateUser(protectedSource, brief), n)
	if err != nil {
		return nil, usage, err
	}

	// 还原占位符
	for i, text := range texts {
		if text == "" {
			continue
		}
		restored, restoreErr := restoreProtectedTokens(text, tokensPerCue[i])
		if restoreErr != nil {
			return nil, usage, fmt.Errorf("cue %d: %w", i, restoreErr)
		}
		out[i].Text = restored
	}

	// 重试缺失条目
	for attempt := 0; attempt < missingRetryTimes && len(missing) > 0; attempt++ {
		retrySource := make([]Cue, len(missing))
		for i, idx := range missing {
			retrySource[i] = source[idx]
			retrySource[i].Text = protectedTexts[idx]
		}

		retryTexts, retryMissing, retryUsage, err := callTranslate(ctx, client, systemPrompt, buildTranslateUser(retrySource, brief), len(retrySource))
		usage = usage.Add(retryUsage)
		if err != nil {
			break
		}

		for i, idx := range missing {
			if retryTexts[i] == "" {
				continue
			}
			restored, restoreErr := restoreProtectedTokens(retryTexts[i], tokensPerCue[idx])
			if restoreErr != nil {
				continue
			}
			out[idx].Text = restored
		}

		nextMissing := make([]int, 0, len(retryMissing))
		for _, subIdx := range retryMissing {
			nextMissing = append(nextMissing, missing[subIdx])
		}
		missing = nextMissing
	}

	return out, usage, nil
}

func callTranslate(ctx context.Context, client *LLMClient, system, user string, expected int) ([]string, []int, Usage, error) {

	reply, usage, err := client.ChatStream(ctx, system, user)
	if err != nil {
		// 复读被中止：尽量从已产出部分恢复，缺失条目交给上层重试
		if errors.Is(err, ErrRepetitiveOutput) {
			if texts, missing, perr := parseTranslateReply(reply, expected); perr == nil {
				return texts, missing, usage, nil
			}
		}
		return nil, nil, usage, err
	}

	texts, missing, err := parseTranslateReply(reply, expected)
	if err != nil {
		return nil, nil, usage, err
	}

	return texts, missing, usage, nil
}

func buildTranslateUser(source []Cue, brief *TranslationBrief) string {

	builder := strings.Builder{}

	if briefContent := FormatBrief(brief); briefContent != "" {
		builder.WriteString(briefContent)
	}

	// 占位符契约放代码里注入，不依赖用户可改的系统提示词
	if containsPlaceholder(source) {
		builder.WriteString("文本中的 __ST_TAG_n__、__ST_URL_n__、__ST_EMAIL_n__ 是受保护占位符，必须原样保留、不要翻译或改动，且保持原有顺序。\n\n")
	}

	builder.WriteString("待翻译条目（逐条翻译，按顺序返回 JSON 数组，格式 [{\"i\":序号,\"zh\":\"译文\"}]）：\n")
	for i, cue := range source {
		builder.WriteString(fmt.Sprintf("- {\"i\":%d,\"en\":%s}\n", i, jsonString(cue.Text)))
	}

	return builder.String()
}

func containsPlaceholder(source []Cue) bool {
	for _, cue := range source {
		if strings.Contains(cue.Text, "__ST_") {
			return true
		}
	}
	return false
}

// parseTranslateReply 解析译文数组，条数不足时不报错，返回缺失的下标由调用方重试。
// 输出被 max_tokens 截断时，尽可能恢复到最后一个完整条目。
func parseTranslateReply(reply string, expected int) ([]string, []int, error) {

	start := strings.Index(reply, "[")
	if start == -1 {
		return nil, nil, fmt.Errorf("reply has no json array: %s", truncateForError([]byte(reply)))
	}

	items, bok := decodeTranslateItems(reply[start:])
	if bok == false {
		items, bok = recoverTruncatedItems(reply[start:])
	}
	if bok == false {
		return nil, nil, fmt.Errorf("parse reply failed, no complete item: %s", truncateForError([]byte(reply)))
	}

	texts := make([]string, expected)
	seen := make([]bool, expected)
	for _, item := range items {
		if item.I < 0 || item.I >= expected {
			return nil, nil, fmt.Errorf("reply index %d out of range, expected %d items", item.I, expected)
		}
		if seen[item.I] {
			return nil, nil, fmt.Errorf("reply index %d duplicated", item.I)
		}
		texts[item.I] = item.Zh
		if strings.TrimSpace(item.Zh) != "" {
			seen[item.I] = true
		}
	}

	missing := make([]int, 0)
	for i, ok := range seen {
		if !ok {
			missing = append(missing, i)
		}
	}

	return texts, missing, nil
}

func decodeTranslateItems(body string) ([]translateItem, bool) {

	end := strings.LastIndex(body, "]")
	if end == -1 {
		return nil, false
	}

	items := make([]translateItem, 0)
	if err := json.Unmarshal([]byte(body[:end+1]), &items); err != nil {
		return nil, false
	}

	return items, true
}

// recoverTruncatedItems 从被截断的输出里最后一个完整对象处补齐 "]"，尽量救回已生成的条目
func recoverTruncatedItems(body string) ([]translateItem, bool) {

	searchEnd := len(body)
	for attempt := 0; attempt < 5; attempt++ {
		idx := strings.LastIndex(body[:searchEnd], "}")
		if idx < 0 {
			return nil, false
		}

		items := make([]translateItem, 0)
		if err := json.Unmarshal([]byte(body[:idx+1]+"]"), &items); err == nil {
			return items, true
		}

		searchEnd = idx
	}

	return nil, false
}

func jsonString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "\"\""
	}
	return string(encoded)
}
