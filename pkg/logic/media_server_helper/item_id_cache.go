package media_server_helper

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/strcut_json"
	"github.com/comozen/SubHUB/pkg/types/media_server"
)

// 媒体服务器内部路径和本程序看到的物理路径前缀不同（smb://host/media 与 /Volumes/media），
// 所以只取路径尾部做键。电影库根目录名可能不同（Movie 与 movies），尾三段会错位，
// 因此尾三段未命中时再用尾两段兜底；出现重复键的条目按未命中处理。
const (
	itemIDKeyTailSegments         = 3
	itemIDKeyTailSegmentsFallback = 2
)

const itemIDCacheFileName = "media_server_item_ids.json"

// 缓存按 kind + 地址 失效，换服务器或换地址后不会串用旧的 item id
type itemIDCacheFile struct {
	Kind         string            `json:"kind"`
	AddressURL   string            `json:"address_url"`
	EntriesTail3 map[string]string `json:"entries_tail3"`
	EntriesTail2 map[string]string `json:"entries_tail2"`
}

var itemIDCache = struct {
	sync.RWMutex
	loaded     bool
	kind       string
	addressURL string
	entries    map[string]string
}{entries: make(map[string]string)}

// RebuildItemIDCache 整库拉一次媒体服务器的视频条目，把 物理路径 -- item id 记入缓存
func (m *MediaServerHelper) RebuildItemIDCache(ms *settings.MediaServerSettings) error {

	if m == nil || m.api == nil || ms == nil || ms.Enable == false {
		return nil
	}

	items, err := m.api.ListRecentItems(ms, ms.MaxRequestVideoNumber)
	if err != nil {
		return err
	}

	tail3, tail2 := buildItemIDEntries(items.Items)
	if len(tail3.ambiguous)+len(tail2.ambiguous) > 0 {
		m.log.Warningln("RebuildItemIDCache, ambiguous paths skipped:", len(tail3.ambiguous)+len(tail2.ambiguous))
	}

	cacheFileFPath, err := itemIDCacheFileFPath()
	if err != nil {
		return err
	}
	if err = strcut_json.ToFile(cacheFileFPath, itemIDCacheFile{
		Kind:         ms.NormalizeKind(),
		AddressURL:   ms.AddressUrl,
		EntriesTail3: tail3.entries,
		EntriesTail2: tail2.entries,
	}); err != nil {
		return err
	}

	itemIDCache.Lock()
	itemIDCache.entries = mergedEntries(tail3.entries, tail2.entries)
	itemIDCache.kind = ms.NormalizeKind()
	itemIDCache.addressURL = ms.AddressUrl
	itemIDCache.loaded = true
	itemIDCache.Unlock()

	m.log.Infoln("RebuildItemIDCache", len(tail3.entries), len(tail2.entries))

	return nil
}

type itemIDEntries struct {
	entries   map[string]string
	ambiguous map[string]struct{}
}

func newItemIDEntries() itemIDEntries {
	return itemIDEntries{
		entries:   make(map[string]string),
		ambiguous: make(map[string]struct{}),
	}
}

func (e *itemIDEntries) add(key, id string) {
	if key == "" {
		return
	}
	if _, bok := e.ambiguous[key]; bok {
		return
	}
	if oldID, bok := e.entries[key]; bok {
		if oldID != id {
			delete(e.entries, key)
			e.ambiguous[key] = struct{}{}
		}
		return
	}
	e.entries[key] = id
}

// buildItemIDEntries 同时建立尾三段与尾两段两套键；重复的键说明无法区分是哪一条，整条丢弃
func buildItemIDEntries(items []media_server.RecentlyItem) (itemIDEntries, itemIDEntries) {
	tail3 := newItemIDEntries()
	tail2 := newItemIDEntries()
	for _, item := range items {
		if item.Id == "" || item.Path == "" {
			continue
		}
		tail3.add(itemIDKey(item.Path, itemIDKeyTailSegments), item.Id)
		tail2.add(itemIDKey(item.Path, itemIDKeyTailSegmentsFallback), item.Id)
	}
	return tail3, tail2
}

// mergedEntries 把两套键合到同一个查询表，尾三段键带前缀避免与尾两段键冲突
func mergedEntries(tail3, tail2 map[string]string) map[string]string {
	merged := make(map[string]string, len(tail3)+len(tail2))
	for key, id := range tail3 {
		merged["3|"+key] = id
	}
	for key, id := range tail2 {
		merged["2|"+key] = id
	}
	return merged
}

// MergeRecentItemIDs 拉最近 limit 条条目合并进现有缓存，旧条目保留；新入库的条目按创建时间排在最前
func (m *MediaServerHelper) MergeRecentItemIDs(ms *settings.MediaServerSettings, limit int) error {

	if m == nil || m.api == nil || ms == nil || ms.Enable == false {
		return nil
	}

	items, err := m.api.ListRecentItems(ms, limit)
	if err != nil {
		return err
	}
	newTail3, newTail2 := buildItemIDEntries(items.Items)

	cacheFileFPath, err := itemIDCacheFileFPath()
	if err != nil {
		return err
	}

	tail3 := make(map[string]string)
	tail2 := make(map[string]string)
	if pkg.IsFile(cacheFileFPath) == true {
		var cacheFile itemIDCacheFile
		if err = strcut_json.ToStruct(cacheFileFPath, &cacheFile); err == nil &&
			cacheFile.Kind == ms.NormalizeKind() && cacheFile.AddressURL == ms.AddressUrl {
			tail3 = cacheFile.EntriesTail3
			tail2 = cacheFile.EntriesTail2
		}
	}
	if tail3 == nil {
		tail3 = make(map[string]string)
	}
	if tail2 == nil {
		tail2 = make(map[string]string)
	}
	for key, id := range newTail3.entries {
		tail3[key] = id
	}
	for key, id := range newTail2.entries {
		tail2[key] = id
	}

	if err = strcut_json.ToFile(cacheFileFPath, itemIDCacheFile{
		Kind:         ms.NormalizeKind(),
		AddressURL:   ms.AddressUrl,
		EntriesTail3: tail3,
		EntriesTail2: tail2,
	}); err != nil {
		return err
	}

	itemIDCache.Lock()
	itemIDCache.entries = mergedEntries(tail3, tail2)
	itemIDCache.kind = ms.NormalizeKind()
	itemIDCache.addressURL = ms.AddressUrl
	itemIDCache.loaded = true
	itemIDCache.Unlock()

	m.log.Infoln("MergeRecentItemIDs", len(newTail3.entries), len(newTail2.entries))
	return nil
}

func (m *MediaServerHelper) lookupItemID(ms *settings.MediaServerSettings, videoFPath string) (string, bool) {

	kind := ms.NormalizeKind()

	itemIDCache.RLock()
	if itemIDCache.loaded == true && itemIDCache.kind == kind && itemIDCache.addressURL == ms.AddressUrl {
		itemID, bok := lookupInEntries(itemIDCache.entries, videoFPath)
		itemIDCache.RUnlock()
		return itemID, bok
	}
	itemIDCache.RUnlock()

	itemIDCache.Lock()
	defer itemIDCache.Unlock()
	if itemIDCache.loaded == false || itemIDCache.kind != kind || itemIDCache.addressURL != ms.AddressUrl {
		itemIDCache.entries = m.loadItemIDCacheFromFile(ms)
		itemIDCache.kind = kind
		itemIDCache.addressURL = ms.AddressUrl
		itemIDCache.loaded = true
	}

	return lookupInEntries(itemIDCache.entries, videoFPath)
}

func lookupInEntries(entries map[string]string, videoFPath string) (string, bool) {
	if itemID, bok := entries["3|"+itemIDKey(videoFPath, itemIDKeyTailSegments)]; bok {
		return itemID, true
	}
	if itemID, bok := entries["2|"+itemIDKey(videoFPath, itemIDKeyTailSegmentsFallback)]; bok {
		return itemID, true
	}
	return "", false
}

func (m *MediaServerHelper) loadItemIDCacheFromFile(ms *settings.MediaServerSettings) map[string]string {

	entries := make(map[string]string)

	cacheFileFPath, err := itemIDCacheFileFPath()
	if err != nil {
		m.log.Warningln("loadItemIDCacheFromFile", err)
		return entries
	}
	if pkg.IsFile(cacheFileFPath) == false {
		return entries
	}

	var cacheFile itemIDCacheFile
	if err = strcut_json.ToStruct(cacheFileFPath, &cacheFile); err != nil {
		m.log.Warningln("loadItemIDCacheFromFile", cacheFileFPath, err)
		return entries
	}
	if cacheFile.Kind != ms.NormalizeKind() || cacheFile.AddressURL != ms.AddressUrl {
		m.log.Infoln("loadItemIDCacheFromFile, cache belongs to another media server, skip")
		return entries
	}

	return mergedEntries(cacheFile.EntriesTail3, cacheFile.EntriesTail2)
}

func itemIDKey(videoFPath string, tailSegments int) string {

	segments := make([]string, 0, 8)
	for _, one := range strings.Split(filepath.ToSlash(videoFPath), "/") {
		if one != "" {
			segments = append(segments, strings.ToLower(one))
		}
	}
	if len(segments) == 0 {
		return ""
	}
	if len(segments) > tailSegments {
		segments = segments[len(segments)-tailSegments:]
	}

	return strings.Join(segments, "/")
}

func itemIDCacheFileFPath() (string, error) {

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return "", err
	}

	return filepath.Join(cacheCenterFolder, itemIDCacheFileName), nil
}
