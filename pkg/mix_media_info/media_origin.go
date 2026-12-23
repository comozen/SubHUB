package mix_media_info

import (
	"strings"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/decode"
	"github.com/comozen/SubHUB/pkg/media_info_dealers"
	"github.com/comozen/SubHUB/pkg/types"
)

// CacheOriginInfo 按电影视频或剧集根目录的 NFO 查询 TMDB 的 origin_country 与 original_language，
// 写入 media_infos 缓存。没有可用 ID 直接跳过，缓存里两个字段都已存在时也不重复查。
func CacheOriginInfo(dealers *media_info_dealers.Dealers, videoOrSeriesPath string, isMovie bool) error {

	var videoNfoInfo types.VideoNfoInfo
	var err error
	if isMovie {
		videoNfoInfo, err = decode.GetVideoNfoInfo4Movie(videoOrSeriesPath)
	} else {
		videoNfoInfo, err = decode.GetVideoNfoInfo4SeriesDir(videoOrSeriesPath)
	}
	if err != nil {
		return nil
	}

	tmdbID := strings.TrimSpace(videoNfoInfo.TmdbId)
	if tmdbID == "" {
		imdbID := strings.TrimSpace(videoNfoInfo.ImdbId)
		if imdbID == "" {
			return nil
		}
		tmdbID, err = dealers.FindTmdbIDByImdbID(imdbID, isMovie)
		if err != nil {
			return err
		}
	}

	var mediaInfos []models.MediaInfo
	if err = dao.GetDb().Limit(1).Where(&models.MediaInfo{TmdbId: tmdbID}).Find(&mediaInfos).Error; err != nil {
		return err
	}
	row := models.MediaInfo{TmdbId: tmdbID}
	if len(mediaInfos) > 0 {
		row = mediaInfos[0]
		if row.OriginalLanguage != "" && len(row.OriginCountry) > 0 {
			return nil
		}
	}

	originCountry, originalLanguage, err := dealers.GetOriginInfo(tmdbID, isMovie)
	if err != nil {
		return err
	}
	row.OriginalLanguage = originalLanguage
	row.OriginCountry = models.StringList(originCountry)
	return dao.GetDb().Save(&row).Error
}
