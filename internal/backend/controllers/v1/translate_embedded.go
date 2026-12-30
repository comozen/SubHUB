package v1

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/ffmpeg_helper"
	"github.com/comozen/SubHUB/pkg/local_http_proxy_server"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_translate"
	"github.com/comozen/SubHUB/pkg/taskqueue"
	"github.com/comozen/SubHUB/pkg/translate_eval"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// translateTasks 记录每条正在进行的翻译任务，用于终止
var translateTasks sync.Map // uint -> context.CancelFunc

// TranslateEmbeddedSub 受理一条内封字幕轨的 AI 翻译，立即返回记录 ID。
// 导出源字幕轨在 4K 文件上要扫描全片，耗时以分钟计，所以整条链路都放在后台。
func (cb *ControllerBase) TranslateEmbeddedSub(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "TranslateEmbeddedSub", err)
	}()

	req := backend2.ReqTranslateEmbedded{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	record, err := cb.acceptTranslate(req.VideoFPath, req.StreamIndex, req.OutputFormat)
	if err != nil {
		return
	}

	cb.log.Infoln("TranslateEmbeddedSub accepted", record.ID, record.VideoName, "stream", req.StreamIndex)

	c.JSON(http.StatusOK, backend2.ReplyTranslateEmbedded{
		RecordID: record.ID,
		Status:   record.Status,
	})
}

// acceptTranslate 落一条翻译任务并启动后台链路，HTTP 接口与入库自动翻译共用
func (cb *ControllerBase) acceptTranslate(videoFPath string, streamIndex int, outputFormat string) (models.TaskRecord, error) {

	aiSettings := settings.Get().AiSettings
	if aiSettings == nil || aiSettings.Enable == false {
		return models.TaskRecord{}, errors.New("AI 能力未启用，请先在设置里配置")
	}
	if aiSettings.BaseUrl == "" || aiSettings.Model == "" {
		return models.TaskRecord{}, errors.New("AI 接口地址或模型未配置")
	}

	// ffprobe 只读文件头，拿源语言不会卡住接口
	sourceLang := ""
	if subs, perr := ffmpeg_helper.ProbeEmbeddedSubs(videoFPath); perr == nil {
		for _, sub := range subs {
			if sub.Index == streamIndex {
				if sub.ReadOnly {
					return models.TaskRecord{}, errors.New("位图字幕轨只读，不支持翻译")
				}
				sourceLang = sub.Language
				break
			}
		}
	}

	// 之前导出的源字幕直接复用，避免重复扫描整个视频文件。
	// 按视频所在目录匹配，同一部电影换了片源也能命中；老记录没有目录字段时退回完整路径匹配。
	movieDir := filepath.Base(filepath.Dir(videoFPath))
	var reusedCues []translate_eval.Cue
	var lastRecord models.TaskRecord
	if ferr := dao.GetDb().
		Where("stream_index = ? AND source_sub_content <> '' AND (movie_dir = ? OR video_f_path = ?)",
			streamIndex, movieDir, videoFPath).
		Order("id desc").First(&lastRecord).Error; ferr == nil {
		if cues, perr := translate_eval.ParseSrt(lastRecord.SourceSubContent); perr == nil {
			reusedCues = cues
		}
	}

	record := models.TaskRecord{
		Kind:        models.TaskKindTranslate,
		VideoFPath:  videoFPath,
		VideoName:   filepath.Base(videoFPath),
		MovieDir:    movieDir,
		StreamIndex: streamIndex,
		SourceLang:  sourceLang,
		TargetLang:  "zh",
		ModelName:   aiSettings.Model,
		// 校时与翻译共用一个串行队列，真正开始执行时才切成 running
		Status:    models.TaskStatusPending,
		BatchSize: aiSettings.BatchSize,
	}
	if len(reusedCues) > 0 {
		record.TotalCues = len(reusedCues)
		record.CueCount = len(reusedCues)
		// 复用源字幕时把缓存文本一起带过来，否则对照会回退去重新导出
		record.SourceSubContent = lastRecord.SourceSubContent
	}
	if err := dao.GetDb().Create(&record).Error; err != nil {
		return models.TaskRecord{}, err
	}

	client := &translate_eval.LLMClient{
		Provider:  aiSettings.Provider,
		BaseUrl:   aiSettings.BaseUrl,
		APIKey:    aiSettings.APIKey,
		Model:     aiSettings.Model,
		ProxyUrl:  local_http_proxy_server.GetProxyUrl(),
		MaxTokens: aiSettings.MaxTokens,
	}

	ctx, cancel := context.WithCancel(context.Background())
	translateTasks.Store(record.ID, cancel)

	// 与校时任务共用串行队列：一次只跑一个，后面的按序等待
	taskqueue.Submit(func() {
		cb.runTranslate(ctx, record.ID, videoFPath, streamIndex, client, aiSettings.BatchSize, reusedCues, outputFormat)
	})

	return record, nil
}

// runTranslate 在后台完成导出、翻译与落盘，请求断开不影响它继续跑
func (cb *ControllerBase) runTranslate(ctx context.Context, recordID uint, videoFPath string, streamIndex int,
	client *translate_eval.LLMClient, batchSize int,
	reusedCues []translate_eval.Cue, outputFormat string) {

	db := dao.GetDb()
	defer translateTasks.Delete(recordID)

	updateRecord := func(values map[string]interface{}) {
		if err := db.Model(&models.TaskRecord{}).Where("id = ?", recordID).Updates(values).Error; err != nil {
			cb.log.Errorln("runTranslate.UpdateRecord", recordID, err)
		}
	}

	// 排队期间被终止或删除的任务直接跳过
	if ctx.Err() != nil {
		return
	}

	startStage := models.TranslateStageExporting
	if len(reusedCues) > 0 {
		startStage = models.TranslateStageAnalyzing
	}
	markResult := db.Model(&models.TaskRecord{}).
		Where("id = ? AND status = ?", recordID, models.TaskStatusPending).
		Updates(map[string]interface{}{
			"status": models.TaskStatusRunning,
			"stage":  startStage,
		})
	if markResult.Error != nil {
		cb.log.Errorln("runTranslate.MarkRunning", recordID, markResult.Error)
	}
	if markResult.RowsAffected == 0 {
		cb.log.Infoln("runTranslate skipped, task cancelled or deleted:", recordID)
		return
	}

	fail := func(reason string) {
		cb.log.Errorln("runTranslate", recordID, reason)
		updateRecord(map[string]interface{}{
			"status":        models.TaskStatusFailed,
			"error_message": reason,
		})
	}

	var sourceCues []translate_eval.Cue
	if len(reusedCues) > 0 {
		sourceCues = reusedCues
		cb.log.Infoln("runTranslate reuse exported subtitle", recordID, len(reusedCues), "cues")
	} else {
		srtContent, exportErr := ffmpeg_helper.ExportEmbeddedSubContent(videoFPath, streamIndex)
		if exportErr != nil {
			fail(exportErr.Error())
			return
		}

		sourceCues, exportErr = translate_eval.ParseSrt(srtContent)
		if exportErr != nil {
			fail(exportErr.Error())
			return
		}

		updateRecord(map[string]interface{}{
			"total_cues":         len(sourceCues),
			"cue_count":          len(sourceCues),
			"source_sub_content": srtContent,
		})
	}

	// 采样全片提取角色名/术语表，解决跨批次译名不一致。失败降级为空 brief，不阻塞翻译。
	updateRecord(map[string]interface{}{"stage": models.TranslateStageAnalyzing})
	brief, briefUsage, _ := translate_eval.GenerateBrief(ctx, client, sourceCues)
	if ctxErr := ctx.Err(); ctxErr != nil {
		updateRecord(map[string]interface{}{
			"status":            models.TaskStatusCancelled,
			"error_message":     "用户已终止",
			"prompt_tokens":     briefUsage.PromptTokens,
			"completion_tokens": briefUsage.CompletionTokens,
		})
		cb.log.Infoln("runTranslate cancelled during brief", recordID)
		return
	}
	updateRecord(map[string]interface{}{"stage": models.TranslateStageTranslating})

	strategy := sub_translate.StrategyByName("") // 默认直译；未来按设置切精译
	result, err := strategy.Translate(ctx, sub_translate.StrategyRequest{
		Client:     client,
		SourceCues: sourceCues,
		Brief:      &brief,
		BatchSize:  batchSize,
		Progress: func(doneCues int) {
			updateRecord(map[string]interface{}{"done_cues": doneCues})
		},
	})
	translated := result.Cues
	usage := result.Usage.Add(briefUsage)
	if len(result.Warnings) > 0 {
		cb.log.Warnln("runTranslate quality warnings", recordID, strategy.Name(), len(result.Warnings))
		const warnLogCap = 20
		for i, v := range result.Warnings {
			if i >= warnLogCap {
				cb.log.Warnf("runTranslate warnings truncated, %d more", len(result.Warnings)-warnLogCap)
				break
			}
			cb.log.Warnf("runTranslate warning [%s] %s", v.Code, v.Message)
		}
	}
	if err != nil {
		status := models.TaskStatusFailed
		message := err.Error()
		if errors.Is(err, context.Canceled) {
			status = models.TaskStatusCancelled
			message = "用户已终止"
		}
		updateRecord(map[string]interface{}{
			"status":            status,
			"error_message":     message,
			"prompt_tokens":     usage.PromptTokens,
			"completion_tokens": usage.CompletionTokens,
		})
		cb.log.Infoln("runTranslate stopped", recordID, message)
		return
	}

	updateRecord(map[string]interface{}{"stage": models.TranslateStageWriting})

	videoDir := filepath.Dir(videoFPath)
	videoName := strings.TrimSuffix(filepath.Base(videoFPath), filepath.Ext(videoFPath))

	var subFPath string
	var content string
	if outputFormat == "ass" {
		content, err = translate_eval.ToAss(sourceCues, translated)
		if err != nil {
			fail(err.Error())
			return
		}
		subFPath = filepath.Join(videoDir, videoName+".zh.ass")
	} else {
		content = translate_eval.ToSrt(translated)
		subFPath = filepath.Join(videoDir, videoName+".zh.srt")
	}

	if err = os.WriteFile(subFPath, []byte(content), 0644); err != nil {
		fail(err.Error())
		return
	}

	updateRecord(map[string]interface{}{
		"status":            models.TaskStatusDone,
		"stage":             models.TranslateStageDone,
		"sub_f_path":        subFPath,
		"cue_count":         len(translated),
		"prompt_tokens":     usage.PromptTokens,
		"completion_tokens": usage.CompletionTokens,
		"error_message":     "",
	})

	cb.log.Infoln("runTranslate done", recordID, subFPath, len(translated), "cues",
		"prompt", usage.PromptTokens, "completion", usage.CompletionTokens,
		"reasoning", usage.ReasoningTokens, "cached", usage.CachedInputTokens)

	cb.videoListHelper.RefreshOneVideoSubs(videoFPath)
	cb.refreshMediaServerAfterSubtitleChange(videoFPath)
}
