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

type AssSettings struct {
	Font      string  `json:"font"`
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
			Font: "黑体", FontSize: 60, LineCount: 15, Speed: 8, Opacity: 1.0,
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
	if d.ASS.Font == "" { d.ASS.Font = def.Font }
	if d.ASS.FontSize <= 0 { d.ASS.FontSize = def.FontSize }
	if d.ASS.LineCount <= 0 { d.ASS.LineCount = def.LineCount }
	if d.ASS.Speed <= 0 { d.ASS.Speed = def.Speed }
	if d.ASS.Opacity <= 0 { d.ASS.Opacity = def.Opacity }
}