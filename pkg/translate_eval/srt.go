package translate_eval

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Cue 一条字幕，保留原始时间轴用于结构校验
type Cue struct {
	Index int    `json:"index"`
	Start string `json:"start"`
	End   string `json:"end"`
	Text  string `json:"text"`
}

var timeLineRegexp = regexp.MustCompile(`^\s*(\d{1,2}:\d{2}:\d{2}[,.]\d{1,3})\s*-->\s*(\d{1,2}:\d{2}:\d{2}[,.]\d{1,3})`)

var srtTimeMsRe = regexp.MustCompile(`^(\d{1,2}):(\d{2}):(\d{2})[,.](\d{1,3})$`)

// SrtTimeToMs 把 "HH:MM:SS,mmm" 解析为毫秒，格式不符返回 false。
func SrtTimeToMs(value string) (int64, bool) {
	m := srtTimeMsRe.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	msStr := m[4]
	for len(msStr) < 3 {
		msStr += "0"
	}
	ms, _ := strconv.Atoi(msStr)
	return int64(h)*3600000 + int64(mi)*60000 + int64(s)*1000 + int64(ms), true
}

// ParseSrt 解析 SRT，只取序号、时间轴与文本，不做任何清洗
func ParseSrt(content string) ([]Cue, error) {

	blocks := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n\n")
	cues := make([]Cue, 0, len(blocks))

	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}

		timeLineIndex := -1
		for i, line := range lines {
			if timeLineRegexp.MatchString(line) {
				timeLineIndex = i
				break
			}
		}
		if timeLineIndex == -1 {
			continue
		}

		matched := timeLineRegexp.FindStringSubmatch(lines[timeLineIndex])
		index := len(cues) + 1
		if timeLineIndex > 0 {
			if parsed, err := strconv.Atoi(strings.TrimSpace(lines[0])); err == nil {
				index = parsed
			}
		}

		cues = append(cues, Cue{
			Index: index,
			Start: matched[1],
			End:   matched[2],
			Text:  strings.Join(lines[timeLineIndex+1:], "\n"),
		})
	}

	if len(cues) == 0 {
		return nil, fmt.Errorf("no cue parsed")
	}

	return cues, nil
}

// ToSrt 序列化为 SRT，时间轴原样写回
func ToSrt(cues []Cue) string {

	builder := strings.Builder{}
	for i, cue := range cues {
		if i > 0 {
			builder.WriteString("\n")
		}
		builder.WriteString(strconv.Itoa(cue.Index))
		builder.WriteString("\n")
		builder.WriteString(cue.Start)
		builder.WriteString(" --> ")
		builder.WriteString(cue.End)
		builder.WriteString("\n")
		builder.WriteString(cue.Text)
		builder.WriteString("\n")
	}

	// 末尾标记，SRT 解析器会把它当无时间轴的块跳过
	builder.WriteString("\n; " + subHubMarker + "\n")

	return builder.String()
}
