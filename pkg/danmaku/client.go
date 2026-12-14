package danmaku

import (
	"crypto/tls"
	"net/http/cookiejar"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/93.0.4577.63 Safari/537.36 Edg/93.0.961.44"

// newClient creates a resty client pre-configured with cookie jar, timeout, UA and preset headers.
// 传输层错误（DNS 解析失败/连接重置/超时）与服务端 5xx/429 统一退避重试，
// 避免旁路由 DNS 瞬时故障直接导致整站搜索失败。
func newClient(log *logrus.Logger, referer, origin string) *resty.Client {
	jar, _ := cookiejar.New(nil)
	return resty.New().
		SetCookieJar(jar).
		SetTimeout(25 * time.Second).
		SetHeader("User-Agent", defaultUserAgent).
		SetHeader("Accept", "application/json").
		SetHeader("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8").
		SetHeader("Referer", referer).
		SetHeader("Origin", origin).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true}).
		SetRetryCount(3).
		SetRetryWaitTime(500 * time.Millisecond).
		SetRetryMaxWaitTime(4 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			if err != nil {
				return true // DNS/连接/超时等传输错误
			}
			return r.StatusCode() >= 500 || r.StatusCode() == 429
		})
}