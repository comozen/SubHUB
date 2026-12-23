package translate_eval

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// briefSystemPrompt 要求模型从字幕样本中提取角色名和术语表，
// 用于后续翻译时注入用户提示词，确保跨批次译名一致。
const briefSystemPrompt = `你是专业的字幕翻译术语分析师。分析以下字幕样本，提取角色名和需要统一翻译的术语。

规则：
1. 只输出 JSON 对象，不要任何解释或代码块标记。
2. 只提取样本中有明确证据的条目，不要编造。没有可提取的条目时返回空数组。
3. characters: 出现的人名（含昵称），最多 20 个。preferredTranslation 使用简体中文通用译名。
4. glossary: 反复出现的专业术语、地名、组织名，最多 30 个。preferredTranslation 使用简体中文通用译名。
5. aliases: 同一角色/术语的其他称呼，没有则留空数组。
6. 样本可能是英语、日语或韩语，按原文语言识别，不要因为不是英文而跳过人名和术语。

输出格式（字段名必须完全一致）：
{"characters":[{"source":"原文","preferredTranslation":"中文","aliases":["别名"]}],"glossary":[{"source":"原文","preferredTranslation":"中文","aliases":[]}]}`

// BriefEntry 一个角色名或术语条目
type BriefEntry struct {
	Source               string   `json:"source"`
	PreferredTranslation string   `json:"preferredTranslation"`
	Aliases              []string `json:"aliases,omitempty"`
}

// TranslationBrief 全片术语参考
type TranslationBrief struct {
	Characters []BriefEntry `json:"characters"`
	Glossary   []BriefEntry `json:"glossary"`
}

const (
	// briefSampleSize 均匀采样的基础条数
	briefSampleSize = 200
	// briefNameMinCount 专名进入强制覆盖的最低出现次数
	briefNameMinCount = 3
	// briefMaxNameCues 因专名首次出现而额外并入的最大 cue 数
	briefMaxNameCues = 150
)

var (
	properNounRe = regexp.MustCompile(`[A-Z][a-zA-Z']{1,}`)
	wordRe       = regexp.MustCompile(`[a-zA-Z']+`)
	bracketRe    = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)
)

// briefStopWords 句首大写但并非专名的常见词/感叹词，避免污染候选
var briefStopWords = func() map[string]bool {
	words := `I I'm I'll I've I'd You You're You'll You've We We're We'll We've
He He's She She's They They're It It's That That's This There There's What What's
Who Who's Where Where's When Why How Okay OK Oh Ah Eh Hey Hi Hello Yeah Yep Yes No
Not So But And Or If Just Now Then Well Please Thanks Thank Sorry Stop Come Go Get
Give Hold Listen Look Take Wait Did Do Does Can Could Would Should Will My Your His
Her Their Our Me Him Them Us God Sir Madam Mister Miss Mrs Mr Ms The THE One Two Three
Nothing Something Everything Somebody Nobody Here Let's Alright Great Excuse Understood
Whatever Shoot Right Fine Sure Good Bad`
	set := make(map[string]bool)
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}()

func stripBrackets(s string) string {
	return bracketRe.ReplaceAllString(s, " ")
}

// selectBriefCues 返回两个来源的并集：
// 1) 全片均匀采样的基础条数；
// 2) 每个反复出现的专名的首次出现 cue，保证主角/地点名一定能进 brief。
func selectBriefCues(cues []Cue) []Cue {
	n := len(cues)
	if n <= briefSampleSize {
		return cues
	}

	selected := make(map[int]bool, briefSampleSize+16)
	step := float64(n) / float64(briefSampleSize)
	for i := 0; i < briefSampleSize; i++ {
		selected[int(float64(i)*step)] = true
	}
	for _, idx := range firstOccurrenceCuesOfRecurringNames(cues) {
		selected[idx] = true
	}

	out := make([]Cue, 0, len(selected))
	for i := 0; i < n; i++ {
		if selected[i] {
			out = append(out, cues[i])
		}
	}
	return out
}

// firstOccurrenceCuesOfRecurringNames 本地统计反复出现的大写专名，返回各自首次出现的 cue 下标。
// 纯正则与计数，不花 token；小写形式也常见的词视为普通词排除。
func firstOccurrenceCuesOfRecurringNames(cues []Cue) []int {
	capCount := make(map[string]int)
	lowCount := make(map[string]int)
	for _, c := range cues {
		clean := stripBrackets(c.Text)
		for _, w := range properNounRe.FindAllString(clean, -1) {
			capCount[w]++
		}
		for _, w := range wordRe.FindAllString(clean, -1) {
			if w == strings.ToLower(w) {
				lowCount[w]++
			}
		}
	}

	type cand struct {
		name  string
		count int
	}
	cands := make([]cand, 0, len(capCount))
	for w, cnt := range capCount {
		if cnt < briefNameMinCount || len(w) < 2 || briefStopWords[w] {
			continue
		}
		if lowCount[strings.ToLower(w)] > cnt/2 {
			continue
		}
		cands = append(cands, cand{w, cnt})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].count != cands[j].count {
			return cands[i].count > cands[j].count
		}
		return cands[i].name < cands[j].name
	})
	if len(cands) > briefMaxNameCues {
		cands = cands[:briefMaxNameCues]
	}

	isName := make(map[string]bool, len(cands))
	for _, c := range cands {
		isName[c.name] = true
	}

	assigned := make(map[string]bool, len(cands))
	firstCues := make([]int, 0, len(cands))
	for i, c := range cues {
		if len(assigned) >= len(cands) {
			break
		}
		for _, w := range properNounRe.FindAllString(stripBrackets(c.Text), -1) {
			if isName[w] && !assigned[w] {
				assigned[w] = true
				firstCues = append(firstCues, i)
			}
		}
	}
	return firstCues
}

func buildBriefUser(samples []Cue) string {
	builder := strings.Builder{}
	builder.WriteString("字幕样本（JSON 数组）：\n[")
	for i, cue := range samples {
		if i > 0 {
			builder.WriteString(",")
		}
		builder.WriteString(jsonString(cue.Text))
	}
	builder.WriteString("]")
	return builder.String()
}

// GenerateBrief 采样全片字幕，用一次 LLM 调用提取角色名和术语表。
// 调用失败或解析失败时返回空 brief，不阻塞后续翻译。
func GenerateBrief(ctx context.Context, client *LLMClient, source []Cue) (TranslationBrief, Usage, error) {
	samples := selectBriefCues(source)
	if len(samples) == 0 {
		return TranslationBrief{}, Usage{}, nil
	}

	reply, usage, err := client.Chat(ctx, briefSystemPrompt, buildBriefUser(samples))
	if err != nil {
		return TranslationBrief{}, usage, nil
	}

	brief, parseErr := parseBriefReply(reply)
	if parseErr != nil {
		return TranslationBrief{}, usage, nil
	}

	return brief, usage, nil
}

func parseBriefReply(reply string) (TranslationBrief, error) {
	start := strings.Index(reply, "{")
	end := strings.LastIndex(reply, "}")
	if start == -1 || end == -1 || end < start {
		return TranslationBrief{}, fmt.Errorf("brief reply has no json object: %s", truncateForError([]byte(reply)))
	}

	var brief TranslationBrief
	if err := json.Unmarshal([]byte(reply[start:end+1]), &brief); err != nil {
		return TranslationBrief{}, fmt.Errorf("parse brief failed: %w", err)
	}

	// 丢掉缺原文或缺译名的条目，避免把「- Rick → 」这种空译名注入提示词
	brief.Characters = validBriefEntries(brief.Characters)
	brief.Glossary = validBriefEntries(brief.Glossary)

	return brief, nil
}

func validBriefEntries(entries []BriefEntry) []BriefEntry {
	valid := make([]BriefEntry, 0, len(entries))
	for _, e := range entries {
		if strings.TrimSpace(e.Source) == "" || strings.TrimSpace(e.PreferredTranslation) == "" {
			continue
		}
		valid = append(valid, e)
	}
	return valid
}

// FormatBrief 把 brief 渲染成注入翻译用户提示词的文本块。
// 空 brief 返回空字符串。
func FormatBrief(brief *TranslationBrief) string {
	if brief == nil {
		return ""
	}

	var builder strings.Builder
	hasContent := false

	if len(brief.Characters) > 0 {
		hasContent = true
		builder.WriteString("角色译名（全片统一使用）：\n")
		for _, c := range brief.Characters {
			builder.WriteString(fmt.Sprintf("- %s → %s", c.Source, c.PreferredTranslation))
			if len(c.Aliases) > 0 {
				builder.WriteString(fmt.Sprintf("（别名：%s）", strings.Join(c.Aliases, "、")))
			}
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}

	if len(brief.Glossary) > 0 {
		hasContent = true
		builder.WriteString("术语表（全片统一使用）：\n")
		for _, g := range brief.Glossary {
			builder.WriteString(fmt.Sprintf("- %s → %s", g.Source, g.PreferredTranslation))
			if len(g.Aliases) > 0 {
				builder.WriteString(fmt.Sprintf("（别名：%s）", strings.Join(g.Aliases, "、")))
			}
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}

	if !hasContent {
		return ""
	}

	return builder.String()
}
