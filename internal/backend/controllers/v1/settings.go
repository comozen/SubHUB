package v1

import (
	"net/http"

	"github.com/comozen/SubHUB/pkg"

	"github.com/comozen/SubHUB/internal/backend/reload_policy"
	"github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/common"
	"github.com/comozen/SubHUB/pkg/local_http_proxy_server"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_formatter"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) SettingsHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "SettingsHandler", err)
	}()

	switch c.Request.Method {
	case "GET":
		{
			// 回复没有密码的 settings
			c.JSON(http.StatusOK, settings.Get().GetNoPasswordSettings())
		}
	case "PUT":
		{
			// 修改设置，这里不允许修改密码
			reqSetupInfo := settings.Settings{}
			err = c.ShouldBindJSON(&reqSetupInfo)
			if err != nil {
				return
			}
			// 需要去除 user 的 password 信息再保存，也就是继承之前的 password 即可
			oldSettings := settings.Get()
			needRestart := reload_policy.NeedRestartHTTPServer(oldSettings, &reqSetupInfo)
			nowPassword := settings.Get().UserInfo.Password
			reqSetupInfo.UserInfo.Password = nowPassword
			err = settings.SetFullNewSettings(&reqSetupInfo)
			if err != nil {
				return
			}
			pkg.ResetWantedVideoExt()
			// ----------------------------------------
			// 设置接口的 API TOKEN
			if settings.Get().ExperimentalFunction.ApiKeySettings.Enabled == true {
				common.SetApiToken(settings.Get().ExperimentalFunction.ApiKeySettings.Key)
			} else {
				common.SetApiToken("")
			}
			// ----------------------------------------
			// ----------------------------------------
			err = local_http_proxy_server.SetProxyInfo(settings.Get().AdvancedSettings.ProxySettings.GetInfos())
			if err != nil {
				return
			}
			err = cb.downloader.ReloadSettings(
				sub_formatter.GetSubFormatter(cb.log, settings.Get().AdvancedSettings.SubNameFormatter))
			if err != nil {
				return
			}
			cb.log.Infoln("SettingsHandler saved, need_restart:", needRestart,
				"api_key_enabled:", settings.Get().ExperimentalFunction.ApiKeySettings.Enabled,
				"client:", c.ClientIP())
			c.JSON(http.StatusOK, backend.ReplyCommon{Message: "Settings Save Success"})
			if needRestart {
				// 仅当路由层依赖的设置变更时才重启 HTTP server
				cb.restartSignal <- 1
			}
		}
	default:
		c.JSON(http.StatusNoContent, backend.ReplyCommon{Message: "Settings Request.Method Error"})
	}
}

// GenerateApiKeyHandler 生成新的外部 API 访问密钥（google/uuid，crypto/rand）。
// 只返回不落地：前端写进 settings 后随 PUT /settings 保存生效。
func (cb *ControllerBase) GenerateApiKeyHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"key": pkg.GenerateAccessToken()})
}
