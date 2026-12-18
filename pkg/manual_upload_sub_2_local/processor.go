package manual_upload_sub_2_local

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/pkg/errors"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	mediaServerHelper "github.com/comozen/SubHUB/pkg/logic/media_server_helper"
	"github.com/comozen/SubHUB/pkg/save_sub_helper"
	"github.com/comozen/SubHUB/pkg/settings"
	subCommon "github.com/comozen/SubHUB/pkg/sub_formatter/common"

	"github.com/comozen/SubHUB/pkg/logic/sub_parser/ass"
	"github.com/comozen/SubHUB/pkg/logic/sub_parser/srt"

	"github.com/comozen/SubHUB/pkg/sub_parser_hub"

	"github.com/comozen/SubHUB/pkg/sub_helper"
	"github.com/comozen/SubHUB/pkg/taskqueue"

	"github.com/sirupsen/logrus"

	llq "github.com/emirpasic/gods/queues/linkedlistqueue"
	"github.com/emirpasic/gods/sets/hashset"
)

type ManualUploadSub2Local struct {
	log              *logrus.Logger
	saveSubHelper    *save_sub_helper.SaveSubHelper       // 保存字幕的逻辑
	mediaServer      *mediaServerHelper.MediaServerHelper // 刷新媒体服务器中这个视频的字幕列表
	subNameFormatter subCommon.FormatterName              // 从 inSubFormatter 推断出来
	processQueue     *llq.Queue
	jobSet           *hashset.Set
	addOneSignal     chan interface{}
	addLocker        sync.Mutex
	subParserHub     *sub_parser_hub.SubParserHub
	workingJob       *Job                    // 正在操作的任务的路径
	onSubFilesChange func(videoFPath string) // 字幕文件落盘后回调，用于更新字幕信息缓存
	taskCancels      sync.Map                // TaskID -> context.CancelFunc，执行中的校时任务用于中止
}

func NewManualUploadSub2Local(log *logrus.Logger, saveSubHelper *save_sub_helper.SaveSubHelper, mediaServer *mediaServerHelper.MediaServerHelper,
	onSubFilesChange func(videoFPath string)) *ManualUploadSub2Local {

	m := &ManualUploadSub2Local{
		log:              log,
		saveSubHelper:    saveSubHelper,
		mediaServer:      mediaServer,
		processQueue:     llq.New(),
		jobSet:           hashset.New(),
		addOneSignal:     make(chan interface{}, 1),
		subParserHub:     sub_parser_hub.NewSubParserHub(log, ass.NewParser(log), srt.NewParser(log)),
		workingJob:       nil,
		onSubFilesChange: onSubFilesChange,
	}

	// 这里就不单独弄一个 settings.SubNameFormatter 字段来传递值了，因为 inSubFormatter 就已经知道是什么 formatter 了
	m.subNameFormatter = subCommon.FormatterName(saveSubHelper.SubFormatter.GetFormatterFormatterName())

	go func(mu *ManualUploadSub2Local) {
		for {
			select {
			case _ = <-mu.addOneSignal:
				// 有新任务了
				m.dealers()
			}
		}
	}(m)

	return m
}

// CheckSubFileSupported 上传请求内同步校验字幕文件能否识别，避免入队后才异步失败
func (m *ManualUploadSub2Local) CheckSubFileSupported(subFPath string) error {
	bFind, _, err := m.subParserHub.DetermineFileTypeFromFile(subFPath)
	if err != nil {
		return err
	}
	if bFind == false {
		return errors.New("仅支持 .srt / .ass / .ssa 字幕文件")
	}
	return nil
}

// Add 添加任务
func (m *ManualUploadSub2Local) Add(job *Job) {

	m.addLocker.Lock()
	defer func() {
		m.addLocker.Unlock()
	}()

	if m.jobSet.Contains(job.Identity()) == true {
		// 已经在队列中了
		return
	}
	m.processQueue.Enqueue(job)
	m.jobSet.Add(job.Identity())
	// 通知有新任务了
	m.addOneSignal <- struct{}{}

	return
}

// ListJob 任务列表
func (m *ManualUploadSub2Local) ListJob() []*Job {

	m.addLocker.Lock()
	defer func() {
		m.addLocker.Unlock()
	}()
	ret := make([]*Job, 0)
	for _, v := range m.processQueue.Values() {
		ret = append(ret, v.(*Job))
	}
	if m.workingJob != nil {
		ret = append(ret, m.workingJob)
	}
	return ret
}

func (m *ManualUploadSub2Local) dealers() {

	m.addLocker.Lock()
	if m.processQueue.Empty() == true {
		// 没有任务了
		m.addLocker.Unlock()
		return
	}
	job, ok := m.processQueue.Dequeue()
	if ok == false {
		// 没有任务了
		m.addLocker.Unlock()
		return
	}
	// 移除这个任务
	m.jobSet.Remove(job.(*Job).Identity())
	// 标记这个正在处理
	m.workingJob = job.(*Job)
	m.addLocker.Unlock()
	// 具体处理这个任务
	err := m.processSub(job.(*Job))
	if err != nil {
		m.log.Error(err)
	}
}

func (m *ManualUploadSub2Local) processSub(job *Job) error {

	var err error
	var successMsg string
	defer func() {
		// 任务处理完了
		m.addLocker.Lock()
		m.workingJob = nil
		m.addLocker.Unlock()

		if job.Mode == "fix_timeline_only" {
			// 校时任务已转交全局串行队列，结果由 runTimelineFix 写回
			return
		}

		// 落库的任务（时间轴校准）把结果写回任务表
		m.syncTaskRecord(job, err, successMsg)
	}()

	if job.Mode == "fix_timeline_only" {
		// 校时与翻译共用一条串行队列，这里只负责入队，不占住上传队列
		taskqueue.Submit(func() {
			m.runTimelineFix(job)
		})
		return nil
	}

	// 不管是不是保存多个字幕，都要先扫描本地的字幕，进行 .Default .Forced 去除
	// 这个视频的所有字幕，去除 .default .Forced 标记
	err = sub_helper.SearchVideoMatchSubFileAndRemoveExtMark(m.log, job.VideoFPath)
	if err != nil {
		// 找个错误可以忍
		m.log.Errorln("SearchVideoMatchSubFileAndRemoveExtMark,", job.VideoFPath, err)
	}

	bFind, subFileInfo, err := m.subParserHub.DetermineFileTypeFromFile(job.SubFPath)
	if err != nil {
		err = errors.New("DetermineFileTypeFromFile," + job.SubFPath + "," + err.Error())
		return err
	}
	if bFind == false {
		err = errors.New("DetermineFileTypeFromFile," + job.SubFPath + ",not support SubType")
		return err
	}

	var savedSubFPath string
	if m.subNameFormatter == subCommon.Emby {
		savedSubFPath, err = m.saveSubHelper.WriteSubFile2VideoPath(job.VideoFPath, *subFileInfo, "manual", true, false)
		if err != nil {
			err = errors.New("WriteSubFile2VideoPath," + job.VideoFPath + "," + err.Error())
			return err
		}
	} else {
		savedSubFPath, err = m.saveSubHelper.WriteSubFile2VideoPath(job.VideoFPath, *subFileInfo, "manual", false, false)
		if err != nil {
			err = errors.New("WriteSubFile2VideoPath," + job.VideoFPath + "," + err.Error())
			return err
		}
	}

	// 字幕已落盘，只更新这一个视频的缓存条目
	if m.onSubFilesChange != nil {
		m.onSubFilesChange(job.VideoFPath)
	}

	go m.refreshMediaServerOneVideoSubList(job.VideoFPath)

	// 上传时自动校时：和手动触发走同一套任务流程
	if settings.Get().AdvancedSettings.FixTimeLine == true && savedSubFPath != "" {
		m.enqueueAutoTimelineFix(job.VideoFPath, savedSubFPath)
	}

	return nil
}

// enqueueAutoTimelineFix 上传完成后自动创建校时任务，规则与手动触发一致：
// 同一字幕已有排队或执行中的任务时跳过
func (m *ManualUploadSub2Local) enqueueAutoTimelineFix(videoFPath, subFPath string) {

	var active models.TaskRecord
	if ferr := dao.GetDb().
		Where("kind = ? AND video_f_path = ? AND sub_f_path = ? AND status IN ?",
			models.TaskKindTimelineFix, videoFPath, subFPath,
			[]string{models.TaskStatusPending, models.TaskStatusRunning}).
		Order("id desc").First(&active).Error; ferr == nil {
		return
	}

	record := models.TaskRecord{
		Kind:       models.TaskKindTimelineFix,
		VideoFPath: videoFPath,
		VideoName:  filepath.Base(videoFPath),
		MovieDir:   filepath.Base(filepath.Dir(videoFPath)),
		SubFPath:   subFPath,
		Status:     models.TaskStatusPending,
	}
	if err := dao.GetDb().Create(&record).Error; err != nil {
		m.log.Errorln("enqueueAutoTimelineFix.Create", videoFPath, subFPath, err)
		return
	}

	m.Add(&Job{
		VideoFPath: videoFPath,
		SubFPath:   subFPath,
		Mode:       "fix_timeline_only",
		TaskID:     record.ID,
	})

	m.log.Infoln("auto timeline fix queued", record.ID, filepath.Base(videoFPath), filepath.Base(subFPath))
}

// refreshMediaServerOneVideoSubList 刷新媒体服务器中这个视频的字幕列表，失败或查不到都不影响上传结果
func (m *ManualUploadSub2Local) refreshMediaServerOneVideoSubList(videoFPath string) {
	if m.mediaServer == nil || settings.Get().MediaServerSettings.Enable == false {
		return
	}

	hit, err := m.mediaServer.RefreshOneVideoSubListByPhysicalPath(settings.Get().MediaServerSettings, videoFPath)
	if err != nil {
		m.log.Errorln("refreshMediaServerOneVideoSubList", videoFPath, err)
		return
	}
	if hit == false {
		m.log.Infoln("refreshMediaServerOneVideoSubList, video not found in media server item id cache, skip:", videoFPath)
	}
}

// runTimelineFix 在全局串行队列里执行时间轴校准；排队期间被终止或删除的任务直接跳过
func (m *ManualUploadSub2Local) runTimelineFix(job *Job) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if job.TaskID > 0 {
		m.taskCancels.Store(job.TaskID, cancel)
		defer m.taskCancels.Delete(job.TaskID)
	}

	if m.markTaskRunning(job) == false {
		m.log.Infoln("timeline fix skipped, task cancelled or deleted:", job.TaskID)
		return
	}

	msg, fixErr := m.saveSubHelper.FixSubFileTimeline(ctx, job.VideoFPath, job.SubFPath)
	var runErr error
	if fixErr != nil {
		runErr = errors.New("FixSubFileTimeline," + job.VideoFPath + "," + job.SubFPath + "," + fixErr.Error())
		m.log.Error(runErr)
	}

	m.syncTaskRecord(job, runErr, msg)
	if runErr != nil {
		return
	}
	go m.refreshMediaServerOneVideoSubList(job.VideoFPath)
}

// Cancel 中止一条时间轴校准任务：执行中的终止 ffsubsync 进程，
// 排队中的不在这里处理，启动时发现状态已不是 pending 会直接跳过
func (m *ManualUploadSub2Local) Cancel(taskID uint) {
	if cancel, ok := m.taskCancels.Load(taskID); ok {
		cancel.(context.CancelFunc)()
	}
}

// markTaskRunning 任务开始执行时把状态从排队改成执行中；返回 false 表示记录已终止或删除
func (m *ManualUploadSub2Local) markTaskRunning(job *Job) bool {
	if job.TaskID == 0 {
		return true
	}
	result := dao.GetDb().Model(&models.TaskRecord{}).
		Where("id = ? AND status = ?", job.TaskID, models.TaskStatusPending).
		Update("status", models.TaskStatusRunning)
	if result.Error != nil {
		m.log.Errorln("markTaskRunning", job.TaskID, result.Error)
		return false
	}
	return result.RowsAffected > 0
}

// syncTaskRecord 把任务结果写回任务表；记录被删除或已终止时不覆盖
func (m *ManualUploadSub2Local) syncTaskRecord(job *Job, runErr error, successMsg string) {
	if job.TaskID == 0 {
		return
	}
	values := map[string]interface{}{
		"status":         models.TaskStatusDone,
		"error_message":  "",
		"result_message": successMsg,
	}
	if runErr != nil {
		values["status"] = models.TaskStatusFailed
		values["error_message"] = runErr.Error()
		values["result_message"] = ""
	}
	err := dao.GetDb().Model(&models.TaskRecord{}).
		Where("id = ? AND status IN ?", job.TaskID,
			[]string{models.TaskStatusPending, models.TaskStatusRunning}).
		Updates(values).Error
	if err != nil {
		m.log.Errorln("syncTaskRecord", job.TaskID, err)
	}
}

type Job struct {
	VideoFPath string `json:"video_f_path"`
	SubFPath   string `json:"sub_f_path"`
	Mode       string `json:"mode"`
	// TaskID 关联任务表记录，0 表示不落库的上传任务
	TaskID uint `json:"-"`
}

func (j *Job) Identity() string {
	if j == nil {
		return ""
	}
	if j.Mode == "" {
		return "upload|" + j.VideoFPath
	}
	return j.Mode + "|" + j.VideoFPath + "|" + j.SubFPath
}

type Reply struct {
	Jobs []*Job `json:"jobs"`
}
