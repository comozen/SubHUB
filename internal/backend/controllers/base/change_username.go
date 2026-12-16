package base

import (
	"crypto/subtle"
	"net/http"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) ChangeUsernameHandler(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "ChangeUsernameHandler", err)
	}()

	req := backend2.ReqChangeUsername{}
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "用户名需为 2-32 位字母或数字，密码长度需为 6-30 位"})
		return
	}

	if settings.Get().UserInfo.Username == "" || settings.Get().UserInfo.Password == "" {
		// 配置文件中的账号和密码任意一个未空，提示用户需要进行 setup 流程
		cb.fileDownloader.Log.Warningln("ChangeUsernameHandler rejected, reason: 账号未初始化, client:", c.ClientIP())
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "You need do `Setup`"})
		return
	}

	passwordOK := subtle.ConstantTimeCompare([]byte(settings.Get().UserInfo.Password), []byte(req.Password)) == 1
	if passwordOK == false {
		cb.fileDownloader.Log.Warningln("ChangeUsernameHandler failed, reason: 密码错误, client:", c.ClientIP())
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "密码错误"})
		return
	}

	if settings.Get().UserInfo.Username == req.NewUsername {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
		return
	}

	settings.Get().UserInfo.Username = req.NewUsername
	err = settings.Get().Save()
	if err != nil {
		return
	}

	cb.fileDownloader.Log.Infoln("ChangeUsernameHandler success, username:", req.NewUsername, "client:", c.ClientIP())
	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}
