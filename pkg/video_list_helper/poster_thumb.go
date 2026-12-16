package video_list_helper

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
	"github.com/sirupsen/logrus"
)

const (
	posterThumbFolderName = "poster_thumbs"
	// 卡片封面最大显示约 300 CSS 像素，2x 屏给到 480 就够，再大只是白下载
	posterThumbWidth = 480
	// 单张缩略图只做一次解码和缩放，超时多半是原图在网络挂载上读不动
	posterThumbTimeout = 30 * time.Second
	// 原图被替换或媒体下架后，旧缩略图不会再被引用，超龄的缓存文件直接清掉
	posterThumbMaxAge = 30 * 24 * time.Hour
	// 同时最多跑 4 个 ffmpeg，列表预热和页面请求叠加时也不把 CPU 和磁盘打满
	maxConcurrentThumbJobs = 4
)

// PosterThumbCache 海报缩略图的落盘缓存。
// 缓存文件名绑定「物理路径 + 修改时间 + 大小 + 宽度」，原图一变 key 就变，不需要额外的失效逻辑
type PosterThumbCache struct {
	log    *logrus.Logger
	folder string // 为空表示缓存目录不可用，一律现算不落盘

	sem      chan struct{}
	mu       sync.Mutex
	inflight map[string]*thumbJob
}

type thumbJob struct {
	done chan struct{}
	err  error
}

func NewPosterThumbCache(log *logrus.Logger) *PosterThumbCache {

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		log.Errorln("NewPosterThumbCache.GetRootCacheCenterFolder", err)
		return newPosterThumbCacheAt(log, "")
	}

	return newPosterThumbCacheAt(log, filepath.Join(cacheCenterFolder, posterThumbFolderName))
}

// newPosterThumbCacheAt 指定缓存目录构造，folder 为空表示不落盘（测试用）
func newPosterThumbCacheAt(log *logrus.Logger, folder string) *PosterThumbCache {

	if folder != "" {
		if err := os.MkdirAll(folder, os.ModePerm); err != nil {
			log.Errorln("newPosterThumbCacheAt.MkdirAll", err)
			folder = ""
		}
	}

	return &PosterThumbCache{
		log:      log,
		folder:   folder,
		sem:      make(chan struct{}, maxConcurrentThumbJobs),
		inflight: make(map[string]*thumbJob),
	}
}

// ThumbFPath 返回缩略图的物理路径，缓存里没有就现生成
func (c *PosterThumbCache) ThumbFPath(posterFPath string) (string, error) {

	if c.folder == "" {
		return "", fmt.Errorf("poster thumb cache folder is unavailable")
	}

	info, err := os.Stat(posterFPath)
	if err != nil {
		return "", err
	}

	thumbFPath := c.thumbFPathOf(posterFPath, info)
	if pkg.IsFile(thumbFPath) {
		return thumbFPath, nil
	}

	// 同一张图并发请求只让第一个去跑 ffmpeg，其余等它的结果
	c.mu.Lock()
	if job, found := c.inflight[thumbFPath]; found == true {
		c.mu.Unlock()
		<-job.done
		if job.err != nil {
			return "", job.err
		}
		return thumbFPath, nil
	}
	job := &thumbJob{done: make(chan struct{})}
	c.inflight[thumbFPath] = job
	c.mu.Unlock()

	job.err = c.generate(posterFPath, thumbFPath)

	c.mu.Lock()
	delete(c.inflight, thumbFPath)
	c.mu.Unlock()
	close(job.done)

	if job.err != nil {
		return "", job.err
	}

	return thumbFPath, nil
}

func (c *PosterThumbCache) generate(posterFPath string, thumbFPath string) error {

	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	// 先写临时文件再改名，页面请求不会读到写了一半的图片
	tmpFPath := thumbFPath + ".tmp.jpg"

	ctx, cancel := context.WithTimeout(context.Background(), posterThumbTimeout)
	defer cancel()

	// 只缩小不放大；高度取偶数；mjpeg 质量 4，单张大约 30~60KB
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-nostdin", "-v", "error", "-y",
		"-i", posterFPath,
		"-frames:v", "1",
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", posterThumbWidth),
		"-q:v", "4",
		tmpFPath,
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFPath)
		if ctx.Err() != nil {
			return fmt.Errorf("ffmpeg 生成缩略图超时（%s）", posterThumbTimeout)
		}
		return fmt.Errorf("ffmpeg 生成缩略图失败: %v, %s", err, string(out))
	}

	if err := os.Rename(tmpFPath, thumbFPath); err != nil {
		_ = os.Remove(tmpFPath)
		return err
	}

	return nil
}

func (c *PosterThumbCache) thumbFPathOf(posterFPath string, info os.FileInfo) string {

	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d|%d",
		posterFPath, info.ModTime().UnixNano(), info.Size(), posterThumbWidth)))

	return filepath.Join(c.folder, hex.EncodeToString(sum[:])+".jpg")
}

// Prune 清掉超龄的缩略图：在用的缩略图每次预热都会重新生成，mtime 会跟着刷新
func (c *PosterThumbCache) Prune() {

	if c.folder == "" {
		return
	}

	entries, err := os.ReadDir(c.folder)
	if err != nil {
		c.log.Warningln("PosterThumbCache.Prune", err)
		return
	}

	deadline := time.Now().Add(-posterThumbMaxAge)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, errInfo := entry.Info()
		if errInfo != nil || info.ModTime().After(deadline) {
			continue
		}
		if errRemove := os.Remove(filepath.Join(c.folder, entry.Name())); errRemove != nil {
			c.log.Warningln("PosterThumbCache.Prune.Remove", entry.Name(), errRemove)
		}
	}
}
