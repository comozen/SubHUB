package backend

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"sync"
	"time"

	"github.com/comozen/SubHUB/frontend/dist"
	"github.com/comozen/SubHUB/internal/backend/middle"
	"github.com/comozen/SubHUB/pkg/common"
	"github.com/comozen/SubHUB/pkg/downloader"
	"github.com/comozen/SubHUB/pkg/local_http_proxy_server"
	"github.com/comozen/SubHUB/pkg/logic/file_downloader"
	"github.com/comozen/SubHUB/pkg/logic/pre_job"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/web_token"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type BackEnd struct {
	logger         *logrus.Logger
	fileDownloader *file_downloader.FileDownloader
	downloader     *downloader.Downloader
	httpPort       int
	running        bool
	srv            *http.Server
	locker         sync.Mutex
	restartSignal  chan interface{}
	preJob         *pre_job.PreJob
}

func NewBackEnd(
	logger *logrus.Logger,
	fileDownloader *file_downloader.FileDownloader,
	downloader *downloader.Downloader,
	httpPort int,
	restartSignal chan interface{},
) *BackEnd {
	return &BackEnd{
		logger:         logger,
		fileDownloader: fileDownloader,
		downloader:     downloader,
		httpPort:       httpPort,
		restartSignal:  restartSignal,
	}
}

func (b *BackEnd) start() {
	defer b.locker.Unlock()
	b.locker.Lock()

	if b.running == true {
		b.logger.Debugln("Http Server is already running")
		return
	}
	b.running = true

	err := local_http_proxy_server.SetProxyInfo(settings.Get().AdvancedSettings.ProxySettings.GetInfos())
	if err != nil {
		// 没起成功就别留在 running 状态，否则后续 Restart 会去 Shutdown 一个 nil server
		b.running = false
		b.logger.Errorln("Set Local Http Proxy Server Error:", err)
		return
	}

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = ioutil.Discard
	engine := gin.Default()
	engine.Use(cors.Default())

	b.preJob = pre_job.NewPreJob(b.logger)
	// 恢复上次登录留下的 token，服务重启后浏览器里的会话不用重新登录
	common.SetAccessToken(web_token.Load())
	cbBase, v1Router := InitRouter(engine, b.fileDownloader, b.downloader, b.restartSignal, b.preJob)

	// index.html 与 service-worker.js 是 PWA 的版本入口，必须每次回源校验，
	// 否则安装到桌面的壳会长期滞留旧版本
	serveIndex := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Header("content-type", "text/html;charset=utf-8")
		c.String(http.StatusOK, string(dist.IndexHtml))
	}
	engine.GET("/", serveIndex)
	// workbox 的 navigateFallback 指向 /index.html，service worker 安装预缓存时也会来取
	engine.GET("/index.html", serveIndex)
	engine.GET("/manifest.json", middle.StaticAssetGzip(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "application/json;charset=utf-8", dist.ManifestJSON)
	})
	engine.GET("/service-worker.js", middle.StaticAssetGzip(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/javascript;charset=utf-8", dist.ServiceWorkerJS)
	})
	// 前端产物：缓存头 + gzip 一起挂，媒体静态路由不经过这里（需要保留 Range）
	pwaAssets := engine.Group("/", middle.StaticAssetCache(), middle.StaticAssetGzip())
	pwaAssets.StaticFS(dist.FolderJS, dist.Assets(dist.FolderName+dist.FolderJS, dist.JS))
	pwaAssets.StaticFS(dist.FolderCSS, dist.Assets(dist.FolderName+dist.FolderCSS, dist.CSS))
	pwaAssets.StaticFS(dist.FolderFonts, dist.Assets(dist.FolderName+dist.FolderFonts, dist.Fonts))
	pwaAssets.StaticFS(dist.FolderIcons, dist.Assets(dist.FolderName+dist.FolderIcons, dist.Icons))
	pwaAssets.StaticFS(dist.FolderImages, dist.Assets(dist.FolderName+dist.FolderImages, dist.Images))

	engine.Any("/api", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/")
	})

	b.srv = &http.Server{
		Addr:    fmt.Sprintf(":%d", b.httpPort),
		Handler: engine,
	}

	go func() {
		b.doPreJob()
	}()

	go func() {
		b.logger.Infoln("Try Start Http Server At Port", b.httpPort)
		if err := b.srv.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) == false {
			b.logger.Errorln("Start Server Error:", err)
		}
		defer func() {
			cbBase.Close()
			v1Router.Close()
		}()
	}()
}

func (b *BackEnd) Restart() {
	stopFunc := func() {
		b.locker.Lock()
		defer func() {
			b.locker.Unlock()
		}()
		if b.running == false {
			b.logger.Debugln("Http Server is not running")
			return
		}
		b.running = false

		exitOk := make(chan interface{}, 1)
		defer close(exitOk)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		go func() {
			if err := b.srv.Shutdown(ctx); err != nil {
				b.logger.Errorln("Http Server Shutdown:", err)
			}
			exitOk <- true
		}()
		select {
		case <-ctx.Done():
			b.logger.Warningln("Http Server Shutdown timeout of 5 seconds.")
		case <-exitOk:
			b.logger.Infoln("Http Server Shutdown Successfully")
		}
		b.logger.Infoln("Http Server Shutdown Done.")
	}

	for {
		select {
		case <-b.restartSignal:
			stopFunc()
			b.start()
		}
	}
}

func (b *BackEnd) doPreJob() {
	if settings.Get().UserInfo.Username == "" || settings.Get().UserInfo.Password == "" {
		b.logger.Infoln("Need do Setup, then do PreJob")
		return
	}

	if settings.Get().SpeedDevMode == true {
		b.logger.Infoln("SpeedDevMode enabled, skip PreJob")
		err := b.preJob.Skip("SpeedDevMode")
		if err != nil {
			b.logger.Errorln("pre_job", err)
		}
		return
	}

	b.logger.Infoln("Setup is Done")
	b.logger.Infoln("PreJob Will Start...")
	err := b.preJob.HotFix().ChangeSubNameFormat().Wait()
	if err != nil {
		b.logger.Errorln("pre_job", err)
	}
}
