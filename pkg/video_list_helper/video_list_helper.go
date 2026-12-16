package video_list_helper

import (
	"path/filepath"
	"sync"

	"github.com/comozen/SubHUB/pkg/search"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_helper"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"

	seriesHelper "github.com/comozen/SubHUB/pkg/logic/series_helper"
	"github.com/sirupsen/logrus"
)

type VideoListHelper struct {
	log              *logrus.Logger    // 日志实例
	subInfoCache     *SubInfoCache     // 字幕信息落盘缓存
	posterCache      *PosterCache      // 海报路径内存缓存
	posterThumbCache *PosterThumbCache // 海报缩略图落盘缓存
}

func NewVideoListHelper(log *logrus.Logger) *VideoListHelper {
	return &VideoListHelper{
		log:              log,
		subInfoCache:     NewSubInfoCache(log),
		posterCache:      NewPosterCache(),
		posterThumbCache: NewPosterThumbCache(log),
	}
}

// NewVideoListHelperWithCacheFolder 指定字幕信息缓存目录，测试用
func NewVideoListHelperWithCacheFolder(log *logrus.Logger, cacheFolder string) *VideoListHelper {
	return &VideoListHelper{
		log:              log,
		subInfoCache:     newSubInfoCacheAt(log, cacheFolder),
		posterCache:      NewPosterCache(),
		posterThumbCache: newPosterThumbCacheAt(log, filepath.Join(cacheFolder, posterThumbFolderName)),
	}
}

// RefreshMainList 获取到电影、连续剧一级目录信息，不包含 Season 及其以下信息
// 只给出 Movie 的FullPath，Series 的 RootDirPath
func (v *VideoListHelper) RefreshMainList() (*backend2.NormalScanVideoResult, error) {

	defer func() {
		v.log.Infoln("ScanNormalMovieAndSeries End")
	}()
	v.log.Infoln("ScanNormalMovieAndSeries Start...")

	// ------------------------------------------------------------------------------
	// 由于需要进行视频信息的缓存，用于后续的逻辑，那么本地视频的扫描默认都会进行
	normalScanResult := backend2.NormalScanVideoResult{}
	// 直接由本程序自己去扫描视频视频有哪些
	// 全扫描
	wg := sync.WaitGroup{}
	var errMovie, errSeries error
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()
		// --------------------------------------------------
		// 电影
		normalScanResult.MoviesDirMap, errMovie = search.MatchedVideoFileFromDirs(v.log, settings.Get().CommonSettings.MoviePaths)
	}()
	wg.Add(1)
	go func() {

		defer func() {
			wg.Done()
		}()
		// --------------------------------------------------
		// 连续剧
		// 遍历连续剧总目录下的第一层目录
		normalScanResult.SeriesDirMap, errSeries = seriesHelper.GetSeriesListFromDirs(v.log, settings.Get().CommonSettings.SeriesPaths)
		// ------------------------------------------------------------------------------
		// 输出调试信息，有那些连续剧文件夹名称
		if normalScanResult.SeriesDirMap == nil {
			return
		}
		normalScanResult.SeriesDirMap.Each(func(key interface{}, value interface{}) {
			for i, s := range value.([]string) {
				v.log.Debugln("GetSeriesList", i, s)
			}
		})
	}()
	wg.Wait()
	if errMovie != nil {
		return nil, errMovie
	}
	if errSeries != nil {
		return nil, errSeries
	}

	return &normalScanResult, nil
}

// GetMovieSubCache 命中则直接返回字幕文件列表和内封字幕轨，免去扫盘和 ffprobe
func (v *VideoListHelper) GetMovieSubCache(videoFPath string) (MovieSubCacheEntry, bool) {
	return v.subInfoCache.GetMovie(videoFPath)
}

func (v *VideoListHelper) PutMovieSubCache(videoFPath string, entry MovieSubCacheEntry) {
	v.subInfoCache.PutMovie(videoFPath, entry)
}

func (v *VideoListHelper) GetSeriesSubCache(rootDirPath string) (*backend2.SeasonInfo, bool) {
	return v.subInfoCache.GetSeries(rootDirPath)
}

func (v *VideoListHelper) PutSeriesSubCache(rootDirPath string, seasonInfo *backend2.SeasonInfo) {
	v.subInfoCache.PutSeries(rootDirPath, seasonInfo)
}

// ClearSubInfoCache 手动刷新媒体库时调用，下次打开媒体库重新扫盘和 ffprobe
func (v *VideoListHelper) ClearSubInfoCache() {
	v.subInfoCache.Clear()
}

// ClearPosterCache 刷新媒体库时调用，海报文件可能已经变化
func (v *VideoListHelper) ClearPosterCache() {
	v.posterCache.Clear()
}

// GetPosterThumbFPath 返回海报缩略图的物理路径，缓存里没有就现生成
func (v *VideoListHelper) GetPosterThumbFPath(posterFPath string) (string, error) {
	return v.posterThumbCache.ThumbFPath(posterFPath)
}

// PrunePosterThumbs 清掉超龄的缩略图缓存文件
func (v *VideoListHelper) PrunePosterThumbs() {
	v.posterThumbCache.Prune()
}

// DeleteMovieSubCache 视频从媒体库消失时清掉它的缓存条目
func (v *VideoListHelper) DeleteMovieSubCache(videoFPath string) {
	v.subInfoCache.DeleteMovie(videoFPath)
}

// DeleteSeriesSubCache 剧集根目录从媒体库消失时清掉它的缓存条目
func (v *VideoListHelper) DeleteSeriesSubCache(rootDirPath string) {
	v.subInfoCache.DeleteSeries(rootDirPath)
}

// RefreshOneVideoSubs 字幕文件增删后只更新这一个视频的缓存条目；
// 只重扫目录拿文件列表，不重新 ffprobe（内封字幕轨不随字幕文件变化）
func (v *VideoListHelper) RefreshOneVideoSubs(videoFPath string) {

	subFPathList, err := sub_helper.SearchMatchedSubFileByOneVideo(v.log, videoFPath)
	if err != nil {
		v.log.Errorln("RefreshOneVideoSubs.SearchMatchedSubFileByOneVideo", videoFPath, err)
		return
	}

	v.subInfoCache.UpdateVideoSubFPaths(videoFPath, subFPathList)
}
