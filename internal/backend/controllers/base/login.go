package base

import (
	"net/http"

	"github.com/comozen/SubHUB/pkg"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/common"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/web_token"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) LoginHandler(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "LoginHandler", err)
	}()
	nowUserInfo := settings.UserInfo{}
	err = c.ShouldBindJSON(&nowUserInfo)
	if err != nil {
		return
	}

	if settings.Get().UserInfo.Username == "" || settings.Get().UserInfo.Password == "" {
		// 配置文件中的账号和密码任意一个未空，提示用户需要进行 setup 流程
		cb.fileDownloader.Log.Warningln("LoginHandler rejected, reason: 账号未初始化, client:", c.ClientIP())
		c.JSON(http.StatusNoContent, backend2.ReplyCommon{Message: "You need do `Setup`"})
		return
	}

	if settings.Get().UserInfo.Username != nowUserInfo.Username ||
		settings.Get().UserInfo.Password != nowUserInfo.Password {
		// 账号密码不匹配
		cb.fileDownloader.Log.Warningln("LoginHandler failed, username:", nowUserInfo.Username, "client:", c.ClientIP())
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "Username or Password Error"})
		return
	} else {
		// 用户账号密码匹配
		nowAccessToken := pkg.GenerateAccessToken()
		common.SetAccessToken(nowAccessToken)
		if saveErr := web_token.Save(nowAccessToken); saveErr != nil {
			// 落盘失败只影响重启后要重新登录，不影响本次登录
			cb.fileDownloader.Log.Warningln("LoginHandler.SaveAccessToken", saveErr)
		}
		cb.fileDownloader.Log.Infoln("LoginHandler success, username:", nowUserInfo.Username, "client:", c.ClientIP())
		c.JSON(http.StatusOK, backend2.ReplyLogin{AccessToken: nowAccessToken,
			Settings: *settings.Get().GetNoPasswordSettings()})
		return
	}
}
