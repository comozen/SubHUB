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

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/danmaku"
	"github.com/comozen/SubHUB/pkg/decode"
	"github.com/comozen/SubHUB/pkg/settings"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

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
	ts := danmaku.NewTencentSource(cb.log)
	var candidates []danmaku.SearchCandidate
	for _, kw := range keywords {
		results, sErr := ts.Search(context.Background(), kw)
		if sErr != nil {
			cb.log.Warnf("danmaku search key=%q err=%v", kw, sErr)
			continue
		}
		candidates = append(candidates, results...)
	}
	seen := map[string]bool{}
	var deduped []danmaku.SearchCandidate
	for _, c := range candidates {
		if !seen[c.ID] {
			seen[c.ID] = true
			deduped = append(deduped, c)
		}
	}

	// 打分排序：标题相似度 + 年份，过滤不相关候选
	refTitle, refSeason, refYear := danmakuRef(req.VideoFPath, req.IsMovie)
	var scored []danmaku.SearchCandidate
	for _, c := range deduped {
		if req.IsMovie {
			c.Score = danmaku.ScoreMovie(refTitle, refYear, c)
		} else {
			c.Score = danmaku.ScoreSeason(refTitle, refSeason, refYear, c)
		}
		if c.Score >= danmaku.CandidateFloor {
			scored = append(scored, c)
		}
	}
	sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })

	c.JSON(http.StatusOK, map[string]interface{}{
		"keywords":   keywords,
		"candidates": scored,
	})
}

// danmakuRef 从文件名/路径提取参考标题、季名、年份用于打分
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

var yearRe = regexp.MustCompile(`\((\d{4})\)`)

func danmakuKeywords(videoFPath string, isMovie bool) []string {
	baseName := filepath.Base(videoFPath)
	ptn, err := decode.GetVideoInfoFromFileName(baseName)
	if err == nil && ptn.Title != "" {
		return []string{ptn.Title}
	}
	return []string{strings.TrimSuffix(baseName, filepath.Ext(baseName))}
}

func (cb *ControllerBase) DownloadDanmaku(c *gin.Context) {
	var err error
	defer func() { cb.ErrorProcess(c, "DownloadDanmaku", err) }()

	var req struct {
		VideoFPath  string `json:"video_f_path"`
		CandidateID string `json:"candidate_id"`
		EpisodeID   string `json:"episode_id"`
	}
	if err = c.ShouldBindJSON(&req); err != nil {
		return
	}
	if !pkg.IsFile(req.VideoFPath) {
		err = fmt.Errorf("video file not exist: %s", req.VideoFPath)
		return
	}
	if ds := settings.Get().Danmaku; ds == nil || !ds.Enabled {
		err = fmt.Errorf("danmaku not enabled")
		return
	}
	if req.CandidateID == "" || req.EpisodeID == "" {
		err = fmt.Errorf("candidate_id and episode_id required")
		return
	}

	record := models.TaskRecord{
		Kind:       models.TaskKindDanmaku,
		VideoFPath: req.VideoFPath,
		VideoName:  filepath.Base(req.VideoFPath),
		MovieDir:   filepath.Base(filepath.Dir(req.VideoFPath)),
		Status:     models.TaskStatusPending,
	}
	if dbErr := dao.GetDb().Create(&record).Error; dbErr != nil {
		err = dbErr
		return
	}
	go cb.runDanmakuDownload(record, req)
	c.JSON(http.StatusOK, backend2.ReplyTaskAccepted{TaskID: record.ID, Status: record.Status})
}

func (cb *ControllerBase) runDanmakuDownload(record models.TaskRecord, req struct {
	VideoFPath  string `json:"video_f_path"`
	CandidateID string `json:"candidate_id"`
	EpisodeID   string `json:"episode_id"`
}) {
	ctx := context.Background()
	cb.log.Infof("DanmakuDownload start id=%d candidate=%s", record.ID, req.CandidateID)
	dao.GetDb().Model(&record).Update("status", models.TaskStatusRunning)

	ts := danmaku.NewTencentSource(cb.log)

	// 解析视频集号，从候选的剧集列表中匹配正确的 vid
	episodeVid := req.EpisodeID
	ptn, ptnErr := decode.GetVideoInfoFromFileName(filepath.Base(req.VideoFPath))
	if ptnErr == nil && ptn.Episode > 0 {
		episodes, epErr := ts.Episodes(ctx, req.CandidateID)
		if epErr != nil {
			cb.log.Warnf("DanmakuDownload episodes fetch failed: %v", epErr)
		} else {
			for _, ep := range episodes {
				if ep.Number == ptn.Episode {
					episodeVid = ep.ID
					cb.log.Infof("DanmakuDownload matched episode %d -> vid=%s", ptn.Episode, episodeVid)
					break
				}
			}
			if episodeVid == req.EpisodeID {
				cb.log.Warnf("DanmakuDownload no episode matched number=%d, using candidate id as fallback", ptn.Episode)
			}
		}
	}

	result, err := ts.Danmaku(ctx, episodeVid)
	if err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		cb.log.Errorf("DanmakuDownload failed id=%d: %v", record.ID, err)
		return
	}

	converter := danmaku.NewASSConverter()
	ds := settings.Get().Danmaku
	if ds != nil {
		if ds.ASS.Font != "" { converter.FontName = ds.ASS.Font }
		if ds.ASS.FontSize > 0 { converter.FontSize = ds.ASS.FontSize }
		if ds.ASS.LineCount > 0 { converter.LineCount = ds.ASS.LineCount }
		if ds.ASS.Speed > 0 { converter.ScrollSpeed = ds.ASS.Speed }
	}
	assData, err := converter.Convert(result.Items)
	if err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		return
	}

	videoDir := filepath.Dir(record.VideoFPath)
	videoBase := strings.TrimSuffix(filepath.Base(record.VideoFPath), filepath.Ext(record.VideoFPath))
	assPath := filepath.Join(videoDir, videoBase+".chs["+ts.ProviderID()+"_danmu].ass")
	if err = danmaku.WriteAtomically(assPath, assData); err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status": models.TaskStatusFailed, "error_message": err.Error(),
		})
		return
	}

	cb.videoListHelper.RefreshOneVideoSubs(record.VideoFPath)
	go cb.downloader.RefreshMediaServerOneVideoSubList(record.VideoFPath)

	segMsg := ""
	if result.SegmentFailed > 0 {
		segMsg = fmt.Sprintf(" (%d/%d 分段失败)", result.SegmentFailed, result.SegmentTotal)
	}
	dao.GetDb().Model(&record).Updates(map[string]interface{}{
		"status": models.TaskStatusDone, "error_message": fmt.Sprintf("弹幕 %d 条%s", len(result.Items), segMsg),
	})
	cb.log.Infof("DanmakuDownload done id=%d items=%d", record.ID, len(result.Items))
}