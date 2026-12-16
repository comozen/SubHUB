package mediaurl

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
	"github.com/sirupsen/logrus"
)

// URLValidFor 签名 URL 的有效期上限；生成时按整点分桶，实际有效期在 23–24 小时之间
const URLValidFor = 24 * time.Hour

const secretFileName = "media_url_secret"

var (
	secretOnce sync.Once
	secretKey  []byte
)

// SignedURL 给分享路径追加 exp/sig 查询参数，签名绑定路径和过期时间。
// exp 按小时取整：同一路径在一小时内生成同一个 URL，轮询列表不会让前端反复重新下载图片
func SignedURL(sharePath string) string {
	return signedURLAt(sharePath, time.Now())
}

func signedURLAt(sharePath string, now time.Time) string {
	exp := now.Add(URLValidFor).Truncate(time.Hour).Unix()
	return fmt.Sprintf("%s?exp=%d&sig=%s", sharePath, exp, sign(secret(), normalize(sharePath), exp))
}

// Verify 校验请求路径（服务端解码后的 URL.Path）与 exp/sig 是否匹配且未过期
func Verify(requestPath, expStr, sigStr string, now time.Time) bool {
	return verifyWith(secret(), requestPath, expStr, sigStr, now)
}

func verifyWith(key []byte, requestPath, expStr, sigStr string, now time.Time) bool {
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		return false
	}
	if now.Unix() > exp {
		return false
	}
	want := sign(key, normalize(requestPath), exp)
	return hmac.Equal([]byte(want), []byte(sigStr))
}

// normalize 前端会把分享路径里的反斜杠统一成斜杠，签名按统一后的形式计算
func normalize(sharePath string) string {
	return strings.ReplaceAll(sharePath, "\\", "/")
}

func sign(key []byte, sharePath string, exp int64) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(sharePath + "|" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// secret 首次使用时加载或生成落盘密钥；落盘失败时退化为进程内密钥（重启后旧链接失效）
func secret() []byte {
	secretOnce.Do(func() {
		secretKey = newSecret()
		folder, err := pkg.GetRootCacheCenterFolder()
		if err != nil {
			logrus.StandardLogger().Warningln("mediaurl.GetRootCacheCenterFolder", err)
			return
		}
		fPath := filepath.Join(folder, secretFileName)
		if content, readErr := os.ReadFile(fPath); readErr == nil && len(content) >= 32 {
			secretKey = content
			return
		}
		if writeErr := os.WriteFile(fPath, secretKey, 0o600); writeErr != nil {
			logrus.StandardLogger().Warningln("mediaurl.SaveSecret", writeErr)
		}
	})
	return secretKey
}

func newSecret() []byte {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return []byte(strconv.FormatInt(time.Now().UnixNano(), 10))
	}
	return []byte(hex.EncodeToString(buf))
}
