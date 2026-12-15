package v1

import (
	"net/http"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) RefreshVideoListStatusHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "RefreshVideoListStatusHandler", err)
	}()

	running, errMessage := cb.videoScanStatus.get()

	status := "running"
	if running == false {
		status = "stopped"
	}

	c.JSON(http.StatusOK, backend2.ReplyRefreshVideoList{
		Status:     status,
		ErrMessage: errMessage})
	return
}
