package translate_eval

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// assHeader 参照常见的中英双语字幕排版：中文白字 65 号，英文淡蓝 50 号斜体
const assHeader = `[Script Info]
; Powered by SubHUB
ScriptType: v4.00+
WrapStyle: 2
Collisions: Normal
ScaledBorderAndShadow: yes
YCbCr Matrix: TV.709
PlayResX: 1920
PlayResY: 1080

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Default,Microsoft YaHei,65,&H00FFFFFF,&H000000FF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,1.5,0,2,40,40,28,1
Style: English,Microsoft YaHei,50,&H0062A8EB,&H000000FF,&H00000000,&H00000000,0,-1,0,0,100,100,0,0,1,1.5,0,2,40,40,28,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`

var (
	assItalicOpen   = regexp.MustCompile(`(?i)<i>`)
	assItalicClose  = regexp.MustCompile(`(?i)</i>`)
	assBoldOpen     = regexp.MustCompile(`(?i)<b>`)
	assBoldClose    = regexp.MustCompile(`(?i)</b>`)
	assStyleTagStub = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
)

// ToAss 把源字幕与译文拼成双语 ASS，中文在上、英文在下，英文用更小的字号
func ToAss(source, translated []Cue) (string, error) {

	if len(source) != len(translated) {
		return "", fmt.Errorf("source and translated cue count mismatch: %d vs %d", len(source), len(translated))
	}

	builder := strings.Builder{}
	builder.WriteString(assHeader)

	for i := range source {
		start, err := srtTimeToAssTime(source[i].Start)
		if err != nil {
			return "", err
		}
		end, err := srtTimeToAssTime(source[i].End)
		if err != nil {
			return "", err
		}

		chinese := escapeAssText(translated[i].Text)
		english := escapeAssText(source[i].Text)
		if chinese == "" || english == "" {
			continue
		}

		builder.WriteString(fmt.Sprintf(
			"Dialogue: 0,%s,%s,Default,,0,0,0,,%s\\N{\\rEnglish}%s\n",
			start, end, chinese, english,
		))
	}

	return builder.String(), nil
}

// srtTimeToAssTime 00:00:10,369 -> 0:00:10.36，ASS 时间精度只到百分秒
func srtTimeToAssTime(value string) (string, error) {

	normalized := strings.ReplaceAll(strings.TrimSpace(value), ",", ".")
	parts := strings.Split(normalized, ":")
	if len(parts) != 3 {
		return "", fmt.Errorf("unexpected srt time %q", value)
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", err
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", err
	}

	secondParts := strings.Split(parts[2], ".")
	if len(secondParts) != 2 {
		return "", fmt.Errorf("unexpected srt time %q", value)
	}
	second, err := strconv.Atoi(secondParts[0])
	if err != nil {
		return "", err
	}
	millisecond, err := strconv.Atoi(secondParts[1])
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%d:%02d:%02d.%02d", hour, minute, second, millisecond/10), nil
}

// escapeAssText 转义 ASS 特殊字符，并把 HTML 样式标签换成 ASS 标签
func escapeAssText(text string) string {

	converted := html.UnescapeString(text)

	// 先把用户文本里的花括号转掉，避免被当成 ASS 标签；
	// 必须在下方的标签转换之前做，否则会把刚生成的 {\i1} 也一起转掉
	converted = strings.ReplaceAll(converted, "{", "(")
	converted = strings.ReplaceAll(converted, "}", ")")

	converted = assItalicOpen.ReplaceAllString(converted, `{\i1}`)
	converted = assItalicClose.ReplaceAllString(converted, `{\i0}`)
	converted = assBoldOpen.ReplaceAllString(converted, `{\b1}`)
	converted = assBoldClose.ReplaceAllString(converted, `{\b0}`)
	converted = assStyleTagStub.ReplaceAllString(converted, "")

	// 换行要转成 ASS 硬换行
	converted = strings.ReplaceAll(converted, "\r\n", "\n")
	converted = strings.ReplaceAll(converted, "\n", `\N`)

	return strings.TrimSpace(converted)
}

// BilingualCue 双语 ASS 的一条，含时间轴与中英文本
type BilingualCue struct {
	Start   string
	End     string
	Chinese string
	English string
}

var assFormatTagRegexp = regexp.MustCompile(`\{[^}]*\}`)

// ParseBilingualAss 解析本程序生成的双语 ASS，按 Dialogue 行取回中英对照
func ParseBilingualAss(content string) ([]BilingualCue, error) {

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	format := make([]string, 0)
	inEvents := false
	cues := make([]BilingualCue, 0)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inEvents = strings.EqualFold(trimmed, "[Events]")
			continue
		}
		if inEvents == false {
			continue
		}

		lowerLine := strings.ToLower(trimmed)
		if strings.HasPrefix(lowerLine, "format:") {
			format = splitAssFields(strings.TrimPrefix(trimmed, "Format:"))
			continue
		}

		var dialogueBody string
		// Dialogue: 大小写不敏感
		if idx := strings.Index(lowerLine, "dialogue:"); idx == 0 {
			dialogueBody = trimmed[idx+len("dialogue:"):]
		} else {
			continue
		}
		if len(format) == 0 {
			continue
		}

		values := splitAssDialogue(dialogueBody, format)
		startIndex, endIndex, textIndex := assFieldIndexes(format)
		if startIndex < 0 || endIndex < 0 || textIndex < 0 {
			return nil, fmt.Errorf("ass event format missing start/end/text")
		}
		if startIndex >= len(values) || endIndex >= len(values) || textIndex >= len(values) {
			continue
		}

		chinese, english := splitBilingualText(values[textIndex])
		if chinese == "" && english == "" {
			continue
		}

		cues = append(cues, BilingualCue{
			Start:   strings.TrimSpace(values[startIndex]),
			End:     strings.TrimSpace(values[endIndex]),
			Chinese: chinese,
			English: english,
		})
	}

	if len(cues) == 0 {
		return nil, fmt.Errorf("no dialogue parsed from ass")
	}

	return cues, nil
}

func splitAssFields(value string) []string {

	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return parts
}

// splitAssDialogue 按 format 字段数拆分，最后一个字段吃下剩余内容（文本里可能有逗号）
func splitAssDialogue(body string, format []string) []string {

	body = strings.TrimPrefix(strings.TrimSpace(body), " ")
	values := make([]string, 0, len(format))
	rest := body

	for i := 0; i < len(format)-1; i++ {
		idx := strings.Index(rest, ",")
		if idx == -1 {
			values = append(values, rest)
			rest = ""
			continue
		}
		values = append(values, rest[:idx])
		rest = rest[idx+1:]
	}
	values = append(values, rest)

	return values
}

func assFieldIndexes(format []string) (startIndex, endIndex, textIndex int) {

	startIndex, endIndex, textIndex = -1, -1, -1
	for i, field := range format {
		switch strings.ToLower(field) {
		case "start":
			startIndex = i
		case "end":
			endIndex = i
		case "text":
			textIndex = i
		}
	}

	return startIndex, endIndex, textIndex
}

// splitBilingualText 去掉样式标签后按硬换行拆成中文与英文，中文在上
func splitBilingualText(text string) (chinese, english string) {

	cleaned := assFormatTagRegexp.ReplaceAllString(text, "")
	parts := strings.Split(cleaned, `\N`)

	if len(parts) == 1 {
		return strings.TrimSpace(parts[0]), ""
	}

	chinese = strings.TrimSpace(parts[0])
	english = strings.TrimSpace(strings.Join(parts[1:], " "))

	return chinese, english
}
