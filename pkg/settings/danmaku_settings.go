package settings

// DanmakuSettings 弹幕搜索与下载配置
type DanmakuSettings struct {
	Enabled bool             `json:"enabled"`
	Sources []DanmakuSource  `json:"sources"`
	ASS     AssSettings      `json:"ass"`
	MinScore float64         `json:"min_score"`
}

type DanmakuSource struct {
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
}

// AssSettings 弹幕 ASS 样式参数。字体固定黑体不开放；字号/透明度/行数/速度开放。
// 行数 0 表示全屏（与上游 LineCount=0 回退 屏高/字号 一致），默认 5 行。
type AssSettings struct {
	FontSize  int     `json:"font_size"`
	LineCount int     `json:"line_count"`
	Speed     int     `json:"speed"`
	Opacity   float64 `json:"text_opacity"`
}

func NewDanmakuSettings() *DanmakuSettings {
	return &DanmakuSettings{
		Enabled: false,
		Sources: []DanmakuSource{
			{Name: "腾讯", Enable: true},
			{Name: "哔哩哔哩", Enable: false},
			{Name: "优酷", Enable: false},
			{Name: "爱奇艺", Enable: false},
			{Name: "芒果TV", Enable: false},
		},
		ASS: AssSettings{
			FontSize: 60, LineCount: 5, Speed: 8, Opacity: 1.0,
		},
		MinScore: 0.90,
	}
}

func (d *DanmakuSettings) ensureDefaults() {
	if d == nil {
		return
	}
	if d.Sources == nil {
		d.Sources = NewDanmakuSettings().Sources
	}
	if d.MinScore <= 0 {
		d.MinScore = 0.90
	}
	def := NewDanmakuSettings().ASS
	if d.ASS.FontSize <= 0 {
		d.ASS.FontSize = def.FontSize
	} else if d.ASS.FontSize < 25 {
		d.ASS.FontSize = 25 // 上游 min 25
	}
	if d.ASS.LineCount < 0 {
		d.ASS.LineCount = def.LineCount
	}
	if d.ASS.Speed <= 0 {
		d.ASS.Speed = def.Speed
	}
	if d.ASS.Opacity <= 0 || d.ASS.Opacity > 1 {
		d.ASS.Opacity = def.Opacity
	}
}