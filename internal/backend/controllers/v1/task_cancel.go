package v1

import (
	"context"
	"net/http"
	"strconv"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// CancelTask 终止正在执行的任务，翻译任务已完成的批次会丢弃
func (cb *ControllerBase) CancelTask(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CancelTask", err)
	}()

	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return
	}

	if cancel, bok := translateTasks.Load(uint(recordID)); bok {
		cancel.(context.CancelFunc)()
	}

	// 校时任务在执行 ffsubsync，交给任务队列终止进程
	cb.downloader.ManualUploadSub2Local.Cancel(uint(recordID))

	// 先落状态，避免后台任务还没响应时前端仍显示进行中；排队中的任务同样可以终止
	err = dao.GetDb().Model(&models.TaskRecord{}).
		Where("id = ? AND status IN ?", recordID, []string{models.TaskStatusPending, models.TaskStatusRunning}).
		Updates(map[string]interface{}{
			"status":        models.TaskStatusCancelled,
			"error_message": "用户已终止",
		}).Error
	if err != nil {
		return
	}

	cb.log.Infoln("CancelTask", recordID)

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}
