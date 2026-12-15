package v1

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/ffmpeg_helper"
	"github.com/comozen/SubHUB/pkg/path_helper"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/translate_eval"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// ListTasks 任务列表，按 id 倒序分页；before_id 取更早的一页，kind 可过滤任务类型
func (cb *ControllerBase) ListTasks(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "ListTasks", err)
	}()

	const defaultLimit = 50
	const maxLimit = 200

	limit := defaultLimit
	if v, perr := strconv.Atoi(c.Query("limit")); perr == nil && v > 0 {
		limit = v
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	query := dao.GetDb().Model(&models.TaskRecord{})
	if beforeID, perr := strconv.ParseUint(c.Query("before_id"), 10, 64); perr == nil && beforeID > 0 {
		query = query.Where("id < ?", beforeID)
	}
	switch c.Query("kind") {
	case "":
	case models.TaskKindTranslate:
		// 旧数据没有 Kind 字段，翻译过滤要带上空值
		query = query.Where("(kind = ? OR kind = '')", models.TaskKindTranslate)
	case models.TaskKindTimelineFix:
		query = query.Where("kind = ?", models.TaskKindTimelineFix)
	case models.TaskKindDanmaku:
		query = query.Where("kind = ?", models.TaskKindDanmaku)
	default:
		c.JSON(http.StatusOK, backend2.ReplyTaskList{Tasks: make([]backend2.ReplyTaskRecord, 0)})
		return
	}

	var records []models.TaskRecord
	err = query.Order("id desc").Limit(limit + 1).Find(&records).Error
	if err != nil {
		return
	}
	hasMore := len(records) > limit
	if hasMore {
		records = records[:limit]
	}

	out := make([]backend2.ReplyTaskRecord, 0, len(records))
	for _, record := range records {
		kind := record.Kind
		if kind == "" {
			// 旧数据没有 Kind 字段，全部是翻译任务
			kind = models.TaskKindTranslate
		}
		subName := ""
		if record.SubFPath != "" {
			subName = filepath.Base(record.SubFPath)
		}
		out = append(out, backend2.ReplyTaskRecord{
			ID:               record.ID,
			Kind:             kind,
			VideoName:        record.VideoName,
			VideoFPath:       record.VideoFPath,
			SubFPath:         record.SubFPath,
			SubName:          subName,
			SourceSite:       record.SourceSite,
			PosterUrl:        cb.getRecordPosterUrl(record.VideoFPath),
			SourceLang:       record.SourceLang,
			TargetLang:       record.TargetLang,
			Model:            record.ModelName,
			CueCount:         record.CueCount,
			PromptTokens:     record.PromptTokens,
			CompletionTokens: record.CompletionTokens,
			Status:           record.Status,
			Stage:            record.Stage,
			TotalCues:        record.TotalCues,
			DoneCues:         record.DoneCues,
			BatchSize:        record.BatchSize,
			ErrorMessage:     record.ErrorMessage,
			ResultMessage:    record.ResultMessage,
			CreatedAt:        record.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, backend2.ReplyTaskList{Tasks: out, HasMore: hasMore})
}

// TaskCompare 读回源字幕与译文，按顺序对齐后返回中英对照。
// 旧记录没存源字幕时，导出要扫整个视频文件，所以放到后台补缓存，前端轮询等它就绪。
func (cb *ControllerBase) TaskCompare(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "TaskCompare", err)
	}()

	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return
	}

	var record models.TaskRecord
	err = dao.GetDb().First(&record, recordID).Error
	if err != nil {
		return
	}

	// 译文是 ASS 双语时，中英都在这一个文件里，不依赖源字幕缓存
	if strings.HasSuffix(strings.ToLower(record.SubFPath), ".ass") {
		var assBytes []byte
		assBytes, err = os.ReadFile(record.SubFPath)
		if err != nil {
			return
		}

		var bilingual []translate_eval.BilingualCue
		bilingual, err = translate_eval.ParseBilingualAss(string(assBytes))
		if err != nil {
			return
		}

		cues := make([]backend2.TranslateCompareCue, 0, len(bilingual))
		for _, oneCue := range bilingual {
			cues = append(cues, backend2.TranslateCompareCue{
				Start:  oneCue.Start,
				End:    oneCue.End,
				Source: oneCue.English,
				Target: oneCue.Chinese,
			})
		}

		c.JSON(http.StatusOK, backend2.ReplyTaskCompare{
			VideoName:  record.VideoName,
			SourceLang: record.SourceLang,
			TargetLang: record.TargetLang,
			Status:     backend2.CompareStatusReady,
			Cues:       cues,
		})
		return
	}

	if record.SourceSubContent == "" {
		if _, loaded := preparingCompare.LoadOrStore(record.ID, struct{}{}); loaded == false {
			go cb.ensureSourceSub(record.ID, record.VideoFPath, record.StreamIndex)
		}
		c.JSON(http.StatusOK, backend2.ReplyTaskCompare{
			VideoName:  record.VideoName,
			SourceLang: record.SourceLang,
			TargetLang: record.TargetLang,
			Status:     backend2.CompareStatusPreparing,
		})
		return
	}

	var sourceCues []translate_eval.Cue
	sourceCues, err = translate_eval.ParseSrt(record.SourceSubContent)
	if err != nil {
		return
	}

	var targetBytes []byte
	targetBytes, err = os.ReadFile(record.SubFPath)
	if err != nil {
		return
	}

	var targetCues []translate_eval.Cue
	targetCues, err = translate_eval.ParseSrt(string(targetBytes))
	if err != nil {
		return
	}

	cues := make([]backend2.TranslateCompareCue, 0, len(sourceCues))
	for i := range sourceCues {
		oneCue := backend2.TranslateCompareCue{
			Start:  sourceCues[i].Start,
			End:    sourceCues[i].End,
			Source: sourceCues[i].Text,
		}
		if i < len(targetCues) {
			oneCue.Target = targetCues[i].Text
		}
		cues = append(cues, oneCue)
	}

	c.JSON(http.StatusOK, backend2.ReplyTaskCompare{
		VideoName:  record.VideoName,
		SourceLang: record.SourceLang,
		TargetLang: record.TargetLang,
		Status:     backend2.CompareStatusReady,
		Cues:       cues,
	})
}

// ensureSourceSub 给旧记录补上源字幕缓存，导出失败时前端会一直停在准备中，由用户重试
func (cb *ControllerBase) ensureSourceSub(recordID uint, videoFPath string, streamIndex int) {

	defer preparingCompare.Delete(recordID)

	srtContent, err := ffmpeg_helper.ExportEmbeddedSubContent(videoFPath, streamIndex)
	if err != nil {
		cb.log.Errorln("ensureSourceSub", recordID, err)
		return
	}

	err = dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).
		Update("source_sub_content", srtContent).Error
	if err != nil {
		cb.log.Errorln("ensureSourceSub.Update", recordID, err)
		return
	}

	cb.log.Infoln("ensureSourceSub done", recordID)
}

// getRecordPosterUrl 按视频路径所属的媒体库根目录找封面，电影取视频所在目录，剧集取剧集根目录
func (cb *ControllerBase) getRecordPosterUrl(videoFPath string) string {

	commonSettings := settings.Get().CommonSettings

	for _, moviePath := range commonSettings.MoviePaths {
		if strings.HasPrefix(videoFPath, moviePath) {
			return cb.posterUrl(cb.videoListHelper.GetMoviePoster(videoFPath), moviePath)
		}
	}

	for _, seriesPath := range commonSettings.SeriesPaths {
		if strings.HasPrefix(videoFPath, seriesPath) == false {
			continue
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(videoFPath, seriesPath), string(filepath.Separator))
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) == 0 || parts[0] == "" {
			return ""
		}
		seriesDir := filepath.Join(seriesPath, parts[0])
		return cb.posterUrl(cb.videoListHelper.GetSeriesPoster(seriesDir), seriesPath)
	}

	return ""
}

func (cb *ControllerBase) posterUrl(posterFPath, rootPath string) string {

	if posterFPath == "" {
		return ""
	}

	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), rootPath)
	if found == false {
		return ""
	}

	return path_helper.ChangePhysicalPathToSharePath(posterFPath, rootPath, desUrl)
}

// preparingCompare 避免前端轮询期间重复起导出任务
var preparingCompare sync.Map
