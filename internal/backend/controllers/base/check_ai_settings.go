package base

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/comozen/SubHUB/pkg/ai_helper"
	"github.com/comozen/SubHUB/pkg/settings"

	"github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) CheckAiSettingsHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CheckAiSettingsHandler", err)
	}()

	req := backend.ReqCheckAiSettings{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	// 只在本次请求内使用传入的代理参数，不碰全局设置，避免影响正在进行的翻译/弹幕请求
	proxyUrl, err := checkAiProxyUrl(req.ProxySettings)
	if err != nil {
		return
	}

	alive, message := ai_helper.CheckConnection(req.Provider, req.BaseUrl, req.APIKey, proxyUrl)
	if alive == false {
		cb.fileDownloader.Log.Errorln("CheckAiSettingsHandler", message)
		c.JSON(http.StatusOK, backend.ReplyCommon{Message: message})
		return
	}

	cb.fileDownloader.Log.Infoln("CheckAiSettingsHandler alive")
	c.JSON(http.StatusOK, backend.ReplyCommon{Message: "true"})
}

// checkAiProxyUrl 把请求里的代理参数直接拼成标准代理地址（http/socks5），
// 不再借用本地代理中继，也就不需要改写全局代理状态
func checkAiProxyUrl(proxySettings settings.ProxySettings) (string, error) {
	if proxySettings.UseProxy == false {
		return "", nil
	}

	protocol := strings.TrimSpace(proxySettings.UseWhichProxyProtocol)
	if protocol == "" {
		protocol = "http"
	}
	if protocol != "http" && protocol != "socks5" {
		return "", fmt.Errorf("不支持的代理协议: %s", protocol)
	}
	address := strings.TrimSpace(proxySettings.InputProxyAddress)
	port := strings.TrimSpace(proxySettings.InputProxyPort)
	if address == "" || port == "" {
		return "", fmt.Errorf("代理地址或端口不能为空")
	}

	host := net.JoinHostPort(address, port)
	if proxySettings.InputProxyUsername != "" && proxySettings.InputProxyPassword != "" {
		auth := url.UserPassword(proxySettings.InputProxyUsername, proxySettings.InputProxyPassword).String()
		host = auth + "@" + host
	}

	return protocol + "://" + host, nil
}
