package v1

import (
	"net/http"

	"github.com/comozen/SubHUB/internal/backend/automation"
	"github.com/comozen/SubHUB/pkg"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AddEventHandler 外部 API 接口，接收入库事件（MoviePilot 等工具在整理入库完成时调用）
func (cb *ControllerBase) AddEventHandler(c *gin.Context) {
	var err error
	defer func() {
		cb.ErrorProcess(c, "AddEventHandler", err)
	}()

	req := backend2.ReqMediaIngestedEvent{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	// 蓝光原盘推送的是目录路径而不是文件，跳过存在性校验
	if req.IsBluray == false && pkg.IsFile(req.PhysicalVideoFileFullPath) == false {
		c.JSON(http.StatusOK, backend2.ReplyJobThings{
			Message: "physical video file not found",
		})
		return
	}

	eventID := uuid.NewString()
	cb.log.Infoln("AddEventHandler accepted", eventID, req.PhysicalVideoFileFullPath,
		"video_type", req.VideoType, "is_bluray", req.IsBluray)

	cb.publishIngestEvent(automation.Event{
		EventID:    eventID,
		VideoFPath: req.PhysicalVideoFileFullPath,
		VideoType:  req.VideoType,
		IsBluray:   req.IsBluray,
	})

	// job_id 是 MoviePilot 插件读取的字段，与 event_id 同值以保持兼容
	c.JSON(http.StatusOK, backend2.ReplyJobThings{
		EventID: eventID,
		JobID:   eventID,
		Message: "ok",
	})
}

// GetJobStatusHandler 外部 API 接口查询任务状态；当前没有任务队列，查不到一律返回 job not found
func (cb *ControllerBase) GetJobStatusHandler(c *gin.Context) {
	jobID := c.DefaultQuery("job_id", "")
	if jobID == "" {
		c.JSON(http.StatusOK, backend2.ReplyJobThings{
			Message: "job_id is empty",
		})
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyJobThings{
		JobID:   jobID,
		Message: "job not found",
	})
}
