package video_list_helper

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/sirupsen/logrus"
)

const subInfoCacheFileName = "sub_info_cache.json"

// 连续加载页面时会产生大量写入，攒一下再落盘
const subInfoCacheFlushDelay = 500 * time.Millisecond

// 内封轨探测结果里加了只读位图轨，旧缓存没有这些条目，版本号不一致时整份丢弃重建
const subInfoCacheVersion = 1

// MovieSubCacheEntry 只存物理路径，URL 每次按 pathUrlMap 现算，避免缓存过期
type MovieSubCacheEntry struct {
	SubFPathList []string                   `json:"sub_f_path_list"`
	EmbeddedSubs []backend2.EmbeddedSubInfo `json:"embedded_subs"`
}

type subInfoCacheFile struct {
	Version int                             `json:"version"`
	Movies  map[string]MovieSubCacheEntry   `json:"movies"`
	Series  map[string]*backend2.SeasonInfo `json:"series"`
}

// SubInfoCache 视频字幕信息（本地字幕文件 + 内封字幕轨）的落盘缓存，
// 避免重启或每次打开媒体库都重新扫盘和 ffprobe。
// 失效时机：手动刷新媒体库、字幕上传/翻译/删除时单条更新。
type SubInfoCache struct {
	log  *logrus.Logger
	mu   sync.Mutex
	file string // 为空表示不落盘（测试场景）

	movies map[string]MovieSubCacheEntry
	series map[string]*backend2.SeasonInfo

	dirty      bool
	flushTimer *time.Timer
}

func NewSubInfoCache(log *logrus.Logger) *SubInfoCache {

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		log.Errorln("SubInfoCache.GetRootCacheCenterFolder", err)
		return newSubInfoCacheAt(log, "")
	}

	return newSubInfoCacheAt(log, cacheCenterFolder)
}

// newSubInfoCacheAt 指定缓存目录构造，folder 为空表示不落盘（测试用）
func newSubInfoCacheAt(log *logrus.Logger, folder string) *SubInfoCache {

	c := &SubInfoCache{
		log:    log,
		movies: make(map[string]MovieSubCacheEntry),
		series: make(map[string]*backend2.SeasonInfo),
	}

	if folder != "" {
		c.file = filepath.Join(folder, subInfoCacheFileName)
	}
	c.load()

	return c
}

func (c *SubInfoCache) load() {

	if c.file == "" || pkg.IsFile(c.file) == false {
		return
	}

	content, err := os.ReadFile(c.file)
	if err != nil {
		c.log.Errorln("SubInfoCache.load", err)
		return
	}

	data := subInfoCacheFile{}
	if err = json.Unmarshal(content, &data); err != nil {
		c.log.Errorln("SubInfoCache.load unmarshal", err)
		return
	}
	if data.Version != subInfoCacheVersion {
		c.log.Infoln("SubInfoCache.load version mismatch, rebuild cache:", data.Version)
		return
	}

	if data.Movies != nil {
		c.movies = data.Movies
	}
	if data.Series != nil {
		c.series = data.Series
	}
}

func (c *SubInfoCache) GetMovie(videoFPath string) (MovieSubCacheEntry, bool) {

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, found := c.movies[videoFPath]
	if found == false {
		return MovieSubCacheEntry{}, false
	}

	return MovieSubCacheEntry{
		SubFPathList: append([]string{}, entry.SubFPathList...),
		EmbeddedSubs: append([]backend2.EmbeddedSubInfo{}, entry.EmbeddedSubs...),
	}, true
}

func (c *SubInfoCache) PutMovie(videoFPath string, entry MovieSubCacheEntry) {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.movies[videoFPath] = MovieSubCacheEntry{
		SubFPathList: append([]string{}, entry.SubFPathList...),
		EmbeddedSubs: append([]backend2.EmbeddedSubInfo{}, entry.EmbeddedSubs...),
	}
	c.markDirtyLocked()
}

func (c *SubInfoCache) GetSeries(rootDirPath string) (*backend2.SeasonInfo, bool) {

	c.mu.Lock()
	defer c.mu.Unlock()

	seasonInfo, found := c.series[rootDirPath]
	if found == false {
		return nil, false
	}

	return cloneSeasonInfo(seasonInfo), true
}

func (c *SubInfoCache) PutSeries(rootDirPath string, seasonInfo *backend2.SeasonInfo) {

	if seasonInfo == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.series[rootDirPath] = cloneSeasonInfo(seasonInfo)
	c.markDirtyLocked()
}

// UpdateVideoSubFPaths 只更新已缓存条目的字幕文件列表（内封字幕不变，不需要 ffprobe）。
// 未缓存的视频不动，下次请求会完整现算。
func (c *SubInfoCache) UpdateVideoSubFPaths(videoFPath string, subFPathList []string) {

	c.mu.Lock()
	defer c.mu.Unlock()

	if entry, found := c.movies[videoFPath]; found == true {
		entry.SubFPathList = append([]string{}, subFPathList...)
		c.movies[videoFPath] = entry
		c.markDirtyLocked()
		return
	}

	for _, seasonInfo := range c.series {
		for i := range seasonInfo.OneVideoInfos {
			if seasonInfo.OneVideoInfos[i].VideoFPath != videoFPath {
				continue
			}
			seasonInfo.OneVideoInfos[i].SubFPathList = append([]string{}, subFPathList...)
			seasonInfo.OneVideoInfos[i].SubUrlList = nil
			c.markDirtyLocked()
			return
		}
	}
}

// DeleteMovie 删除单个视频的缓存条目；媒体目录里的视频消失时调用
func (c *SubInfoCache) DeleteMovie(videoFPath string) {

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, found := c.movies[videoFPath]; found == false {
		return
	}
	delete(c.movies, videoFPath)
	c.markDirtyLocked()
}

// DeleteSeries 删除整部剧集的缓存条目；剧集根目录消失时调用
func (c *SubInfoCache) DeleteSeries(rootDirPath string) {

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, found := c.series[rootDirPath]; found == false {
		return
	}
	delete(c.series, rootDirPath)
	c.markDirtyLocked()
}

func (c *SubInfoCache) Clear() {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.movies = make(map[string]MovieSubCacheEntry)
	c.series = make(map[string]*backend2.SeasonInfo)
	c.dirty = true
	c.flushLocked()
}

func (c *SubInfoCache) markDirtyLocked() {

	c.dirty = true
	if c.file == "" {
		return
	}

	if c.flushTimer != nil {
		c.flushTimer.Stop()
	}
	c.flushTimer = time.AfterFunc(subInfoCacheFlushDelay, c.flush)
}

func (c *SubInfoCache) flush() {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.flushLocked()
}

func (c *SubInfoCache) flushLocked() {

	if c.dirty == false || c.file == "" {
		return
	}
	c.dirty = false

	content, err := json.Marshal(subInfoCacheFile{
		Version: subInfoCacheVersion,
		Movies:  c.movies,
		Series:  c.series,
	})
	if err != nil {
		c.log.Errorln("SubInfoCache.flush marshal", err)
		return
	}

	tmpFile := c.file + ".tmp"
	if err = os.WriteFile(tmpFile, content, 0o644); err != nil {
		c.log.Errorln("SubInfoCache.flush write", err)
		return
	}
	if err = os.Rename(tmpFile, c.file); err != nil {
		c.log.Errorln("SubInfoCache.flush rename", err)
	}
}

// cloneSeasonInfo 拷贝一份并清掉 URL 字段，缓存的永远是物理路径，
// 返回的副本允许调用方随意填 URL 而不污染缓存
func cloneSeasonInfo(in *backend2.SeasonInfo) *backend2.SeasonInfo {

	if in == nil {
		return nil
	}

	out := *in
	out.DirRootUrl = ""
	out.OneVideoInfos = make([]backend2.OneVideoInfo, len(in.OneVideoInfos))
	for i := range in.OneVideoInfos {
		out.OneVideoInfos[i] = in.OneVideoInfos[i]
		out.OneVideoInfos[i].SubFPathList = append([]string{}, in.OneVideoInfos[i].SubFPathList...)
		out.OneVideoInfos[i].EmbeddedSubs = append([]backend2.EmbeddedSubInfo{}, in.OneVideoInfos[i].EmbeddedSubs...)
		out.OneVideoInfos[i].SubUrlList = nil
		out.OneVideoInfos[i].VideoUrl = ""
	}

	return &out
}
