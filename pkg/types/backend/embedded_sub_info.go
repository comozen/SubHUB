package backend

// EmbeddedSubInfo 视频内置的文本型字幕轨
type EmbeddedSubInfo struct {
	Index        int    `json:"index"`
	Codec        string `json:"codec"`
	Language     string `json:"language"`
	LanguageName string `json:"language_name"`
	Title        string `json:"title"`
	IsDefault    bool   `json:"is_default"`
	IsForced     bool   `json:"is_forced"`
}
