package v1

import (
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/comozen/SubHUB/internal/backend/automation"
	"github.com/comozen/SubHUB/pkg/downloader"
	"github.com/comozen/SubHUB/pkg/library_watch"
	"github.com/comozen/SubHUB/pkg/lock"
	"github.com/comozen/SubHUB/pkg/logic/file_downloader"
	"github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/comozen/SubHUB/pkg/video_list_helper"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ControllerBase struct {
	log                             *logrus.Logger
	fileDownloader                  *file_downloader.FileDownloader
	downloader                      *downloader.Downloader
	pathUrlMap                      map[string]string
	videoListHelper                 *video_list_helper.VideoListHelper
	pipeline                        *automation.Pipeline
	videoScanAndRefreshHelperLocker lock.Lock
	videoScanStatus                 scanStatus
	restartSignal                   chan interface{}
	libraryWatchMu                  sync.Mutex
	libraryWatcher                  *library_watch.Watcher
	cardCacheWarmUpRunning          atomic.Bool // 卡片缓存后台预热是否在跑
}

// scanStatus 扫描状态在后台 goroutine 写、HTTP handler 读，字段由锁保护
type scanStatus struct {
	mu         sync.RWMutex
	running    bool
	errMessage string
}

func (s *scanStatus) setRunning(running bool) {
	s.mu.Lock()
	s.running = running
	s.mu.Unlock()
}

func (s *scanStatus) setErrMessage(message string) {
	s.mu.Lock()
	s.errMessage = message
	s.mu.Unlock()
}

func (s *scanStatus) get() (running bool, errMessage string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running, s.errMessage
}

func NewControllerBase(
	fileDownloader *file_downloader.FileDownloader,
	downloader *downloader.Downloader,
	restartSignal chan interface{},
) *ControllerBase {
	cb := &ControllerBase{
		log:                             fileDownloader.Log,
		fileDownloader:                  fileDownloader,
		downloader:                      downloader,
		pathUrlMap:                      make(map[string]string),
		videoListHelper:                 downloader.VideoListHelper,
		videoScanAndRefreshHelperLocker: lock.NewLock(),
		restartSignal:                   restartSignal,
	}

	cb.initPipeline()

	return cb
}

func (cb *ControllerBase) SetPathUrlMapItem(path string, url string) {
	cb.pathUrlMap[path] = url
}

// GetPathUrlMap x://电影 -- /movie_dir_0  or x://剧集 -- /series_dir_0
func (cb *ControllerBase) GetPathUrlMap() map[string]string {
	return cb.pathUrlMap
}

func (cb *ControllerBase) Close() {
	cb.libraryWatchMu.Lock()
	cb.stopLibraryWatchLocked()
	cb.libraryWatchMu.Unlock()
	cb.videoScanAndRefreshHelperLocker.Close()
}

func (cb *ControllerBase) GetVersion() string {
	return "v1"
}

func (cb *ControllerBase) ErrorProcess(c *gin.Context, funcName string, err error) {
	if err != nil {
		cb.log.Errorln(funcName, err.Error())
		c.JSON(http.StatusInternalServerError, backend.ReplyCommon{Message: err.Error()})
	}
}
