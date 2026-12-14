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
		SetRetryCount(1).
		SetRetryWaitTime(1 * time.Second)
}