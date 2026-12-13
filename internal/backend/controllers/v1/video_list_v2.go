package v1

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg/search"

	mediaServerHelper "github.com/comozen/SubHUB/pkg/logic/media_server_helper"
	"github.com/comozen/SubHUB/pkg/settings"

	"github.com/comozen/SubHUB/pkg/ffmpeg_helper"
	"github.com/comozen/SubHUB/pkg/language"
	"github.com/comozen/SubHUB/pkg/sub_helper"
	"github.com/comozen/SubHUB/pkg/video_list_helper"

	"github.com/comozen/SubHUB/pkg/path_helper"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// RefreshMainList 重构后的视频列表，比如 x:\电影\壮志凌云\壮志凌云.mp4 或者是连续剧的 x:\连续剧\绝命毒师 根目录
func (cb *ControllerBase) RefreshMainList(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "RefreshMainList", err)
	}()

	if cb.videoScanAndRefreshHelperLocker.Lock() == false {
		// 已经在执行，跳过
		c.JSON(http.StatusOK, backend2.ReplyRefreshVideoList{
			Status: "running"})
		return
	}
	cb.videoScanAndRefreshHelperIsRunning = true

	go func() {

		startT := time.Now()
		cb.log.Infoln("------------------------------------")
		cb.log.Infoln("Video Scan Started By webui...")

		pathUrlMap := cb.GetPathUrlMap()
		cb.log.Infoln("---------------------------------")
		cb.log.Infoln("GetPathUrlMap")
		for s, s2 := range pathUrlMap {
			cb.log.Infoln("pathUrlMap", s, s2)
		}
		cb.log.Infoln("---------------------------------")

		defer func() {
			cb.videoScanAndRefreshHelperIsRunning = false
			cb.videoScanAndRefreshHelperLocker.Unlock()
			cb.log.Infoln("Video Scan Finished By webui, cost:", time.Since(startT).Minutes(), "min")
			cb.log.Infoln("------------------------------------")
		}()

		cb.videoScanAndRefreshHelperErrMessage = ""
		if err2 := cb.rebuildMediaIndex(); err2 != nil {
			cb.log.Errorln("RefreshMainList", err2)
			cb.videoScanAndRefreshHelperErrMessage = err2.Error()
		}
	}()

	c.JSON(http.StatusOK, backend2.ReplyRefreshVideoList{
		Status: "running"})
	return
}

// rebuildMediaIndex 重扫一级目录、写回主列表缓存，并重建媒体服务器 item id 缓存
func (cb *ControllerBase) rebuildMediaIndex() error {

	mainList, err := cb.videoListHelper.RefreshMainList()
	if err != nil {
		return err
	}
	if err = cb.downloader.SetMovieAndSeasonInfoV2(mainList); err != nil {
		return err
	}
	// 字幕信息缓存一并作废，下次打开媒体库重新扫盘和 ffprobe
	cb.videoListHelper.ClearSubInfoCache()

	msSettings := settings.Get().MediaServerSettings
	if msSettings != nil && msSettings.Enable == true {
		helper := mediaServerHelper.NewMediaServerHelper(cb.fileDownloader.MediaInfoDealers)
		if err = helper.RebuildItemIDCache(msSettings); err != nil {
			cb.log.Errorln("rebuildMediaIndex.RebuildItemIDCache", err)
		}
	}

	return nil
}

// VideoMainList 获取电影和连续剧的基础结构
func (cb *ControllerBase) VideoMainList(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "MoviePoster", err)
	}()
	outMovieInfos, outSeasonInfo, err := cb.downloader.GetMovieInfoAndSeasonInfoV2()
	if err != nil {
		cb.log.Errorln("GetMovieInfoAndSeasonInfoV2", err)
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyMainList{
		MovieInfos:  outMovieInfos,
		SeasonInfos: outSeasonInfo,
	})
}

// MoviePoster 获取电影海报
func (cb *ControllerBase) MoviePoster(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "MoviePoster", err)
	}()

	movieInfo := backend2.MovieInfoV2{}
	err = c.ShouldBindJSON(&movieInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), movieInfo.MainRootDirFPath)
	posterFPath := cb.videoListHelper.GetMoviePoster(movieInfo.VideoFPath)
	if found == false {
		cb.log.Warningln(fmt.Sprintf("MoviePoster.GetPathUrlMap can not find url for path %s", movieInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, movieInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url: posterUrl,
	})
}

// SeriesPoster 从一个连续剧的根目录中，获取连续剧的海报
func (cb *ControllerBase) SeriesPoster(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "SeriesPoster", err)
	}()

	seriesInfo := backend2.SeasonInfoV2{}
	err = c.ShouldBindJSON(&seriesInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), seriesInfo.MainRootDirFPath)
	posterFPath := cb.videoListHelper.GetSeriesPoster(seriesInfo.RootDirPath)
	if found == false {
		cb.log.Warningln(fmt.Sprintf("SeriesPoster.GetPathUrlMap can not find url for path %s", seriesInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, seriesInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url: posterUrl,
	})
}

// OneMovieSubs 由一部电影去搜索其当前目录下的对应字幕
func (cb *ControllerBase) OneMovieSubs(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "OneMovieSubs", err)
	}()

	movieInfo := backend2.MovieInfoV2{}
	err = c.ShouldBindJSON(&movieInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), movieInfo.MainRootDirFPath)

	// 命中缓存就不再扫盘和 ffprobe
	cacheEntry, hit := cb.videoListHelper.GetMovieSubCache(movieInfo.VideoFPath)
	if hit == false {
		var matchedSubs []string
		matchedSubs, err = sub_helper.SearchMatchedSubFileByOneVideo(cb.log, movieInfo.VideoFPath)
		if err != nil {
			cb.log.Errorln("OneMovieSubs.SearchMatchedSubFileByOneVideo", err)
			return
		}
		cacheEntry = video_list_helper.MovieSubCacheEntry{
			SubFPathList: matchedSubs,
			EmbeddedSubs: cb.probeEmbeddedSubs(movieInfo.VideoFPath),
		}
		cb.videoListHelper.PutMovieSubCache(movieInfo.VideoFPath, cacheEntry)
	}

	subFPathList := cacheEntry.SubFPathList
	hasExternalChinese, hasEmbeddedChinese, hasDanmaku := subtitleFlags(subFPathList, cacheEntry.EmbeddedSubs)
	movieSubsInfo := backend2.MovieSubsInfo{
		SubUrlList:         make([]string, 0),
		SubFPathList:       append(make([]string, 0), subFPathList...),
		EmbeddedSubs:       fillEmbeddedSubLanguages(cacheEntry.EmbeddedSubs),
		HasExternalChinese: hasExternalChinese,
		HasEmbeddedChinese: hasEmbeddedChinese,
		HasDanmaku:         hasDanmaku,
	}
	if found == false {
		cb.log.Warningln(fmt.Sprintf("OneMovieSubs.GetPathUrlMap can not find url for path %s", movieInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, movieSubsInfo)
		return
	}
	// 将匹配到的字幕文件转换为 URL
	for _, sub := range subFPathList {
		subUrl := path_helper.ChangePhysicalPathToSharePath(sub, movieInfo.MainRootDirFPath, desUrl)
		movieSubsInfo.SubUrlList = append(movieSubsInfo.SubUrlList, subUrl)
	}
	movieSubsInfo.VideoUrl = path_helper.ChangePhysicalPathToSharePath(movieInfo.VideoFPath, movieInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, movieSubsInfo)
}

func (cb *ControllerBase) OneSeriesSubs(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "OneSeriesSubs", err)
	}()

	seriesInfo := backend2.SeasonInfoV2{}
	err = c.ShouldBindJSON(&seriesInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), seriesInfo.MainRootDirFPath)

	// 命中缓存就不再遍历目录和 ffprobe
	seasonInfo, hit := cb.videoListHelper.GetSeriesSubCache(seriesInfo.RootDirPath)
	if hit == false {
		seasonInfo, err = search.SeriesAllEpsAndSubtitles(cb.log, seriesInfo.RootDirPath)
		if err != nil {
			cb.log.Errorln("OneSeriesSubs.SeriesAllEpsAndSubtitles", err)
			return
		}

		cb.fillSeriesEmbeddedSubs(seasonInfo)
		cb.videoListHelper.PutSeriesSubCache(seriesInfo.RootDirPath, seasonInfo)
	}

	for i := range seasonInfo.OneVideoInfos {
		videoInfo := &seasonInfo.OneVideoInfos[i]
		videoInfo.EmbeddedSubs = fillEmbeddedSubLanguages(videoInfo.EmbeddedSubs)
		videoInfo.HasExternalChinese, videoInfo.HasEmbeddedChinese, videoInfo.HasDanmaku =
			subtitleFlags(videoInfo.SubFPathList, videoInfo.EmbeddedSubs)
	}

	if found == false {
		cb.log.Warningln(fmt.Sprintf("OneSeriesSubs.GetPathUrlMap can not find url for path %s", seriesInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, seasonInfo)
		return
	}

	for i, videoInfo := range seasonInfo.OneVideoInfos {
		for _, subFPath := range videoInfo.SubFPathList {
			subUrl := path_helper.ChangePhysicalPathToSharePath(subFPath, seriesInfo.MainRootDirFPath, desUrl)
			seasonInfo.OneVideoInfos[i].SubUrlList = append(seasonInfo.OneVideoInfos[i].SubUrlList, subUrl)
		}

		videoUrl := path_helper.ChangePhysicalPathToSharePath(videoInfo.VideoFPath, seriesInfo.MainRootDirFPath, desUrl)
		seasonInfo.OneVideoInfos[i].VideoUrl = videoUrl
	}

	c.JSON(http.StatusOK, seasonInfo)
}

// probeEmbeddedSubs 探测失败时降级为空列表，不影响字幕列表本身
func (cb *ControllerBase) probeEmbeddedSubs(videoFPath string) []backend2.EmbeddedSubInfo {

	subs, err := ffmpeg_helper.ProbeEmbeddedTextSubs(videoFPath)
	if err != nil {
		cb.log.Warningln("probeEmbeddedSubs", videoFPath, err)
		return make([]backend2.EmbeddedSubInfo, 0)
	}

	out := make([]backend2.EmbeddedSubInfo, 0, len(subs))
	for _, sub := range subs {
		out = append(out, backend2.EmbeddedSubInfo{
			Index:        sub.Index,
			Codec:        sub.Codec,
			Language:     sub.Language,
			LanguageName: language.LookupLanguageTag(sub.Language).Native,
			Title:        sub.Title,
			IsDefault:    sub.IsDefault,
			IsForced:     sub.IsForced,
		})
	}

	return out
}

// subtitleFlags 界面胶囊用的字幕状态，判定口径与翻译选源共用：
// 外挂中字排除弹幕，内封中字看语言标签和标题
func subtitleFlags(subFPathList []string, embeddedSubs []backend2.EmbeddedSubInfo) (hasExternalChinese, hasEmbeddedChinese, hasDanmaku bool) {

	for _, subFPath := range subFPathList {
		if sub_helper.IsDanmakuSub(subFPath) {
			hasDanmaku = true
			continue
		}
		if isChineseSubFileName(subFPath) {
			hasExternalChinese = true
		}
	}

	for _, sub := range embeddedSubs {
		if isChineseSubTrackInfo(sub.Language, sub.Title) {
			hasEmbeddedChinese = true
			break
		}
	}

	return
}

// fillEmbeddedSubLanguages 按当前语言库重算展示名，只查表不重新探测，
// 缓存里的旧条目（包括之前存的其它语言名）也会被纠正
func fillEmbeddedSubLanguages(subs []backend2.EmbeddedSubInfo) []backend2.EmbeddedSubInfo {

	if len(subs) == 0 {
		return subs
	}

	out := make([]backend2.EmbeddedSubInfo, len(subs))
	copy(out, subs)
	for i := range out {
		out[i].LanguageName = language.LookupLanguageTag(out[i].Language).Native
	}
	return out
}

func (cb *ControllerBase) fillSeriesEmbeddedSubs(seasonInfo *backend2.SeasonInfo) {

	const maxConcurrent = 8
	sem := make(chan struct{}, maxConcurrent)
	wg := sync.WaitGroup{}

	for i := range seasonInfo.OneVideoInfos {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			seasonInfo.OneVideoInfos[index].EmbeddedSubs = cb.probeEmbeddedSubs(seasonInfo.OneVideoInfos[index].VideoFPath)
		}(i)
	}
	wg.Wait()
}

func findSharePrefixPath(pathURLMap map[string]string, mediaRootPath string) (string, bool) {
	if sharePrefixPath, found := pathURLMap[mediaRootPath]; found == true {
		return sharePrefixPath, true
	}

	cleanMediaRootPath := filepath.Clean(mediaRootPath)
	for pathKey, sharePrefixPath := range pathURLMap {
		if filepath.Clean(pathKey) == cleanMediaRootPath {
			return sharePrefixPath, true
		}
	}

	return "", false
}
