package video_list_helper

import (
	"os"
	"sync"
)

// PosterEntry 海报缓存条目：物理路径 + 原图修改时间。
// 修改时间只用于缩略图 URL 破浏览器缓存，原图被替换后前端会拿到新地址
type PosterEntry struct {
	FPath   string // 空串表示确认没有海报
	ModUnix int64
}

// PosterCache 海报物理路径缓存。
// 一次海报查找最多要 18 次 os.Stat（6 种命名 × 3 种扩展名），网络挂载下每次都是跨网 IO，
// 列表接口和卡片请求复用同一份结果
type PosterCache struct {
	lock  sync.RWMutex
	paths map[string]PosterEntry // key: videoFPath / rootDirPath
}

func NewPosterCache() *PosterCache {
	return &PosterCache{
		paths: make(map[string]PosterEntry),
	}
}

// Get 返回缓存里的海报条目，第二个返回值表示是否命中（命中空路径表示确认没有海报）
func (c *PosterCache) Get(key string) (PosterEntry, bool) {
	c.lock.RLock()
	defer c.lock.RUnlock()
	entry, hit := c.paths[key]
	return entry, hit
}

// Set 记下海报路径，顺带 stat 一次拿到修改时间并返回完整条目
func (c *PosterCache) Set(key string, posterFPath string) PosterEntry {

	entry := PosterEntry{FPath: posterFPath}
	if posterFPath != "" {
		if info, err := os.Stat(posterFPath); err == nil {
			entry.ModUnix = info.ModTime().Unix()
		}
	}

	c.lock.Lock()
	defer c.lock.Unlock()
	c.paths[key] = entry

	return entry
}

func (c *PosterCache) Clear() {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.paths = make(map[string]PosterEntry)
}
