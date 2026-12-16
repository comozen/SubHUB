package base

import (
	"crypto/subtle"
	"net/http"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/common"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/web_token"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) ChangePwdHandler(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "ChangePwdHandler", err)
	}()

	changePwd := backend2.ReqChangePwd{}
	if bindErr := c.ShouldBindJSON(&changePwd); bindErr != nil {
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "密码长度需为 6-30 位"})
		return
	}

	if settings.Get().UserInfo.Username == "" || settings.Get().UserInfo.Password == "" {
		// 配置文件中的账号和密码任意一个未空，提示用户需要进行 setup 流程
		cb.fileDownloader.Log.Warningln("ChangePwdHandler rejected, reason: 账号未初始化, client:", c.ClientIP())
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "You need do `Setup`"})
		return
	}

	passwordOK := subtle.ConstantTimeCompare([]byte(settings.Get().UserInfo.Password), []byte(changePwd.OrgPwd)) == 1
	if passwordOK == false {
		// 原始的密码不对
		cb.fileDownloader.Log.Warningln("ChangePwdHandler failed, reason: 原密码错误, client:", c.ClientIP())
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "原密码错误"})
		return
	}

	// 同意修改密码
	settings.Get().UserInfo.Password = changePwd.NewPwd
	err = settings.Get().Save()
	if err != nil {
		return
	}
	// 修改密码成功后，会清理 AccessToken，强制要求重写登录
	common.SetAccessToken("")
	if saveErr := web_token.Save(""); saveErr != nil {
		cb.fileDownloader.Log.Warningln("ChangePwdHandler.SaveAccessToken", saveErr)
	}
	cb.fileDownloader.Log.Infoln("ChangePwdHandler success, client:", c.ClientIP())
	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok, need ReLogin"})
}
