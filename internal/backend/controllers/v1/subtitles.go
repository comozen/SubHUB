package v1

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/manual_upload_sub_2_local"

	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/sub_parser_hub"

	mediaServerHelper "github.com/comozen/SubHUB/pkg/logic/media_server_helper"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_helper"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/comozen/SubHUB/pkg/types/common"
	"github.com/gin-gonic/gin"
)

type DeleteSubtitleReq struct {
	VideoFPath string `json:"video_f_path"`
	SubFPath   string `json:"sub_f_path"`
}

type FixSubtitleTimelineReq struct {
	VideoFPath string `json:"video_f_path"`
	SubFPath   string `json:"sub_f_path"`
}

// RefreshMediaServerSubList 刷新媒体服务器的字幕列表
func (cb *ControllerBase) RefreshMediaServerSubList(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "RefreshMediaServerSubList", err)
	}()

	if settings.Get().MediaServerSettings.Enable == false {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
		return
	}

	helper := mediaServerHelper.NewMediaServerHelper(cb.fileDownloader.MediaInfoDealers)
	_, err = helper.RefreshMediaServerSubList(settings.Get().MediaServerSettings, common.MediaServerGetItemsLimitMax)
	if err != nil {
		cb.log.Errorln("RefreshMediaServerSubList", err)
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
	return
}

// DeleteSubtitle 删除一个视频已经匹配到的本地字幕文件
func (cb *ControllerBase) DeleteSubtitle(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "DeleteSubtitle", err)
	}()

	req := DeleteSubtitleReq{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}
	if req.VideoFPath == "" || req.SubFPath == "" {
		err = fmt.Errorf("video_f_path or sub_f_path is empty")
		return
	}
	if pkg.IsFile(req.VideoFPath) == false {
		err = fmt.Errorf("video file not exist: %s", req.VideoFPath)
		return
	}

	// 只允许删除这个视频匹配到的字幕，避免被当成任意文件删除接口
	matchedSubs, err := sub_helper.SearchMatchedSubFileByOneVideo(cb.log, req.VideoFPath)
	if err != nil {
		return
	}
	wantSubFPath := filepath.Clean(req.SubFPath)
	isMatched := false
	for _, one := range matchedSubs {
		if filepath.Clean(one) == wantSubFPath {
			isMatched = true
			break
		}
	}
	if isMatched == false {
		err = fmt.Errorf("subtitle file is not matched to this video: %s", req.SubFPath)
		return
	}

	err = os.Remove(wantSubFPath)
	if err != nil {
		return
	}

	// 只更新这一个视频的字幕缓存条目，不用等下次手动刷新
	cb.videoListHelper.RefreshOneVideoSubs(req.VideoFPath)

	// 异步刷新媒体服务器中这个视频的字幕列表，失败或查不到都不影响删除结果
	go cb.downloader.RefreshMediaServerOneVideoSubList(req.VideoFPath)

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}

// ManualUploadSubtitle2Local 人工上传字幕到本地
func (cb *ControllerBase) ManualUploadSubtitle2Local(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "ManualUploadSubtitle2Local", err)
	}()
	videoFPath, ok := c.GetPostForm("video_f_path")
	if ok == false {
		err = fmt.Errorf("GetPostForm video_f_path failed")
		cb.log.Errorln(err)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		err = fmt.Errorf("FormFile failed, err: %v", err)
		cb.log.Errorln(err)
		return
	}
	if !sub_parser_hub.IsSubExtWanted(file.Filename) {
		err = fmt.Errorf("仅支持 .srt / .ass / .ssa 字幕文件")
		return
	}
	basePath, err := pkg.GetManualSubUploadCacheFolder()
	if err != nil {
		err = fmt.Errorf("GetManualSubUploadCacheFolder failed, err: %v", err)
		cb.log.Errorln(err)
		return
	}
	filename := filepath.Join(basePath, filepath.Base(file.Filename))
	if err = c.SaveUploadedFile(file, filename); err != nil {
		err = fmt.Errorf("SaveUploadedFile failed, err: %v", err)
		cb.log.Errorln(err)
		return
	}
	if err = cb.downloader.ManualUploadSub2Local.CheckSubFileSupported(filename); err != nil {
		_ = os.Remove(filename)
		return
	}

	cb.downloader.ManualUploadSub2Local.Add(&manual_upload_sub_2_local.Job{
		VideoFPath: videoFPath,
		SubFPath:   filename,
	})

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
	return
}

// FixSubtitleTimeline 受理一条时间轴校准任务，落任务记录后再入队，立即返回任务 ID
func (cb *ControllerBase) FixSubtitleTimeline(c *gin.Context) {
	var err error
	defer func() {
		cb.ErrorProcess(c, "FixSubtitleTimeline", err)
	}()

	req := FixSubtitleTimelineReq{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}
	if req.VideoFPath == "" || req.SubFPath == "" {
		err = fmt.Errorf("video_f_path or sub_f_path is empty")
		return
	}
	if pkg.IsFile(req.VideoFPath) == false {
		err = fmt.Errorf("video file not exist: %s", req.VideoFPath)
		return
	}
	if pkg.IsFile(req.SubFPath) == false {
		err = fmt.Errorf("subtitle file not exist: %s", req.SubFPath)
		return
	}
	// 弹幕不参与时间轴校准，校准会改写弹幕内容并破坏 \move 定位
	if sub_helper.IsDanmakuSub(req.SubFPath) {
		err = fmt.Errorf("danmaku file does not support timeline fix: %s", req.SubFPath)
		return
	}

	// 同一字幕已有排队或执行中的任务时直接复用，避免重复排队
	var active models.TaskRecord
	if ferr := dao.GetDb().
		Where("kind = ? AND video_f_path = ? AND sub_f_path = ? AND status IN ?",
			models.TaskKindTimelineFix, req.VideoFPath, req.SubFPath,
			[]string{models.TaskStatusPending, models.TaskStatusRunning}).
		Order("id desc").First(&active).Error; ferr == nil {
		c.JSON(http.StatusOK, backend2.ReplyTaskAccepted{TaskID: active.ID, Status: active.Status})
		return
	}

	record := models.TaskRecord{
		Kind:       models.TaskKindTimelineFix,
		VideoFPath: req.VideoFPath,
		VideoName:  filepath.Base(req.VideoFPath),
		MovieDir:   filepath.Base(filepath.Dir(req.VideoFPath)),
		SubFPath:   req.SubFPath,
		Status:     models.TaskStatusPending,
	}
	err = dao.GetDb().Create(&record).Error
	if err != nil {
		return
	}

	cb.downloader.ManualUploadSub2Local.Add(&manual_upload_sub_2_local.Job{
		VideoFPath: req.VideoFPath,
		SubFPath:   req.SubFPath,
		Mode:       "fix_timeline_only",
		TaskID:     record.ID,
	})

	cb.log.Infoln("FixSubtitleTimeline accepted", record.ID, record.VideoName, req.SubFPath)

	c.JSON(http.StatusOK, backend2.ReplyTaskAccepted{TaskID: record.ID, Status: record.Status})
}

// ListManualUploadSubtitle2LocalJob 列举人工上传字幕到本地的任务列表
func (cb *ControllerBase) ListManualUploadSubtitle2LocalJob(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "ListManualUploadSubtitle2LocalJob", err)
	}()

	listJob := cb.downloader.ManualUploadSub2Local.ListJob()
	c.JSON(http.StatusOK, manual_upload_sub_2_local.Reply{
		Jobs: listJob,
	})
	return
}
