package backend

type MovieInfo struct {
	Name                     string   `json:"name"`
	DirRootUrl               string   `json:"dir_root_url"`
	VideoFPath               string   `json:"video_f_path"`
	VideoUrl                 string   `json:"video_url"`
	MediaServerInsideVideoID string   `json:"media_server_inside_video_id"`
	SubFPathList             []string `json:"sub_f_path_list"`
	SubUrlList               []string `json:"sub_url_list"`
}

type MovieInfoV2 struct {
	Name             string `json:"name"`
	MainRootDirFPath string `json:"main_root_dir_f_path"` // x:\电影
	VideoFPath       string `json:"video_f_path"`         // x:\电影\壮志凌云\壮志凌云.mp4
	SortTime         int64  `json:"sort_time"`            // 排序键：首次入库时记下的目录时间，之后不再刷新
	// 列表接口只读缓存下发，缓存未命中时这两个字段不下发，前端据此回退到单卡接口
	PosterUrl      *string       `json:"poster_url,omitempty"`       // 空串表示确认没有海报
	PosterThumbUrl *string       `json:"poster_thumb_url,omitempty"` // 卡片封面用的缩略图
	SubFlags       *CardSubFlags `json:"sub_flags,omitempty"`
}

// CardSubFlags 卡片胶囊和字幕筛选用的字幕状态，判定口径与 MovieSubsInfo 一致
type CardSubFlags struct {
	HasExternalChinese     bool `json:"has_external_chinese"`
	HasEmbeddedChinese     bool `json:"has_embedded_chinese"`
	HasDanmaku             bool `json:"has_danmaku"`
	HasExternalSub         bool `json:"has_external_sub"` // 存在非弹幕的外挂字幕
	HasEmbeddedSub         bool `json:"has_embedded_sub"` // 存在任意语言的内封文本字幕
	DanmakuMissing         bool `json:"danmaku_missing"`
	ExternalChineseMissing bool `json:"external_chinese_missing"`
	EmbeddedChineseMissing bool `json:"embedded_chinese_missing"`
}

type MovieSubsInfo struct {
	SubUrlList         []string          `json:"sub_url_list"`
	SubFPathList       []string          `json:"sub_f_path_list"`
	VideoUrl           string            `json:"video_url"`
	EmbeddedSubs       []EmbeddedSubInfo `json:"embedded_subs"`
	HasExternalChinese bool              `json:"has_external_chinese"`
	HasEmbeddedChinese bool              `json:"has_embedded_chinese"`
	HasDanmaku         bool              `json:"has_danmaku"`
}
