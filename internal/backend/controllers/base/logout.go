package base

import (
	"net/http"

	"github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/common"
	"github.com/comozen/SubHUB/pkg/web_token"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) LogoutHandler(c *gin.Context) {

	cb.fileDownloader.Log.Infoln("LogoutHandler, client:", c.ClientIP())

	// 注销
	common.SetAccessToken("")
	if err := web_token.Save(""); err != nil {
		cb.fileDownloader.Log.Warningln("LogoutHandler.SaveAccessToken", err)
	}
	c.JSON(http.StatusOK, backend.ReplyCommon{Message: "ok, need ReLogin"})
}
