package backend

type SeasonInfo struct {
	Name          string         `json:"name"`
	RootDirPath   string         `json:"root_dir_path"`
	DirRootUrl    string         `json:"dir_root_url"`
	OneVideoInfos []OneVideoInfo `json:"one_video_info"`
	SubFlags      *CardSubFlags  `json:"sub_flags,omitempty"`
}

type OneVideoInfo struct {
	Name                     string            `json:"name"`
	VideoFPath               string            `json:"video_f_path"`
	VideoUrl                 string            `json:"video_url"`
	Season                   int               `json:"season"`
	Episode                  int               `json:"episode"`
	SubFPathList             []string          `json:"sub_f_path_list"`
	SubUrlList               []string          `json:"sub_url_list"`
	MediaServerInsideVideoID string            `json:"media_server_inside_video_id"`
	EmbeddedSubs             []EmbeddedSubInfo `json:"embedded_subs"`
	HasExternalChinese       bool              `json:"has_external_chinese"`
	HasEmbeddedChinese       bool              `json:"has_embedded_chinese"`
	HasDanmaku               bool              `json:"has_danmaku"`
	HasExternalSub           bool              `json:"has_external_sub"`
	HasEmbeddedSub           bool              `json:"has_embedded_sub"`
}

type SeasonInfoV2 struct {
	Name             string   `json:"name"`
	MainRootDirFPath string   `json:"main_root_dir_f_path"`  // x:\连续剧
	RootDirPath      string   `json:"root_dir_path"`         // x:\连续剧\绝命毒师
	SortTime         int64    `json:"sort_time"`             // 排序键：最近新增季目录时记下的时间，之后不再刷新
	SeasonDirs       []string `json:"season_dirs,omitempty"` // 上次扫描时已记过键的季目录名，用来识别新增季
	// 列表接口只读缓存下发，缓存未命中时不下发，前端据此回退到单卡接口
	PosterUrl      *string       `json:"poster_url,omitempty"`       // 空串表示确认没有海报
	PosterThumbUrl *string       `json:"poster_thumb_url,omitempty"` // 卡片封面用的缩略图
	SubFlags       *CardSubFlags `json:"sub_flags,omitempty"`
}
