package middle

import (
	"net/http"
	"strings"
	"time"

	"github.com/comozen/SubHUB/pkg/mediaurl"
	"github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/common"
	"github.com/gin-gonic/gin"
)

func CheckAuth() gin.HandlerFunc {

	return func(context *gin.Context) {
		authHeader := context.Request.Header.Get("Authorization")
		fields := strings.Fields(authHeader)
		if len(fields) != 2 {
			context.JSON(http.StatusUnauthorized, backend.ReplyCheckAuth{Message: "Request Header Authorization Error"})
			context.Abort()
			return
		}
		nowAccessToken := fields[1]
		if nowAccessToken == "" || nowAccessToken != common.GetAccessToken() {
			context.JSON(http.StatusUnauthorized, backend.ReplyCheckAuth{Message: "AccessToken Error"})
			context.Abort()
			return
		}
		// 向下传递消息
		context.Next()
	}
}

// CheckMediaAuth 媒体文件的签名 URL 校验：sig 绑定具体路径和过期时间，与登录 token 无关，
// 视频/海报/字幕由浏览器直接请求，带不了 Authorization 头，只能走查询参数
func CheckMediaAuth() gin.HandlerFunc {

	return func(context *gin.Context) {
		requestPath := context.Request.URL.Path
		if mediaurl.Verify(requestPath, context.Query("exp"), context.Query("sig"), time.Now()) == false {
			context.AbortWithStatus(http.StatusForbidden)
			return
		}
		context.Next()
	}
}

func CheckApiAuth() gin.HandlerFunc {

	return func(context *gin.Context) {
		authHeader := context.Request.Header.Get("Authorization")
		fields := strings.Fields(authHeader)
		if len(fields) != 2 {
			context.JSON(http.StatusUnauthorized, backend.ReplyCheckAuth{Message: "Request Header Authorization Error"})
			context.Abort()
			return
		}
		nowAccessToken := fields[1]
		if nowAccessToken == "" {
			context.JSON(http.StatusUnauthorized, backend.ReplyCheckAuth{Message: "api_key_enabled == false or api_key is empty"})
			context.Abort()
			return
		} else if nowAccessToken != common.GetApiToken() {
			context.JSON(http.StatusUnauthorized, backend.ReplyCheckAuth{Message: "AccessToken Error"})
			context.Abort()
			return
		}
		// 向下传递消息
		context.Next()
	}
}
