package v1

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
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
	cb.videoScanStatus.setRunning(true)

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
			cb.videoScanStatus.setRunning(false)
			cb.videoScanAndRefreshHelperLocker.Unlock()
			cb.log.Infoln("Video Scan Finished By webui, cost:", time.Since(startT).Minutes(), "min")
			cb.log.Infoln("------------------------------------")
		}()

		cb.videoScanStatus.setErrMessage("")
		if err2 := cb.rebuildMediaIndex(); err2 != nil {
			cb.log.Errorln("RefreshMainList", err2)
			cb.videoScanStatus.setErrMessage(err2.Error())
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
	diff, err := cb.downloader.SetMovieAndSeasonInfoV2(mainList)
	if err != nil {
		return err
	}
	originTargets := make([]originInfoTarget, 0, len(diff.AddedMovies)+len(diff.AddedSeries))
	for _, videoFPath := range diff.AddedMovies {
		originTargets = append(originTargets, originInfoTarget{path: videoFPath, isMovie: true})
	}
	for _, rootDirPath := range diff.AddedSeries {
		originTargets = append(originTargets, originInfoTarget{path: rootDirPath, isMovie: false})
	}
	cb.prefetchOriginInfo(originTargets)
	// 字幕信息和海报缓存一并作废，媒体库结构变了，旧的探测结果不能再用
	cb.videoListHelper.ClearSubInfoCache()
	cb.videoListHelper.ClearPosterCache()

	msSettings := settings.Get().MediaServerSettings
	if msSettings != nil && msSettings.Enable == true {
		helper := mediaServerHelper.NewMediaServerHelper(cb.fileDownloader.MediaInfoDealers)
		if err = helper.RebuildItemIDCache(msSettings); err != nil {
			cb.log.Errorln("rebuildMediaIndex.RebuildItemIDCache", err)
		}
	}

	// 后台重新补齐卡片缓存，列表接口后续就能直接下发海报和字幕标记
	cb.WarmUpCardCache()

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

	// 只读缓存下发卡片数据：列表接口里不扫盘、不跑 ffprobe，
	// 未命中的项由后台预热补齐，补齐前前端回退到单卡接口
	pathUrlMap := cb.GetPathUrlMap()
	for i := range outMovieInfos {
		cb.enrichMovieCardInfo(&outMovieInfos[i], pathUrlMap)
	}
	for i := range outSeasonInfo {
		cb.enrichSeasonCardInfo(&outSeasonInfo[i], pathUrlMap)
	}

	c.JSON(http.StatusOK, backend2.ReplyMainList{
		MovieInfos:       outMovieInfos,
		SeasonInfos:      outSeasonInfo,
		CardCacheWarming: cb.cardCacheWarmUpRunning.Load(),
	})
}

// enrichMovieCardInfo 只读缓存给电影补海报地址和字幕标记
func (cb *ControllerBase) enrichMovieCardInfo(movieInfo *backend2.MovieInfoV2, pathUrlMap map[string]string) {

	posterFPath, modUnix, hit := cb.videoListHelper.GetMoviePosterFromCache(movieInfo.VideoFPath)
	if hit == true {
		if posterFPath == "" {
			// 明确告诉前端没有海报，不用再单独请求
			emptyUrl := ""
			movieInfo.PosterUrl = &emptyUrl
			movieInfo.PosterThumbUrl = &emptyUrl
		} else if desUrl, found := findSharePrefixPath(pathUrlMap, movieInfo.MainRootDirFPath); found == true {
			posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, movieInfo.MainRootDirFPath, desUrl)
			movieInfo.PosterUrl = &posterUrl
			posterThumbUrl := path_helper.ChangePhysicalPathToThumbPath(posterFPath, movieInfo.MainRootDirFPath, desUrl, modUnix)
			movieInfo.PosterThumbUrl = &posterThumbUrl
		}
	}

	cacheEntry, hit := cb.videoListHelper.GetMovieSubCache(movieInfo.VideoFPath)
	if hit == false {
		return
	}

	flags := cardSubFlags(cacheEntry.SubFPathList, cacheEntry.EmbeddedSubs)
	movieInfo.SubFlags = &flags
}

// enrichSeasonCardInfo 只读缓存给剧集补海报地址和跨集汇总的字幕标记
func (cb *ControllerBase) enrichSeasonCardInfo(seriesInfo *backend2.SeasonInfoV2, pathUrlMap map[string]string) {

	if posterFPath, modUnix, hit := cb.videoListHelper.GetSeriesPosterFromCache(seriesInfo.RootDirPath); hit == true {
		if posterFPath == "" {
			// 明确告诉前端没有海报，不用再单独请求
			emptyUrl := ""
			seriesInfo.PosterUrl = &emptyUrl
			seriesInfo.PosterThumbUrl = &emptyUrl
		} else if desUrl, found := findSharePrefixPath(pathUrlMap, seriesInfo.MainRootDirFPath); found == true {
			posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, seriesInfo.MainRootDirFPath, desUrl)
			seriesInfo.PosterUrl = &posterUrl
			posterThumbUrl := path_helper.ChangePhysicalPathToThumbPath(posterFPath, seriesInfo.MainRootDirFPath, desUrl, modUnix)
			seriesInfo.PosterThumbUrl = &posterThumbUrl
		}
	}

	cachedSeason, hit := cb.videoListHelper.GetSeriesSubCache(seriesInfo.RootDirPath)
	if hit == false {
		return
	}
	seriesInfo.SubFlags = seriesSubFlags(cachedSeason.OneVideoInfos)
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
	posterFPath, modUnix := cb.videoListHelper.GetMoviePoster(movieInfo.VideoFPath)
	if found == false || posterFPath == "" {
		cb.log.Warningln(fmt.Sprintf("MoviePoster can not serve poster for path %s", movieInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, movieInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url:      posterUrl,
		ThumbUrl: path_helper.ChangePhysicalPathToThumbPath(posterFPath, movieInfo.MainRootDirFPath, desUrl, modUnix),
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
	posterFPath, modUnix := cb.videoListHelper.GetSeriesPoster(seriesInfo.RootDirPath)
	if found == false || posterFPath == "" {
		cb.log.Warningln(fmt.Sprintf("SeriesPoster can not serve poster for path %s", seriesInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, seriesInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url:      posterUrl,
		ThumbUrl: path_helper.ChangePhysicalPathToThumbPath(posterFPath, seriesInfo.MainRootDirFPath, desUrl, modUnix),
	})
}

// PosterThumb 卡片封面用的缩略图：按分享路径反查物理海报，磁盘缓存里有就直接回，没有就现生成
func (cb *ControllerBase) PosterThumb(c *gin.Context) {

	// /poster_thumb/movie_dir_0/xxx/poster.jpg，第一段是媒体根对应的分享前缀
	sharePath := strings.TrimPrefix(c.Param("filepath"), "/")
	slashIndex := strings.Index(sharePath, "/")
	if slashIndex <= 0 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	sharePrefix := "/" + sharePath[:slashIndex]
	relPath := sharePath[slashIndex+1:]

	rootPath, found := findPhysicalRootBySharePrefix(cb.GetPathUrlMap(), sharePrefix)
	if found == false || isPosterImageExt(filepath.Ext(relPath)) == false {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	// 拒绝任何形式的目录穿越，缩略图只能来自媒体根目录内
	posterFPath := filepath.Join(rootPath, filepath.FromSlash(relPath))
	cleanRootPath := filepath.Clean(rootPath)
	if strings.HasPrefix(posterFPath, cleanRootPath+string(os.PathSeparator)) == false {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if pkg.IsFile(posterFPath) == false {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	thumbFPath, err := cb.videoListHelper.GetPosterThumbFPath(posterFPath)
	if err != nil {
		cb.log.Warningln("PosterThumb", posterFPath, err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	// URL 里的 v 已经绑定原图修改时间，内容不会再变，可以让浏览器长期缓存
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.File(thumbFPath)
}

// findPhysicalRootBySharePrefix 分享前缀反查物理根目录
func findPhysicalRootBySharePrefix(pathURLMap map[string]string, sharePrefix string) (string, bool) {

	for rootPath, prefix := range pathURLMap {
		if prefix == sharePrefix {
			return rootPath, true
		}
	}

	return "", false
}

// isPosterImageExt 只放行海报会用到的图片格式，避免这个接口被当成任意文件读取口
func isPosterImageExt(ext string) bool {

	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".bmp":
		return true
	}

	return false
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
	cacheEntry, errC := cb.fillMovieSubCache(movieInfo.VideoFPath)
	if errC != nil {
		err = errC
		return
	}

	subFPathList := cacheEntry.SubFPathList
	hasExternalChinese, hasEmbeddedChinese, hasDanmaku := subtitleFlags(subFPathList, cacheEntry.EmbeddedSubs)
	movieSubsInfo := backend2.MovieSubsInfo{
		SubUrlList:         make([]string, 0),
		SubFPathList:       append(make([]string, 0), subFPathList...),
		EmbeddedSubs:       fillEmbeddedSubDisplay(cacheEntry.EmbeddedSubs),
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
		videoInfo.EmbeddedSubs = fillEmbeddedSubDisplay(videoInfo.EmbeddedSubs)
		videoInfo.HasExternalChinese, videoInfo.HasEmbeddedChinese, videoInfo.HasDanmaku =
			subtitleFlags(videoInfo.SubFPathList, videoInfo.EmbeddedSubs)
		videoInfo.HasEmbeddedSub = len(videoInfo.EmbeddedSubs) > 0
		videoInfo.HasExternalSub = hasExternalSubFile(videoInfo.SubFPathList)
	}
	seasonInfo.SubFlags = seriesSubFlags(seasonInfo.OneVideoInfos)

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

// fillMovieSubCache 命中缓存直接返回，未命中时扫盘 + ffprobe 并回填
func (cb *ControllerBase) fillMovieSubCache(videoFPath string) (video_list_helper.MovieSubCacheEntry, error) {

	cacheEntry, hit := cb.videoListHelper.GetMovieSubCache(videoFPath)
	if hit == true {
		return cacheEntry, nil
	}

	matchedSubs, err := sub_helper.SearchMatchedSubFileByOneVideo(cb.log, videoFPath)
	if err != nil {
		cb.log.Errorln("fillMovieSubCache.SearchMatchedSubFileByOneVideo", err)
		return cacheEntry, err
	}

	cacheEntry = video_list_helper.MovieSubCacheEntry{
		SubFPathList: matchedSubs,
		EmbeddedSubs: cb.probeEmbeddedSubs(videoFPath),
	}
	cb.videoListHelper.PutMovieSubCache(videoFPath, cacheEntry)

	return cacheEntry, nil
}

// WarmUpCardCache 后台补齐海报路径和电影字幕信息缓存，列表接口据此直接下发卡片数据。
// 已在预热时直接跳过；并发固定 4，避免一次把磁盘和 ffprobe 打满
func (cb *ControllerBase) WarmUpCardCache() {

	if cb.cardCacheWarmUpRunning.Swap(true) == true {
		return
	}

	go func() {

		defer cb.cardCacheWarmUpRunning.Store(false)

		startT := time.Now()
		outMovieInfos, outSeasonInfo, err := cb.downloader.GetMovieInfoAndSeasonInfoV2()
		if err != nil {
			cb.log.Errorln("WarmUpCardCache.GetMovieInfoAndSeasonInfoV2", err)
			return
		}

		const maxConcurrent = 4
		sem := make(chan struct{}, maxConcurrent)
		wg := sync.WaitGroup{}

		// 顺手清掉超龄的缩略图缓存，媒体下架后旧文件不会一直占着磁盘
		cb.videoListHelper.PrunePosterThumbs()

		for i := range outMovieInfos {
			wg.Add(1)
			go func(movieInfo backend2.MovieInfoV2) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				posterFPath, _ := cb.videoListHelper.GetMoviePoster(movieInfo.VideoFPath)
				cb.warmUpPosterThumb(posterFPath)
				if _, errF := cb.fillMovieSubCache(movieInfo.VideoFPath); errF != nil {
					cb.log.Warningln("WarmUpCardCache.fillMovieSubCache", movieInfo.VideoFPath, errF)
				}
			}(outMovieInfos[i])
		}

		for i := range outSeasonInfo {
			wg.Add(1)
			go func(seriesInfo backend2.SeasonInfoV2) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				posterFPath, _ := cb.videoListHelper.GetSeriesPoster(seriesInfo.RootDirPath)
				cb.warmUpPosterThumb(posterFPath)
				cb.warmUpSeriesSubCache(seriesInfo.RootDirPath)
			}(outSeasonInfo[i])
		}

		wg.Wait()
		cb.log.Infoln("WarmUpCardCache finished, cost:", time.Since(startT).Seconds(), "s")
	}()
}

// warmUpPosterThumb 预热时顺带把缩略图生成好，页面首次打开就不用等 ffmpeg
func (cb *ControllerBase) warmUpPosterThumb(posterFPath string) {

	if posterFPath == "" {
		return
	}

	if _, err := cb.videoListHelper.GetPosterThumbFPath(posterFPath); err != nil {
		cb.log.Warningln("warmUpPosterThumb", posterFPath, err)
	}
}

// warmUpSeriesSubCache 后台补齐整部剧集的字幕明细缓存，列表接口据此汇总卡片胶囊；
// 单部剧集内顺序探测，避免与外部并发叠加出 ffprobe 峰值
func (cb *ControllerBase) warmUpSeriesSubCache(rootDirPath string) {

	if _, hit := cb.videoListHelper.GetSeriesSubCache(rootDirPath); hit == true {
		return
	}

	seasonInfo, err := search.SeriesAllEpsAndSubtitles(cb.log, rootDirPath)
	if err != nil {
		cb.log.Warningln("warmUpSeriesSubCache.SeriesAllEpsAndSubtitles", rootDirPath, err)
		return
	}
	cb.fillSeriesEmbeddedSubsWithConcurrency(seasonInfo, 1)
	cb.videoListHelper.PutSeriesSubCache(rootDirPath, seasonInfo)
}

// probeEmbeddedSubs 探测失败时降级为空列表，不影响字幕列表本身
func (cb *ControllerBase) probeEmbeddedSubs(videoFPath string) []backend2.EmbeddedSubInfo {
	subs, err := ffmpeg_helper.ProbeEmbeddedSubs(videoFPath)
	if err != nil {
		cb.log.Warningln("probeEmbeddedSubs", videoFPath, err)
		return make([]backend2.EmbeddedSubInfo, 0)
	}

	out := make([]backend2.EmbeddedSubInfo, 0, len(subs))
	for _, sub := range subs {
		tagInfo := language.LookupLanguageTag(sub.Language)
		titleInfo := language.ParseSubTitle(sub.Title)
		out = append(out, backend2.EmbeddedSubInfo{
			Index:         sub.Index,
			Codec:         sub.Codec,
			Language:      sub.Language,
			LanguageName:  tagInfo.Native,
			Title:         sub.Title,
			TitleVariants: titleInfo.Variants,
			DisplayName:   language.SubDisplayName(tagInfo, sub.Title, titleInfo),
			IsDefault:     sub.IsDefault,
			IsForced:      sub.IsForced,
			ReadOnly:      sub.ReadOnly,
		})
	}

	return out
}

// subtitleFlags 界面胶囊用的字幕状态，判定口径与翻译选源共用：
// 外挂中字排除弹幕，内封中字看语言标签和标题，只读位图轨不参与判定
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
		if sub.ReadOnly {
			continue
		}
		if isChineseSubTrackInfo(sub.Language, sub.Title) {
			hasEmbeddedChinese = true
			break
		}
	}

	return
}

func cardSubFlags(subFPathList []string, embeddedSubs []backend2.EmbeddedSubInfo) backend2.CardSubFlags {

	hasExternalChinese, hasEmbeddedChinese, hasDanmaku := subtitleFlags(subFPathList, embeddedSubs)

	return backend2.CardSubFlags{
		HasExternalChinese: hasExternalChinese,
		HasEmbeddedChinese: hasEmbeddedChinese,
		HasDanmaku:         hasDanmaku,
		HasExternalSub:     hasExternalSubFile(subFPathList),
		HasEmbeddedSub:     len(embeddedSubs) > 0,
	}
}

// hasExternalSubFile 存在非弹幕的外挂字幕文件，不限语言
func hasExternalSubFile(subFPathList []string) bool {

	for _, subFPath := range subFPathList {
		if sub_helper.IsDanmakuSub(subFPath) == false {
			return true
		}
	}
	return false
}

// seriesSubFlags 汇总整部剧集的字幕状态：只要有一集有弹幕或字幕就显示对应胶囊，
// 显示出来的类型并非每集都有时标记缺失
func seriesSubFlags(oneVideoInfos []backend2.OneVideoInfo) *backend2.CardSubFlags {

	flags := backend2.CardSubFlags{}
	total := len(oneVideoInfos)
	if total == 0 {
		return &flags
	}

	danmakuEpisodes, externalChineseEpisodes, embeddedChineseEpisodes := 0, 0, 0
	for i := range oneVideoInfos {
		one := cardSubFlags(oneVideoInfos[i].SubFPathList, oneVideoInfos[i].EmbeddedSubs)
		flags.HasExternalChinese = flags.HasExternalChinese || one.HasExternalChinese
		flags.HasEmbeddedChinese = flags.HasEmbeddedChinese || one.HasEmbeddedChinese
		flags.HasDanmaku = flags.HasDanmaku || one.HasDanmaku
		flags.HasExternalSub = flags.HasExternalSub || one.HasExternalSub
		flags.HasEmbeddedSub = flags.HasEmbeddedSub || one.HasEmbeddedSub
		if one.HasDanmaku {
			danmakuEpisodes++
		}
		if one.HasExternalChinese {
			externalChineseEpisodes++
		}
		if one.HasEmbeddedChinese {
			embeddedChineseEpisodes++
		}
	}

	flags.DanmakuMissing = flags.HasDanmaku && danmakuEpisodes < total
	if flags.HasExternalChinese {
		flags.ExternalChineseMissing = externalChineseEpisodes < total
	} else if flags.HasEmbeddedChinese {
		flags.EmbeddedChineseMissing = embeddedChineseEpisodes < total
	}
	return &flags
}

// fillEmbeddedSubDisplay 按当前语言库和轨标题解析重算展示字段，只查表不重新探测，
// 缓存里的旧条目（包括之前存的其它语言名、没有拆分字段的）也会被纠正
func fillEmbeddedSubDisplay(subs []backend2.EmbeddedSubInfo) []backend2.EmbeddedSubInfo {

	if len(subs) == 0 {
		return subs
	}

	out := make([]backend2.EmbeddedSubInfo, len(subs))
	copy(out, subs)
	for i := range out {
		tagInfo := language.LookupLanguageTag(out[i].Language)
		out[i].LanguageName = tagInfo.Native

		titleInfo := language.ParseSubTitle(out[i].Title)
		out[i].TitleVariants = titleInfo.Variants
		out[i].DisplayName = language.SubDisplayName(tagInfo, out[i].Title, titleInfo)
	}
	return out
}

func (cb *ControllerBase) fillSeriesEmbeddedSubs(seasonInfo *backend2.SeasonInfo) {
	cb.fillSeriesEmbeddedSubsWithConcurrency(seasonInfo, 8)
}

func (cb *ControllerBase) fillSeriesEmbeddedSubsWithConcurrency(seasonInfo *backend2.SeasonInfo, maxConcurrent int) {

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
