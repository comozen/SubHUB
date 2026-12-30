package backend

// EmbeddedSubInfo 视频内置的字幕轨，位图轨带只读标记
type EmbeddedSubInfo struct {
	Index         int      `json:"index"`
	Codec         string   `json:"codec"`
	Language      string   `json:"language"`
	LanguageName  string   `json:"language_name"`
	Title         string   `json:"title"`
	TitleVariants []string `json:"title_variants"`
	DisplayName   string   `json:"display_name"`
	IsDefault     bool     `json:"is_default"`
	IsForced      bool     `json:"is_forced"`
	ReadOnly      bool     `json:"read_only"`
}
