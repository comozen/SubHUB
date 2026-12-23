package v1

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/comozen/SubHUB/pkg/library_watch"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// StartLibraryWatch 服务启动时按设置决定是否开始监听媒体目录
func (cb *ControllerBase) StartLibraryWatch() {

	if settings.Get().CommonSettings.EnableLibraryWatch == false {
		return
	}
	cb.libraryWatchMu.Lock()
	defer cb.libraryWatchMu.Unlock()
	cb.startLibraryWatchLocked()
}

func (cb *ControllerBase) startLibraryWatchLocked() {

	if cb.libraryWatcher != nil {
		return
	}
	commonSettings := settings.Get().CommonSettings
	cb.libraryWatcher = library_watch.Start(
		cb.log, commonSettings.MoviePaths, commonSettings.SeriesPaths, cb.syncLibraryOnDirChange)
}

func (cb *ControllerBase) stopLibraryWatchLocked() {

	if cb.libraryWatcher == nil {
		return
	}
	cb.libraryWatcher.Close()
	cb.libraryWatcher = nil
}

// LibraryWatchStatus 导航栏开关状态：是否正在监听、能否监听、不能的原因
func (cb *ControllerBase) LibraryWatchStatus(c *gin.Context) {

	available, reason := cb.libraryWatchAvailable()

	cb.libraryWatchMu.Lock()
	enabled := cb.libraryWatcher != nil
	cb.libraryWatchMu.Unlock()

	c.JSON(http.StatusOK, backend.ReplyLibraryWatchStatus{
		Enabled:   enabled,
		Available: available,
		Reason:    reason,
	})
}

// ToggleLibraryWatch 打开/关闭目录监控。网络挂载收不到文件系统事件，
// 这时不启用并把原因返回给前端提示。
func (cb *ControllerBase) ToggleLibraryWatch(c *gin.Context) {

	req := backend.ReqToggleLibraryWatch{}
	if err := c.ShouldBindJSON(&req); err != nil {
		return
	}

	if req.Enabled {
		available, reason := cb.libraryWatchAvailable()
		if available == false {
			c.JSON(http.StatusOK, backend.ReplyLibraryWatchStatus{Enabled: false, Available: false, Reason: reason})
			return
		}

		cb.libraryWatchMu.Lock()
		cb.startLibraryWatchLocked()
		started := cb.libraryWatcher != nil
		cb.libraryWatchMu.Unlock()
		if started == false {
			c.JSON(http.StatusOK, backend.ReplyLibraryWatchStatus{
				Enabled: false, Available: true, Reason: "目录监控启动失败，请查看服务日志"})
			return
		}
	} else {
		cb.libraryWatchMu.Lock()
		cb.stopLibraryWatchLocked()
		cb.libraryWatchMu.Unlock()
	}

	// 这里只切换当前运行状态，不写设置：「随系统启动」由设置页的开关单独决定
	c.JSON(http.StatusOK, backend.ReplyLibraryWatchStatus{Enabled: req.Enabled, Available: true})
}

func (cb *ControllerBase) libraryWatchAvailable() (bool, string) {

	commonSettings := settings.Get().CommonSettings
	if len(commonSettings.MoviePaths)+len(commonSettings.SeriesPaths) == 0 {
		return false, "未配置媒体路径，无法启用目录监控"
	}

	check := library_watch.CheckPaths(commonSettings.MoviePaths, commonSettings.SeriesPaths)
	if len(check.Watchable) == 0 {
		return false, "媒体目录是 SMB/NFS 等网络挂载，文件系统事件不可靠，无法启用目录监控"
	}
	return true, ""
}

// syncLibraryOnDirChange 目录监控触发的增量同步：重扫一级目录，主列表只增删有变化的条目，
// 消失条目对应的字幕明细缓存一并清理；剧集内分集的增删不会让剧集根目录进出主列表，
// 所以按本轮变化的路径再定向失效一次剧集明细缓存
func (cb *ControllerBase) syncLibraryOnDirChange(changedPaths []string) {

	if cb.videoScanAndRefreshHelperLocker.Lock() == false {
		cb.log.Warnln("目录监控触发同步，但媒体库扫描进行中，跳过本轮")
		return
	}
	cb.videoScanStatus.setRunning(true)
	defer func() {
		cb.videoScanStatus.setRunning(false)
		cb.videoScanAndRefreshHelperLocker.Unlock()
	}()

	mainList, err := cb.videoListHelper.RefreshMainList()
	if err != nil {
		cb.log.Errorln("syncLibraryOnDirChange.RefreshMainList", err)
		return
	}

	diff, err := cb.downloader.SyncMainListV2(mainList)
	if err != nil {
		cb.log.Errorln("syncLibraryOnDirChange.SyncMainListV2", err)
		return
	}

	for _, videoFPath := range diff.RemovedMovies {
		cb.videoListHelper.DeleteMovieSubCache(videoFPath)
	}
	for _, rootDirPath := range diff.RemovedSeries {
		cb.videoListHelper.DeleteSeriesSubCache(rootDirPath)
	}
	cb.invalidateChangedSeriesCache(changedPaths, diff.Seasons)

	if diff.Changed() {
		cb.log.Infoln("目录监控同步完成, 新增电影/剧集:", len(diff.AddedMovies), len(diff.AddedSeries),
			"移除电影/剧集:", len(diff.RemovedMovies), len(diff.RemovedSeries))
	}

	originTargets := make([]originInfoTarget, 0, len(diff.AddedMovies)+len(diff.AddedSeries))
	for _, videoFPath := range diff.AddedMovies {
		originTargets = append(originTargets, originInfoTarget{path: videoFPath, isMovie: true})
	}
	for _, rootDirPath := range diff.AddedSeries {
		originTargets = append(originTargets, originInfoTarget{path: rootDirPath, isMovie: false})
	}
	cb.prefetchOriginInfo(originTargets)
}

// invalidateChangedSeriesCache 变化路径落在哪部剧集根目录下，就让那部剧集的分集明细缓存失效，
// 下次打开详情时重新扫盘和 ffprobe
func (cb *ControllerBase) invalidateChangedSeriesCache(changedPaths []string, seasons []backend.SeasonInfoV2) {

	for _, changedPath := range changedPaths {
		cleanChanged := filepath.Clean(changedPath)
		for _, season := range seasons {
			cleanRoot := filepath.Clean(season.RootDirPath)
			if cleanChanged == cleanRoot ||
				strings.HasPrefix(cleanChanged, cleanRoot+string(os.PathSeparator)) {

				cb.videoListHelper.DeleteSeriesSubCache(season.RootDirPath)
				break
			}
		}
	}
}
