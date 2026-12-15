package settings

import (
	"github.com/comozen/SubHUB/pkg/local_http_proxy_server"
	subFormatterCommon "github.com/comozen/SubHUB/pkg/sub_formatter/common"
)

type AdvancedSettings struct {
	ProxySettings    *ProxySettings  `json:"proxy_settings"`
	TmdbApiSettings  TmdbApiSettings `json:"tmdb_api_settings"`
	SubNameFormatter int             `json:"sub_name_formatter"` // 字幕命名格式：0 常规（AAA.zh.ass），1 Emby（AAA.chinese(简英,subhd).ass），2 与视频同名；超出范围按常规处理
	CustomVideoExts  []string        `json:"custom_video_exts"`  // 自定义视频扩展名，是在原有基础上新增。
	FixTimeLine      bool            `json:"fix_time_line"`      // 开启校正字幕时间轴，默认 false
	// SubtitleSearchSites 字幕搜索站点地址模板，关键词用 %s 占位，为空则不提供搜索入口
	SubtitleSearchSites []string `json:"subtitle_search_sites"`
}

func NewAdvancedSettings() *AdvancedSettings {
	return &AdvancedSettings{
		ProxySettings:       NewProxySettings(false, "http", local_http_proxy_server.LocalHttpProxyPort, "127.0.0.1", "10809", "", ""),
		TmdbApiSettings:     *NewTmdbApiSettings(false, "", false),
		SubNameFormatter:    int(subFormatterCommon.Normal),
		CustomVideoExts:     make([]string, 0),
		SubtitleSearchSites: make([]string, 0),
	}
}

func (a *AdvancedSettings) ensureDefaults() {
	defaults := NewAdvancedSettings()

	if a.ProxySettings == nil {
		a.ProxySettings = defaults.ProxySettings
	}
	if a.CustomVideoExts == nil {
		a.CustomVideoExts = defaults.CustomVideoExts
	}
	if a.SubtitleSearchSites == nil {
		a.SubtitleSearchSites = defaults.SubtitleSearchSites
	}
	if a.SubNameFormatter < int(subFormatterCommon.Normal) || a.SubNameFormatter > int(subFormatterCommon.SameAsVideoName) {
		a.SubNameFormatter = int(subFormatterCommon.Normal)
	}
}
