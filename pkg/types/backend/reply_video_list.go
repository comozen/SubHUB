package backend

type ReplyMainList struct {
	MovieInfos  []MovieInfoV2  `json:"movie_infos_v2"`
	SeasonInfos []SeasonInfoV2 `json:"season_infos_v2"`
	// 卡片缓存（海报 + 字幕标记）还在后台预热。为 true 时前端不做逐卡回退请求，等重拉列表即可
	CardCacheWarming bool `json:"card_cache_warming"`
}
