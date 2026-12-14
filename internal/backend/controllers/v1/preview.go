package v1

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Tnze/go.num/v2/zh"
	"github.com/comozen/SubHUB/pkg/mix_media_info"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/jinzhu/now"
	PTN "github.com/middelink/go-parse-torrent-name"

	"github.com/comozen/SubHUB/pkg/decode"

	"github.com/comozen/SubHUB/pkg"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) PreviewSearchOtherWeb(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "PreviewSearchOtherWeb", err)
	}()

	searchOtherWeb := SearchOtherWebReq{}
	err = c.ShouldBindJSON(&searchOtherWeb)
	if err != nil {
		return
	}

	if pkg.IsFile(searchOtherWeb.VideoFPath) == false {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "video file not found"})
		return
	}

	mixMediaInfo, err := mix_media_info.GetMixMediaInfo(cb.fileDownloader.MediaInfoDealers,
		searchOtherWeb.VideoFPath, searchOtherWeb.IsMovie)
	if err != nil {
		// TMDB 未配置时用 PTN 解析文件名生成关键词，不阻断搜索
		searchOtherWebReply := SearchOtherWebReply{}
		searchOtherWebReply.SearchUrls = make([]string, 0)
		for _, site := range settings.Get().AdvancedSettings.SubtitleSearchSites {
			if site != "" {
				searchOtherWebReply.SearchUrls = append(searchOtherWebReply.SearchUrls, site)
			}
		}
		ptn, ptnErr := decode.GetVideoInfoFromFileName(filepath.Base(searchOtherWeb.VideoFPath))
		if ptnErr == nil && ptn.Title != "" {
			searchOtherWebReply.KeyWords = []string{ptn.Title}
		} else {
			base := filepath.Base(searchOtherWeb.VideoFPath)
			base = strings.TrimSuffix(base, filepath.Ext(base))
			searchOtherWebReply.KeyWords = []string{base}
		}
		err = nil // 已正常回复，清掉 err 避免 defer 的 ErrorProcess 再写一遍响应
		c.JSON(http.StatusOK, searchOtherWebReply)
		return
	}

	// 搜索网站的地址模板，关键词用 %s 占位，由用户在设置中自行填写
	searchOtherWebReply := SearchOtherWebReply{}
	searchOtherWebReply.SearchUrls = make([]string, 0)
	for _, site := range settings.Get().AdvancedSettings.SubtitleSearchSites {
		if site == "" {
			continue
		}
		searchOtherWebReply.SearchUrls = append(searchOtherWebReply.SearchUrls, site)
	}

	year, err := now.Parse(mixMediaInfo.Year)
	if err != nil {
		return
	}
	strYear := fmt.Sprintf("%d", year.Year())
	// 返回多种关键词
	searchOtherWebReply.KeyWords = make([]string, 0)
	// imdb id
	searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.ImdbId)

	if searchOtherWeb.IsMovie == true {
		// 电影
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+" "+strYear)
		if mixMediaInfo.TitleCn != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+" "+strYear)
		}
		if mixMediaInfo.TitleCn != mixMediaInfo.OriginalTitle && mixMediaInfo.OriginalTitle != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+" "+strYear)
		}
	} else {
		// 剧集
		var ptn *PTN.TorrentInfo
		ptn, err = decode.GetVideoInfoFromFileName(searchOtherWeb.VideoFPath)
		if err != nil {
			return
		}
		seasonKeyWord0 := " 第" + zh.Uint64(ptn.Season).String() + "季"
		seasonKeyWord1 := fmt.Sprintf(" S%02d", ptn.Season)
		seasonKeyWord2 := " " + pkg.GetEpisodeKeyName(ptn.Season, ptn.Episode, true)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord0)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord1)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord2)
		if mixMediaInfo.TitleCn != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord0)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord1)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord2)
		}
		if mixMediaInfo.TitleCn != mixMediaInfo.OriginalTitle && mixMediaInfo.OriginalTitle != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord0)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord1)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord2)
		}
	}

	c.JSON(http.StatusOK, searchOtherWebReply)
}

type SearchOtherWebReq struct {
	VideoFPath string `json:"video_f_path"`
	IsMovie    bool   `json:"is_movie"`
}

type SearchOtherWebReply struct {
	KeyWords   []string `json:"key_words"`
	SearchUrls []string `json:"search_url"`
}
