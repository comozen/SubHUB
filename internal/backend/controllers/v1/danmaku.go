package v1

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/danmaku"
	"github.com/comozen/SubHUB/pkg/decode"
	"github.com/comozen/SubHUB/pkg/filter"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/taskqueue"
	"github.com/gin-gonic/gin"
)

// 按站串行、跨站并行的下载队列（进程级单例）
var danmakuQueue = taskqueue.NewKeyed()

type danmakuSiteResult struct {
	ProviderID string                   `json:"provider_id"`
	Name       string                   `json:"name"`
	Candidate  *danmaku.SearchCandidate `json:"candidate"` // 最佳匹配，nil=无匹配
	Error      string                   `json:"error,omitempty"`
}

// SearchDanmaku 向所有已开启站点并发搜索，每站返回一条最佳匹配。
func (cb *ControllerBase) SearchDanmaku(c *gin.Context) {
	var err error
	defer func() { cb.ErrorProcess(c, "SearchDanmaku", err) }()

	var req struct {
		VideoFPath string `json:"video_f_path"`
		IsMovie    bool   `json:"is_movie"`
	}
	if err = c.ShouldBindJSON(&req); err != nil {
		return
	}
	if !pkg.IsFile(req.VideoFPath) {
		c.JSON(http.StatusOK, map[string]interface{}{"error": "视频文件不存在"})
		return
	}
	ds := settings.Get().Danmaku
	if ds == nil || !ds.Enabled {
		c.JSON(http.StatusOK, map[string]interface{}{"error": "弹幕搜索未启用"})
		return
	}

	keywords := danmakuKeywords(req.VideoFPath, req.IsMovie)
	refTitle, refSeason, refYear := danmakuRef(req.VideoFPath, req.IsMovie)
	sources := danmaku.EnabledSources(cb.log)

	results := make([]danmakuSiteResult, len(sources))
	var wg sync.WaitGroup
	for i, src := range sources {
		wg.Add(1)
		go func(i int, src danmaku.Source) {
			defer wg.Done()
			r := danmakuSiteResult{ProviderID: src.ProviderID(), Name: src.Name()}
			var cands []danmaku.SearchCandidate
			for _, kw := range keywords {
				got, sErr := src.Search(context.Background(), kw)
				if sErr != nil {
					cb.log.Warnf("danmaku search site=%s key=%q err=%v", src.Name(), kw, sErr)
					r.Error = sErr.Error()
					continue
				}
				cands = append(cands, got...)
			}
			seen := map[string]bool{}
			var best *danmaku.SearchCandidate
			for _, cd := range cands {
				if seen[cd.ID] {
					continue
				}
				seen[cd.ID] = true
				if req.IsMovie {
					cd.Score = danmaku.ScoreMovie(refTitle, refYear, cd)
				} else {
					cd.Score = danmaku.ScoreSeason(refTitle, refSeason, refYear, cd)
				}
				if cd.Score >= danmaku.CandidateFloor && (best == nil || cd.Score > best.Score) {
					cc := cd
					best = &cc
				}
			}
			r.Candidate = best
			results[i] = r
		}(i, src)
	}
	wg.Wait()

	// 匹配上的站点优先展示，组内保持配置顺序
	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Candidate != nil && results[j].Candidate == nil
	})

	c.JSON(http.StatusOK, map[string]interface{}{
		"keywords": keywords,
		"sites":    results,
	})
}

func danmakuKeywords(videoFPath string, isMovie bool) []string {
	baseName := filepath.Base(videoFPath)
	ptn, err := decode.GetVideoInfoFromFileName(baseName)
	if err == nil && ptn.Title != "" {
		return []string{ptn.Title}
	}
	return []string{strings.TrimSuffix(baseName, filepath.Ext(baseName))}
}

var yearRe = regexp.MustCompile(`\((\d{4})\)`)

func danmakuRef(videoFPath string, isMovie bool) (title, season string, year int) {
	ptn, err := decode.GetVideoInfoFromFileName(filepath.Base(videoFPath))
	if err == nil {
		title = ptn.Title
		if ptn.Season > 0 {
			season = fmt.Sprintf("Season %d", ptn.Season)
		}
		year = ptn.Year
	}
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(videoFPath), filepath.Ext(videoFPath))
	}
	if year == 0 {
		if m := yearRe.FindStringSubmatch(videoFPath); m != nil {
			year, _ = strconv.Atoi(m[1])
		}
	}
	return
}

// DownloadDanmaku 受理下载：单个或多个本地视频，映射到选定站的剧集后按站入队。
func (cb *ControllerBase) DownloadDanmaku(c *gin.Context) {
	var err error
	defer func() { cb.ErrorProcess(c, "DownloadDanmaku", err) }()

	var req struct {
		ProviderID  string   `json:"provider_id"`
		CandidateID string   `json:"candidate_id"`
		VideoFPaths []string `json:"video_f_paths"`
	}
	if err = c.ShouldBindJSON(&req); err != nil {
		return
	}
	if req.ProviderID == "" || req.CandidateID == "" || len(req.VideoFPaths) == 0 {
		err = fmt.Errorf("provider_id, candidate_id, video_f_paths required")
		return
	}
	src := danmaku.SourceByProvider(cb.log, req.ProviderID)
	if src == nil {
		err = fmt.Errorf("unknown provider: %s", req.ProviderID)
		return
	}
	for _, p := range req.VideoFPaths {
		if !pkg.IsFile(p) {
			err = fmt.Errorf("video file not exist: %s", p)
			return
		}
	}

	// 一次拉取选定站的剧集列表，供本地集号映射
	episodes, epErr := src.Episodes(context.Background(), req.CandidateID)
	if epErr != nil {
		err = epErr
		return
	}

	var taskIDs []uint
	for _, path := range req.VideoFPaths {
		epID := matchSourceEpisode(episodes, path)
		if epID == "" {
			cb.log.Warnf("danmaku no source episode for %s", path)
			continue
		}
		record := models.TaskRecord{
			Kind:       models.TaskKindDanmaku,
			VideoFPath: path,
			VideoName:  filepath.Base(path),
			MovieDir:   filepath.Base(filepath.Dir(path)),
			SourceSite: src.Name(),
			Status:     models.TaskStatusPending,
		}
		if dbErr := dao.GetDb().Create(&record).Error; dbErr != nil {
			err = dbErr
			return
		}
		taskIDs = append(taskIDs, record.ID)
		rid, pid, cid, eid, vpath := record.ID, req.ProviderID, req.CandidateID, epID, path
		danmakuQueue.Submit(req.ProviderID, func() {
			cb.runDanmakuDownload(rid, pid, cid, eid, vpath)
		})
	}
	c.JSON(http.StatusOK, map[string]interface{}{"task_ids": taskIDs, "status": "pending"})
}

// matchSourceEpisode 用本地文件集号匹配源剧集；电影/无集号取首集
func matchSourceEpisode(episodes []danmaku.Episode, videoFPath string) string {
	if len(episodes) == 0 {
		return ""
	}
	ptn, err := decode.GetVideoInfoFromFileName(filepath.Base(videoFPath))
	want := 0
	if err == nil {
		want = ptn.Episode
	}
	if want > 0 {
		for _, ep := range episodes {
			if ep.Number == want {
				return ep.ID
			}
		}
	}
	return episodes[0].ID
}

func (cb *ControllerBase) runDanmakuDownload(recordID uint, providerID, candidateID, episodeID, videoFPath string) {
	ctx := context.Background()
	cb.log.Infof("DanmakuDownload start id=%d site=%s ep=%s", recordID, providerID, episodeID)
	dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Update("status", models.TaskStatusRunning)

	src := danmaku.SourceByProvider(cb.log, providerID)
	if src == nil {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": "unknown provider",
		})
		return
	}
	result, err := src.Danmaku(ctx, episodeID)
	if err != nil {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		cb.log.Errorf("DanmakuDownload failed id=%d: %v", recordID, err)
		return
	}
	// 0 条不写空文件：该站可能暂无弹幕，标失败便于日后重试
	if len(result.Items) == 0 {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": "该站未获取到弹幕（可能暂无弹幕），未生成文件",
		})
		cb.log.Warnf("DanmakuDownload id=%d site=%s ep=%s: 0 items, skip write", recordID, providerID, episodeID)
		return
	}

	converter := danmaku.NewASSConverter()
	if ds := settings.Get().Danmaku; ds != nil {
		if ds.ASS.FontSize > 0 {
			converter.FontSize = ds.ASS.FontSize
		}
		if ds.ASS.LineCount > 0 {
			converter.LineCount = ds.ASS.LineCount
		}
		if ds.ASS.Speed > 0 {
			converter.ScrollSpeed = ds.ASS.Speed
		}
		converter.Opacity = ds.ASS.Opacity
	}
	assData, err := converter.Convert(result.Items)
	if err != nil {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		return
	}

	// 条目过少时生成的 ASS 小于列表过滤线，写了也看不到，直接不落盘
	if len(assData) < filter.MinListFileSize {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusSkipped, "error_message": "",
			"result_message": fmt.Sprintf("条目过少未落盘（仅 %d 条）", len(result.Items)),
		})
		cb.log.Warnf("DanmakuDownload id=%d site=%s ep=%s: %d items, ass %d bytes, skip write",
			recordID, providerID, episodeID, len(result.Items), len(assData))
		return
	}

	videoDir := filepath.Dir(videoFPath)
	videoBase := strings.TrimSuffix(filepath.Base(videoFPath), filepath.Ext(videoFPath))
	assPath := filepath.Join(videoDir, videoBase+".chs["+providerID+"_danmu].ass")
	if err = danmaku.WriteAtomically(assPath, assData); err != nil {
		dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		return
	}

	cb.videoListHelper.RefreshOneVideoSubs(videoFPath)
	go cb.downloader.RefreshMediaServerOneVideoSubList(videoFPath)

	segMsg := ""
	if result.SegmentFailed > 0 {
		segMsg = fmt.Sprintf(" (%d/%d 分段失败)", result.SegmentFailed, result.SegmentTotal)
	}
	dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
		"status": models.TaskStatusDone, "error_message": fmt.Sprintf("弹幕 %d 条%s", len(result.Items), segMsg),
	})
	cb.log.Infof("DanmakuDownload done id=%d items=%d", recordID, len(result.Items))
}
