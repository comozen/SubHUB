package danmaku

import (
	"bytes"
	"fmt"
	"sort"
)

type ASSConverter struct {
	PlayResX    int
	PlayResY    int
	FontName    string
	FontSize    int
	ScrollSpeed int
	TopDuration int
	BotDuration int
	LineCount   int
}

func NewASSConverter() *ASSConverter {
	return &ASSConverter{
		PlayResX: 1920, PlayResY: 1080,
		FontName: "黑体", FontSize: 60,
		ScrollSpeed: 8, TopDuration: 4, BotDuration: 4,
		LineCount: 15,
	}
}

type assEvent struct {
	Start float64
	End   float64
	Text  string
	Style string
}

type slot struct {
	endTime float64
}

func (c *ASSConverter) Convert(items []DanmakuItem) ([]byte, error) {
	sorted := make([]DanmakuItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Progress < sorted[j].Progress })

	scrollSlots := make([]slot, c.LineCount)
	topSlots := make([]slot, c.LineCount)
	botSlots := make([]slot, c.LineCount)

	var events []assEvent
	lineH := float64(c.FontSize) * 1.2
	fs := float64(c.FontSize)
	px := float64(c.PlayResX)
	py := float64(c.PlayResY)

	for _, item := range sorted {
		if item.Mode >= 7 && item.Mode <= 15 {
			continue
		}
		start := float64(item.Progress) / 1000.0
		text := assEscape(item.Content)

		switch {
		case item.Mode == 1 || item.Mode == 2 || item.Mode == 3 || item.Mode == 6:
			end := start + float64(c.ScrollSpeed)
			idx := findFreeSlot(scrollSlots, start, end, c.LineCount)
			y := float64(idx)*lineH + fs/2.0
			tw := float64(len(item.Content))*fs*0.55 + 10
			move := fmt.Sprintf("{\\move(%.0f,%.0f,%.0f,%.0f)}", px, y, -tw, y)
			events = append(events, assEvent{Start: start, End: end, Text: move + text, Style: "Danmaku"})

		case item.Mode == 4:
			end := start + float64(c.BotDuration)
			idx := findFreeSlot(botSlots, start, end, c.LineCount)
			y := py - (float64(idx)+1)*lineH - fs/2.0
			pos := fmt.Sprintf("{\\pos(%.0f,%.0f)}", px/2.0, y)
			events = append(events, assEvent{Start: start, End: end, Text: pos + text, Style: "Danmaku"})

		case item.Mode == 5:
			end := start + float64(c.TopDuration)
			idx := findFreeSlot(topSlots, start, end, c.LineCount)
			y := float64(idx)*lineH + fs/2.0
			pos := fmt.Sprintf("{\\pos(%.0f,%.0f)}", px/2.0, y)
			events = append(events, assEvent{Start: start, End: end, Text: pos + text, Style: "Danmaku"})
		}
	}
	return c.renderASS(events)
}

func findFreeSlot(slots []slot, start, end float64, max int) int {
	for i := 0; i < max && i < len(slots); i++ {
		if slots[i].endTime == 0 || slots[i].endTime <= start {
			slots[i] = slot{endTime: end}
			return i
		}
	}
	return 0
}

func (c *ASSConverter) renderASS(events []assEvent) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("[Script Info]\n")
	buf.WriteString(fmt.Sprintf("Title: danmaku\nScriptType: v4.00+\nPlayResX: %d\nPlayResY: %d\n", c.PlayResX, c.PlayResY))
	buf.WriteString("WrapStyle: 2\nScaledBorderAndShadow: yes\nYCbCr Matrix: TV.709\nTimer: 100.0000\n\n")
	buf.WriteString("[V4+ Styles]\n")
	buf.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	tpl := fmt.Sprintf("Style: %%s,%s,%d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,2,0,7,10,10,10,1\n", c.FontName, c.FontSize)
	buf.WriteString(fmt.Sprintf(tpl, "Default"))
	buf.WriteString(fmt.Sprintf(tpl, "Alternate"))
	buf.WriteString(fmt.Sprintf(tpl, "Danmaku"))
	buf.WriteString("\n[Events]\n")
	buf.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	for _, ev := range events {
		buf.WriteString(fmt.Sprintf("Dialogue: 0,%s,%s,%s,,0000,0000,0000,,%s\n",
			formatASSTime(ev.Start), formatASSTime(ev.End), ev.Style, ev.Text))
	}
	return buf.Bytes(), nil
}

func formatASSTime(sec float64) string {
	h := int(sec) / 3600
	m := (int(sec) % 3600) / 60
	s := int(sec) % 60
	cs := int((sec - float64(int(sec))) * 100)
	return fmt.Sprintf("%d:%02d:%02d.%02d", h, m, s, cs)
}

func assEscape(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '{':
			b.WriteString("\\{")
		case '}':
			b.WriteString("\\}")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\N")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}