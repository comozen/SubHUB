package v1

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/danmaku"
	"github.com/comozen/SubHUB/pkg/decode"
	"github.com/comozen/SubHUB/pkg/mix_media_info"
	"github.com/comozen/SubHUB/pkg/settings"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// danmaku search — searches for danmaku candidates based on video file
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

	mmi, mmiErr := mix_media_info.GetMixMediaInfo(cb.fileDownloader.MediaInfoDealers, req.VideoFPath, req.IsMovie)
	if mmiErr != nil {
		err = mmiErr
		return
	}
	keywords := buildDanmakuKeywords(mmi, req.VideoFPath, req.IsMovie)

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
	c.JSON(http.StatusOK, map[string]interface{}{
		"keywords":   keywords,
		"candidates": deduped,
	})
}

func buildDanmakuKeywords(mmi *models.MediaInfo, videoFPath string, isMovie bool) []string {
	var kw []string
	if !isMovie {
		ptn, err := decode.GetVideoInfoFromFileName(videoFPath)
		if err == nil && ptn.Season > 0 {
			if mmi.TitleCn != "" {
				kw = append(kw, mmi.TitleCn)
			}
			return kw
		}
	}
	if mmi.TitleCn != "" {
		kw = append(kw, mmi.TitleCn)
	}
	if mmi.TitleEn != "" && mmi.TitleEn != mmi.TitleCn {
		kw = append(kw, mmi.TitleEn)
	}
	return kw
}

// danmaku download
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
	cb.log.Infof("DanmakuDownload start id=%d", record.ID)

	dao.GetDb().Model(&record).Update("status", models.TaskStatusRunning)

	ts := danmaku.NewTencentSource(cb.log)
	result, err := ts.Danmaku(ctx, req.EpisodeID)
	if err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status":        models.TaskStatusFailed,
			"error_message": err.Error(),
		})
		cb.log.Errorf("DanmakuDownload failed id=%d: %v", record.ID, err)
		return
	}

	converter := danmaku.NewASSConverter()
	ds := settings.Get().Danmaku
	if ds != nil {
		if ds.ASS.Font != "" {
			converter.FontName = ds.ASS.Font
		}
		if ds.ASS.FontSize > 0 {
			converter.FontSize = ds.ASS.FontSize
		}
		if ds.ASS.LineCount > 0 {
			converter.LineCount = ds.ASS.LineCount
		}
		if ds.ASS.Speed > 0 {
			converter.ScrollSpeed = ds.ASS.Speed
		}
	}
	assData, err := converter.Convert(result.Items)
	if err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status":        models.TaskStatusFailed,
			"error_message": err.Error(),
		})
		return
	}

	videoDir := filepath.Dir(record.VideoFPath)
	videoBase := strings.TrimSuffix(filepath.Base(record.VideoFPath), filepath.Ext(record.VideoFPath))
	assPath := filepath.Join(videoDir, videoBase+".chs["+ts.ProviderID()+"_danmu].ass")
	if err = danmaku.WriteAtomically(assPath, assData); err != nil {
		dao.GetDb().Model(&record).Updates(map[string]interface{}{
			"status":        models.TaskStatusFailed,
			"error_message": err.Error(),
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
		"status":        models.TaskStatusDone,
		"error_message": fmt.Sprintf("弹幕 %d 条%s", len(result.Items), segMsg),
	})
	cb.log.Infof("DanmakuDownload done id=%d items=%d", record.ID, len(result.Items))
}