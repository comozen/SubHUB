package v1

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/settings"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// CleanupTasks 清理对应电影目录或剧集季目录已不存在的任务记录
func (cb *ControllerBase) CleanupTasks(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CleanupTasks", err)
	}()

	var records []models.TaskRecord
	err = dao.GetDb().Find(&records).Error
	if err != nil {
		return
	}

	commonSettings := settings.Get().CommonSettings
	checker := newTaskDirChecker(commonSettings.MoviePaths, commonSettings.SeriesPaths)

	ids := make([]uint, 0)
	for _, record := range records {
		if checker.missing(record.VideoFPath) == false {
			continue
		}
		ids = append(ids, record.ID)
	}

	if len(ids) == 0 {
		c.JSON(http.StatusOK, backend2.ReplyTaskCleanup{Cleaned: 0})
		return
	}

	for _, id := range ids {
		// 记录还在执行时先终止，否则后台任务会继续消耗 token 或改动字幕文件
		if cancel, bok := translateTasks.Load(id); bok {
			cancel.(context.CancelFunc)()
			translateTasks.Delete(id)
			cb.log.Infoln("CleanupTasks cancel running task", id)
		}
		cb.downloader.ManualUploadSub2Local.Cancel(id)
	}

	result := dao.GetDb().Unscoped().Where("id IN ?", ids).Delete(&models.TaskRecord{})
	err = result.Error
	if err != nil {
		return
	}

	cleaned := int(result.RowsAffected)
	cb.log.Infoln("CleanupTasks", cleaned)

	c.JSON(http.StatusOK, backend2.ReplyTaskCleanup{Cleaned: cleaned})
}

// taskDirChecker 判断任务对应媒体目录是否已不存在。
// 只检查当前配置的媒体根目录内的路径；根目录本身不可访问（如网络盘未挂载）时不做清理，
// stat 返回非 NotExist 错误也按仍存在处理，避免瞬时 IO 错误误删任务记录
type taskDirChecker struct {
	roots       []string
	rootReady   map[string]bool
	pathMissing map[string]bool
}

func newTaskDirChecker(moviePaths, seriesPaths []string) *taskDirChecker {

	roots := make([]string, 0, len(moviePaths)+len(seriesPaths))
	for _, p := range moviePaths {
		if p != "" {
			roots = append(roots, p)
		}
	}
	for _, p := range seriesPaths {
		if p != "" {
			roots = append(roots, p)
		}
	}
	return &taskDirChecker{
		roots:       roots,
		rootReady:   make(map[string]bool),
		pathMissing: make(map[string]bool),
	}
}

func (tc *taskDirChecker) missing(videoFPath string) bool {

	if videoFPath == "" {
		return false
	}
	for _, root := range tc.roots {
		if pathUnderRoot(root, videoFPath) == false {
			continue
		}
		if tc.rootAvailable(root) == false {
			return false
		}
		dir := filepath.Dir(videoFPath)
		if sameCleanPath(dir, root) {
			// 视频直接平铺在媒体根下时没有独立电影目录，改看视频文件本身是否还在
			return tc.pathNotExist(videoFPath)
		}
		return tc.pathNotExist(dir)
	}
	return false
}

func (tc *taskDirChecker) rootAvailable(root string) bool {

	if ok, found := tc.rootReady[root]; found {
		return ok
	}
	info, err := os.Stat(root)
	ok := err == nil && info.IsDir()
	tc.rootReady[root] = ok
	return ok
}

func (tc *taskDirChecker) pathNotExist(fPath string) bool {

	if missing, found := tc.pathMissing[fPath]; found {
		return missing
	}
	missing := false
	if _, err := os.Stat(fPath); err != nil {
		missing = errors.Is(err, fs.ErrNotExist)
	}
	tc.pathMissing[fPath] = missing
	return missing
}

func pathUnderRoot(root, fPath string) bool {

	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(fPath))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && strings.HasPrefix(rel, ".."+string(filepath.Separator)) == false
}

func sameCleanPath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}
