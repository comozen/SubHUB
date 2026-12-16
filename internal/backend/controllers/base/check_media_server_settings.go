package base

import (
	"net/http"

	mediaServerApi "github.com/comozen/SubHUB/pkg/media_server_api"
	"github.com/comozen/SubHUB/pkg/settings"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) CheckMediaServerSettingsHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CheckMediaServerSettingsHandler", err)
	}()

	checkReq := backend2.ReqCheckMediaServer{}
	err = c.ShouldBindJSON(&checkReq)
	if err != nil {
		return
	}

	msSettings := settings.MediaServerSettings{
		Kind:                  checkReq.Kind,
		Enable:                true,
		AddressUrl:            checkReq.AddressUrl,
		APIKey:                checkReq.APIKey,
		MaxRequestVideoNumber: 2000,
	}
	msSettings.Check()

	api := mediaServerApi.New(msSettings.Kind, cb.fileDownloader.Log)
	err = api.Check(&msSettings)
	if err != nil {
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}
