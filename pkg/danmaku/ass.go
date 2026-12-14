package danmaku

import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"unicode"
)

// ASSConverter 移植自 danmuplus Core/Danmaku2Ass，Sync 布局算法。
type ASSConverter struct {
	PlayResX    int
	PlayResY    int
	FontName    string
	FontSize    int
	ScrollSpeed int // 基准滚动秒数（插件 8 + TuneDuration）
	LineCount   int // 0 = 自动 PlayResY/FontSize
	Opacity     float64
}

func NewASSConverter() *ASSConverter {
	return &ASSConverter{
		PlayResX: 1920, PlayResY: 1080,
		FontName: "黑体", FontSize: 60,
		ScrollSpeed: 8,
		LineCount:   0,
		Opacity:     1.0,
	}
}

func (c *ASSConverter) lineCount() int {
	if c.LineCount > 0 {
		return c.LineCount
	}
	return c.PlayResY / c.FontSize
}

// displayLength: CJK=2, ASCII=1（与插件 Encoding.Default 在 GBK 下的行为一致）
func displayLength(s string) int {
	n := 0
	for _, r := range s {
		if r > 127 || unicode.Is(unicode.Han, r) {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// stayedDuration 顶/底停留时长，与上游 Display.SetDuration 一致：
// base = 3 + TuneDuration(=speed-8)，按字符数(显示长度/2)加 1/2/3。
func stayedDuration(content string, scrollSec int) float64 {
	base := 3 + (scrollSec - 8)
	if base < 0 {
		base = 0
	}
	charCount := displayLength(content) / 2
	switch {
	case charCount < 6:
		return float64(base + 1)
	case charCount < 12:
		return float64(base + 2)
	default:
		return float64(base + 3)
	}
}

type assEvent struct {
	Start float64
	End   float64
	Text  string
}

// Convert 生成 ASS 字幕。碰撞检测与插件 Collision.Detect 同逻辑：
// scroll 的 Leave = Start + Width/Speed（完全进入屏幕的时间），
// 所有行都忙时丢弃该条（DropOffset=0）。
func (c *ASSConverter) Convert(items []DanmakuItem) ([]byte, error) {
	sorted := make([]DanmakuItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Progress < sorted[j].Progress })

	lc := c.lineCount()
	scrollLeaves := make([]float64, lc)
	stayedLeaves := make([]float64, lc) // top 和 bottom 共用（插件同款）

	scrollSec := c.ScrollSpeed
	if scrollSec < 1 {
		scrollSec = 1 // 上游 baseDuration<=0 回退 1，避免除零
	}
	fontSize := c.FontSize
	if fontSize < 25 {
		fontSize = 25 // 上游 min 25
	}
	speed := float64(c.PlayResX) / float64(scrollSec) // px/s
	fs := float64(fontSize)
	px := float64(c.PlayResX)
	py := float64(c.PlayResY)

	var events []assEvent
	for _, item := range sorted {
		if item.Mode >= 7 && item.Mode <= 15 {
			continue
		}
		start := float64(item.Progress) / 1000.0
		text := assEscape(item.Content)
		dl := displayLength(item.Content)
		width := fs * float64(dl)

		switch {
		case item.Mode == 1 || item.Mode == 2 || item.Mode == 3 || item.Mode == 6:
			// Scroll: Sync 模式，所有弹幕同速
			duration := (px + width) / speed
			leave := start + width/speed
			line, offset := detect(scrollLeaves, start, lc)
			if offset > 0 {
				continue // DropOffset=0：满了就丢
			}
			scrollLeaves[line] = math.Ceil(leave)
			y := (float64(line) + 1) * fs
			if y < fs {
				y = fs
			}
			x1 := px + math.Floor(width/2)
			x2 := -math.Floor(width / 2)
			move := fmt.Sprintf("{\\move(%.0f,%.0f,%.0f,%.0f)}", x1, y, x2, y)
			events = append(events, assEvent{Start: start, End: start + duration, Text: move + text})

		case item.Mode == 5: // Top
			duration := stayedDuration(item.Content, scrollSec)
			leave := start + duration
			line, offset := detect(stayedLeaves, start, lc)
			if offset > 0 {
				continue
			}
			stayedLeaves[line] = math.Ceil(leave)
			y := float64(line) * fs
			pos := fmt.Sprintf("{\\pos(%.0f,%.0f)}", px/2, y)
			events = append(events, assEvent{Start: start, End: leave, Text: pos + text})

		case item.Mode == 4: // Bottom
			duration := stayedDuration(item.Content, scrollSec)
			leave := start + duration
			line, offset := detect(stayedLeaves, start, lc)
			if offset > 0 {
				continue
			}
			stayedLeaves[line] = math.Ceil(leave)
			height := fs // 单行
			y := py - float64(line)*fs - height
			pos := fmt.Sprintf("{\\pos(%.0f,%.0f)}", px/2, y)
			events = append(events, assEvent{Start: start, End: leave, Text: pos + text})
		}
	}
	return c.renderASS(events)
}

// detect 与插件 Collision.Detect 一致：找第一个 beyond>=0 的行；
// 全忙时返回最 soon 的行和正偏移（调用方据此丢弃）。
func detect(leaves []float64, start float64, lc int) (int, float64) {
	bestLine, bestBeyond := 0, math.Inf(-1)
	for i := 0; i < lc; i++ {
		beyond := start - leaves[i]
		if beyond >= 0 {
			return i, 0
		}
		if beyond > bestBeyond {
			bestBeyond = beyond
			bestLine = i
		}
	}
	return bestLine, -bestBeyond
}

func (c *ASSConverter) renderASS(events []assEvent) ([]byte, error) {
	op := c.Opacity
	if op <= 0 || op > 1 {
		op = 1
	}
	// 上游 FontColor：alpha=(1-透明度)*255，作用于主/次色
	fontColor := fmt.Sprintf("&H%02XFFFFFF", int((1-op)*255))
	fontSize := c.FontSize
	if fontSize < 25 {
		fontSize = 25
	}
	var buf bytes.Buffer
	buf.WriteString("[Script Info]\n")
	buf.WriteString(fmt.Sprintf("Title: danmaku\nScriptType: v4.00+\nCollisions: Normal\nPlayResX: %d\nPlayResY: %d\n", c.PlayResX, c.PlayResY))
	buf.WriteString("Timer: 10.0000\nWrapStyle: 2\nScaledBorderAndShadow: no\n\n")
	buf.WriteString("[V4+ Styles]\n")
	buf.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	buf.WriteString(fmt.Sprintf("Style: Default,%s,54,%s,%s,&H00000000,&H00000000,0,0,0,0,100,100,0.00,0.00,1,2.00,0.00,2,30,30,120,0\n", c.FontName, fontColor, fontColor))
	buf.WriteString(fmt.Sprintf("Style: Alternate,%s,36,%s,%s,&H00000000,&H00000000,0,0,0,0,100,100,0.00,0.00,1,2.00,0.00,2,30,30,84,0\n", c.FontName, fontColor, fontColor))
	buf.WriteString(fmt.Sprintf("Style: Danmaku,%s,%d,%s,%s,&H00000000,&H00000000,0,0,0,0,100,100,0.00,0.00,1,1.00,0.00,2,30,30,30,0\n", c.FontName, fontSize, fontColor, fontColor))
	buf.WriteString("\n[Events]\n")
	buf.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	for _, ev := range events {
		buf.WriteString(fmt.Sprintf("Dialogue: 0,%s,%s,Danmaku,,0000,0000,0000,,%s\n",
			formatASSTime(ev.Start), formatASSTime(ev.End), ev.Text))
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