package base

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"time"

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

	clientKey := c.ClientIP()
	if allowed, wait := loginLimiter.allow(clientKey, time.Now()); allowed == false {
		cb.fileDownloader.Log.Warningln("LoginHandler rejected, reason: 失败次数过多, client:", clientKey)
		c.JSON(http.StatusTooManyRequests, backend2.ReplyCommon{
			Message: fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", int(wait.Minutes())+1),
		})
		return
	}

	nowUserInfo := settings.UserInfo{}
	err = c.ShouldBindJSON(&nowUserInfo)
	if err != nil {
		return
	}

	if settings.Get().UserInfo.Username == "" || settings.Get().UserInfo.Password == "" {
		// 配置文件中的账号和密码任意一个未空，提示用户需要进行 setup 流程
		cb.fileDownloader.Log.Warningln("LoginHandler rejected, reason: 账号未初始化, client:", clientKey)
		c.JSON(http.StatusNoContent, backend2.ReplyCommon{Message: "You need do `Setup`"})
		return
	}

	passwordOK := subtle.ConstantTimeCompare([]byte(settings.Get().UserInfo.Password), []byte(nowUserInfo.Password)) == 1
	if settings.Get().UserInfo.Username != nowUserInfo.Username || passwordOK == false {
		// 账号密码不匹配
		loginLimiter.fail(clientKey, time.Now())
		cb.fileDownloader.Log.Warningln("LoginHandler failed, username:", nowUserInfo.Username, "client:", clientKey)
		c.JSON(http.StatusBadRequest, backend2.ReplyCommon{Message: "Username or Password Error"})
		return
	}

	// 用户账号密码匹配
	loginLimiter.reset(clientKey)
	nowAccessToken := common.GetAccessToken()
	if nowAccessToken == "" {
		// 已有 token 时复用，避免新登录把其他设备挤下线；只有登出和改密码会作废它
		nowAccessToken = pkg.GenerateAccessToken()
		common.SetAccessToken(nowAccessToken)
		if saveErr := web_token.Save(nowAccessToken); saveErr != nil {
			// 落盘失败只影响重启后要重新登录，不影响本次登录
			cb.fileDownloader.Log.Warningln("LoginHandler.SaveAccessToken", saveErr)
		}
	}
	cb.fileDownloader.Log.Infoln("LoginHandler success, username:", nowUserInfo.Username, "client:", clientKey)
	c.JSON(http.StatusOK, backend2.ReplyLogin{AccessToken: nowAccessToken,
		Settings: *settings.Get().GetNoPasswordSettings()})
}
